package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type publicMonitorSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (s publicMonitorSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := s.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (s publicMonitorSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := s.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

type publicChannelMonitorRepoStub struct {
	service.ChannelMonitorRepository
	monitors     []*service.ChannelMonitor
	latestByID   map[int64][]*service.ChannelMonitorLatest
	availByID    map[int64][]*service.ChannelMonitorAvailability
	historyByID  map[int64][]*service.ChannelMonitorHistoryEntry
	availWindows map[int][]*service.ChannelMonitorAvailability
}

func (s *publicChannelMonitorRepoStub) ListEnabled(_ context.Context) ([]*service.ChannelMonitor, error) {
	return s.monitors, nil
}

func (s *publicChannelMonitorRepoStub) GetByID(_ context.Context, id int64) (*service.ChannelMonitor, error) {
	for _, m := range s.monitors {
		if m.ID == id {
			return m, nil
		}
	}
	return nil, service.ErrChannelMonitorNotFound
}

func (s *publicChannelMonitorRepoStub) ListLatestForMonitorIDs(_ context.Context, _ []int64) (map[int64][]*service.ChannelMonitorLatest, error) {
	return s.latestByID, nil
}

func (s *publicChannelMonitorRepoStub) ComputeAvailabilityForMonitors(_ context.Context, _ []int64, _ int) (map[int64][]*service.ChannelMonitorAvailability, error) {
	return s.availByID, nil
}

func (s *publicChannelMonitorRepoStub) ListRecentHistoryForMonitors(_ context.Context, _ []int64, _ map[int64]string, _ int) (map[int64][]*service.ChannelMonitorHistoryEntry, error) {
	return s.historyByID, nil
}

func (s *publicChannelMonitorRepoStub) ListLatestPerModel(_ context.Context, monitorID int64) ([]*service.ChannelMonitorLatest, error) {
	return s.latestByID[monitorID], nil
}

func (s *publicChannelMonitorRepoStub) ComputeAvailability(_ context.Context, _ int64, windowDays int) ([]*service.ChannelMonitorAvailability, error) {
	return s.availWindows[windowDays], nil
}

func TestChannelMonitorPublicEndpoints_SanitizedAndModeGated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	now := time.Now().UTC().Truncate(time.Second)
	lat := 620
	ping := 42
	bal := 99.5
	quota := &domain.MonitorQuotaSnapshot{
		Source:   "cn_balance",
		Success:  true,
		Balance:  &bal,
		Currency: "USD",
	}

	repo := &publicChannelMonitorRepoStub{
		monitors: []*service.ChannelMonitor{
			{
				ID:              11,
				Name:            "DeepSeek Official API",
				Provider:        "deepseek",
				GroupName:       "DeepSeek Official API",
				Endpoint:        "https://secret-internal.example/v1",
				APIKey:          "sk-secret-value",
				PrimaryModel:    "deepseek-v4.1-flash",
				ExtraModels:     []string{"deepseek-v4-pro"},
				CheckMode:       "probe",
				Enabled:         true,
				IntervalSeconds: 600,
			},
		},
		latestByID: map[int64][]*service.ChannelMonitorLatest{
			11: {
				{
					Model:         "deepseek-v4.1-flash",
					Status:        "operational",
					LatencyMs:     &lat,
					PingLatencyMs: &ping,
					Quota:         quota,
					CheckedAt:     now,
				},
			},
		},
		availByID: map[int64][]*service.ChannelMonitorAvailability{
			11: {
				{Model: "deepseek-v4.1-flash", WindowDays: 7, TotalChecks: 100, OperationalChecks: 99, AvailabilityPct: 99.0, AvgLatencyMs: &lat},
			},
		},
		historyByID: map[int64][]*service.ChannelMonitorHistoryEntry{
			11: {
				{Status: "operational", LatencyMs: &lat, PingLatencyMs: &ping, CheckedAt: now},
			},
		},
		availWindows: map[int][]*service.ChannelMonitorAvailability{
			7:  {{Model: "deepseek-v4.1-flash", WindowDays: 7, TotalChecks: 100, OperationalChecks: 99, AvailabilityPct: 99.0, AvgLatencyMs: &lat}},
			15: {{Model: "deepseek-v4.1-flash", WindowDays: 15, TotalChecks: 200, OperationalChecks: 199, AvailabilityPct: 99.5, AvgLatencyMs: &lat}},
			30: {{Model: "deepseek-v4.1-flash", WindowDays: 30, TotalChecks: 400, OperationalChecks: 398, AvailabilityPct: 99.5, AvgLatencyMs: &lat}},
		},
	}
	monSvc := service.NewChannelMonitorService(repo, nil)

	// V1 enabled + show_quota=true: public endpoint must still strip quota & secrets.
	settingsV1 := service.NewSettingService(publicMonitorSettingRepoStub{
		values: map[string]string{
			service.SettingKeyChannelMonitorEnabled:   "true",
			service.SettingKeyChannelMonitorMode:      service.ChannelMonitorModeV1,
			service.SettingKeyChannelMonitorShowQuota: "true",
		},
	}, &config.Config{})
	hV1 := NewChannelMonitorUserHandler(monSvc, settingsV1)

	r := gin.New()
	r.GET("/api/v1/public/channel-monitors", hV1.PublicList)
	r.GET("/api/v1/public/channel-monitors/:id/status", hV1.PublicStatus)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "public, max-age=15", w.Header().Get("Cache-Control"))
	body := w.Body.String()
	require.NotContains(t, body, "secret-internal")
	require.NotContains(t, body, "sk-secret-value")
	require.NotContains(t, body, "latest_quota")

	var listResp struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listResp))
	require.Len(t, listResp.Data.Items, 1)
	require.Equal(t, "DeepSeek Official API", listResp.Data.Items[0].Name)
	require.Nil(t, listResp.Data.Items[0].LatestQuota)
	require.InDelta(t, 99.0, listResp.Data.Items[0].Availability7d, 0.001)

	wDetail := httptest.NewRecorder()
	r.ServeHTTP(wDetail, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors/11/status", nil))
	require.Equal(t, http.StatusOK, wDetail.Code)
	require.Equal(t, "public, max-age=15", wDetail.Header().Get("Cache-Control"))
	var detailResp struct {
		Data channelMonitorUserDetailResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wDetail.Body.Bytes(), &detailResp))
	require.Equal(t, int64(11), detailResp.Data.ID)
	require.NotEmpty(t, detailResp.Data.Models)
	require.InDelta(t, 99.5, detailResp.Data.Models[0].Availability30d, 0.001)

	// V2 mode: V1 public endpoints fail-closed with empty list / 404.
	settingsV2 := service.NewSettingService(publicMonitorSettingRepoStub{
		values: map[string]string{
			service.SettingKeyChannelMonitorEnabled: "true",
			service.SettingKeyChannelMonitorMode:    service.ChannelMonitorModeV2,
		},
	}, &config.Config{})
	hV2 := NewChannelMonitorUserHandler(monSvc, settingsV2)
	rV2 := gin.New()
	rV2.GET("/api/v1/public/channel-monitors", hV2.PublicList)
	rV2.GET("/api/v1/public/channel-monitors/:id/status", hV2.PublicStatus)

	wV2List := httptest.NewRecorder()
	rV2.ServeHTTP(wV2List, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors", nil))
	require.Equal(t, http.StatusOK, wV2List.Code)
	var listV2 struct {
		Data struct {
			Items []channelMonitorUserListItem `json:"items"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(wV2List.Body.Bytes(), &listV2))
	require.Empty(t, listV2.Data.Items)

	wV2Detail := httptest.NewRecorder()
	rV2.ServeHTTP(wV2Detail, httptest.NewRequest(http.MethodGet, "/api/v1/public/channel-monitors/11/status", nil))
	require.Equal(t, http.StatusNotFound, wV2Detail.Code)
}
