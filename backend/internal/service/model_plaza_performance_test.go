package service

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestModelPlazaPerformanceProjectionKeepsMissingTTFTAndPrivateCounts(t *testing.T) {
	start := time.Date(2026, 11, 15, 1, 0, 0, 0, time.UTC)
	filter := ChannelMonitorV2Filter{Range: "24h", Start: start, End: start.Add(24 * time.Hour), Bucket: time.Hour}
	facts := PlazaPerformanceFacts{
		Buckets: []PlazaPerformanceSample{
			{GroupID: 1, BucketStart: start, Successes: 3, Failures: 1, LatencySumMs: 9000, LatencyCount: 3},
			{GroupID: 2, BucketStart: start, Successes: 6, TTFTSumMs: 10000, TTFTCount: 2, LatencySumMs: 30000, LatencyCount: 6},
			{GroupID: 2, BucketStart: start.Add(2 * time.Hour), Successes: 3, TTFTSumMs: 2000, TTFTCount: 1},
		},
		Generation: map[int64]PlazaPerformanceGeneration{
			2: {OutputTokens: 840, DurationMs: 4200},
		},
	}
	groups := []PlazaGroup{{ID: 1, Name: "First"}, {ID: 2, Name: "Second"}}
	public := buildPlazaPerformance(filter, groups, 0, false, DefaultChannelMonitorV2HealthThresholds(), facts)
	require.Len(t, public.Trend, 24)
	require.InDelta(t, 12.0/13.0, *public.Summary.SuccessRate, .0001)
	require.Equal(t, 4000.0, *public.Summary.AvgTTFTMs)
	require.InDelta(t, 39000.0/9.0, *public.Trend[0].AvgLatencyMs, 1e-6)
	require.Equal(t, 200.0, *public.Summary.TPS)
	require.Equal(t, 1, public.Summary.IncidentCount)
	require.Nil(t, public.Summary.Failures)
	require.True(t, public.Trend[0].Abnormal)
	require.Nil(t, public.Trend[0].Failures)
	require.Equal(t, "warning", public.Trend[0].TTFTStatus)
	require.Nil(t, public.Trend[1].AvgTTFTMs)
	require.Nil(t, public.Trend[1].AvgLatencyMs)
	require.Nil(t, public.Trend[1].SuccessRate)
	require.Nil(t, public.Groups[0].Metrics.AvgTTFTMs)
	require.Equal(t, 3000.0, *public.Groups[0].Metrics.AvgLatencyMs)

	selected := buildPlazaPerformance(filter, groups, 1, true, DefaultChannelMonitorV2HealthThresholds(), facts)
	require.Len(t, selected.Groups, 2)
	require.Nil(t, selected.Summary.AvgTTFTMs)
	require.Equal(t, 3000.0, *selected.Trend[0].AvgLatencyMs)
	require.Nil(t, selected.Summary.TPS)
	require.Equal(t, 0.75, *selected.Summary.SuccessRate)
	require.Equal(t, int64(1), *selected.Trend[0].Failures)
	require.Nil(t, selected.Trend[2].SuccessRate)
}

type modelPlazaLiveRepoStub struct {
	channelMonitorV2RepoStub
	liveFacts PlazaPerformanceFacts
	liveCalls int
	lastModel string
}

func (s *modelPlazaLiveRepoStub) GetModelPerformanceLive(_ context.Context, filter ChannelMonitorV2Filter) (PlazaPerformanceFacts, error) {
	s.liveCalls++
	s.lastModel = filter.ExactModel
	return s.liveFacts, nil
}

type modelPlazaModeSettingRepoStub struct {
	SettingRepository
	values map[string]string
}

func (r modelPlazaModeSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func TestModelPerformanceFallsBackToLiveTelemetryInV1Mode(t *testing.T) {
	start := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	repo := &modelPlazaLiveRepoStub{
		liveFacts: PlazaPerformanceFacts{
			Buckets: []PlazaPerformanceSample{
				{GroupID: 901, BucketStart: start.Add(2 * time.Hour), Successes: 9, Failures: 1, LatencySumMs: 360000, LatencyCount: 9},
			},
		},
	}
	filter := ChannelMonitorV2Filter{
		Range:           "24h",
		Start:           start,
		End:             start.Add(24 * time.Hour),
		Bucket:          time.Hour,
		Platforms:       []string{PlatformVideo},
		Models:          []string{"seedance2.6"},
		RestrictGroups:  true,
		AllowedGroupIDs: []int64{901},
	}
	groups := []PlazaGroup{{ID: 901, Name: "AI Video"}}

	t.Run("V1 mode queries live telemetry and surfaces E2E latency trend", func(t *testing.T) {
		settings := NewSettingService(modelPlazaModeSettingRepoStub{
			values: map[string]string{
				SettingKeyChannelMonitorEnabled: "true",
				SettingKeyChannelMonitorMode:    ChannelMonitorModeV1,
			},
		}, &config.Config{})
		svc := NewChannelMonitorV2Service(repo)
		svc.SetRuntimeReader(settings)
		res, err := svc.ModelPerformance(context.Background(), filter, groups, 0, false)
		require.NoError(t, err)
		require.Equal(t, 1, repo.liveCalls)
		require.Equal(t, "seedance2.6", repo.lastModel)
		require.NotNil(t, res.Summary.AvgLatencyMs)
		require.Equal(t, 40000.0, *res.Summary.AvgLatencyMs)
		require.InDelta(t, 0.9, *res.Summary.SuccessRate, 1e-6)
		require.Nil(t, res.Summary.AvgTTFTMs)
		require.NotNil(t, res.Trend[2].AvgLatencyMs)
		require.Equal(t, 40000.0, *res.Trend[2].AvgLatencyMs)
	})

	t.Run("disabled channel monitor skips live telemetry", func(t *testing.T) {
		repo.liveCalls = 0
		settings := NewSettingService(modelPlazaModeSettingRepoStub{
			values: map[string]string{
				SettingKeyChannelMonitorEnabled: "false",
				SettingKeyChannelMonitorMode:    ChannelMonitorModeV1,
			},
		}, &config.Config{})
		svc := NewChannelMonitorV2Service(repo)
		svc.SetRuntimeReader(settings)
		res, err := svc.ModelPerformance(context.Background(), filter, groups, 0, false)
		require.NoError(t, err)
		require.Equal(t, 0, repo.liveCalls)
		require.Nil(t, res.Summary.AvgLatencyMs)
		require.Nil(t, res.Summary.SuccessRate)
	})
}
