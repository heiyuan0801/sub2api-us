package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEvaluateRunwayTier_LadderResetAndHysteresis(t *testing.T) {
	t0 := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	// Crossing straight to 18m fires only 20m tier and supersedes 60m & 30m
	r1 := EvaluateRunwayTier(RunwayEvalInput{
		Now:        t0,
		Balance:    5.0,
		ETAMinutes: 18,
		HasETA:     true,
	}, RunwayTierState{})
	require.True(t, r1.ShouldNotify)
	require.Equal(t, 20, r1.TriggerTier)
	require.Equal(t, []int{60, 30}, r1.SkippedTiers)

	// Staying at 15m does not re-fire 20m
	r2 := EvaluateRunwayTier(RunwayEvalInput{
		Now:        t0.Add(time.Minute),
		Balance:    4.5,
		ETAMinutes: 15,
		HasETA:     true,
	}, r1.NextState)
	require.False(t, r2.ShouldNotify)

	// Dropping to 9m fires 10m
	r3 := EvaluateRunwayTier(RunwayEvalInput{
		Now:        t0.Add(2 * time.Minute),
		Balance:    3.0,
		ETAMinutes: 9,
		HasETA:     true,
	}, r2.NextState)
	require.True(t, r3.ShouldNotify)
	require.Equal(t, 10, r3.TriggerTier)

	// Recharge jumps balance -> resets all tiers cleanly
	r4 := EvaluateRunwayTier(RunwayEvalInput{
		Now:        t0.Add(3 * time.Minute),
		Balance:    25.0,
		ETAMinutes: 120,
		HasETA:     true,
	}, r3.NextState)
	require.True(t, r4.RechargeReset)
	require.False(t, r4.ShouldNotify)
	require.Equal(t, 0, r4.NextState.LastTier)
}

func TestComputeUserBurnRateAndCircuitBreakerFlag(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 30, 0, 0, time.UTC)
	nowMin := now.Unix() / 60
	buckets := map[int64]int64{
		nowMin - 4: 500_000, // $0.50
		nowMin - 2: 500_000, // $0.50
		nowMin:     500_000, // $0.50
	}
	metrics := computeUserBurnRate(buckets, now.Add(-1*time.Minute), now, 3.0)
	require.False(t, metrics.Idle)
	require.False(t, metrics.WarmingUp)
	require.True(t, metrics.HasETA)
	require.Greater(t, metrics.RatePerHour, 10.0)
	require.InDelta(t, 8.0, metrics.ETAMinutes, 1.5)

	defaultAcc := &Account{}
	require.True(t, defaultAcc.IsCircuitBreakerEnabled())
	disabledAcc := &Account{Extra: map[string]any{AccountExtraCircuitBreakerEnabled: false}}
	require.False(t, disabledAcc.IsCircuitBreakerEnabled())
}
