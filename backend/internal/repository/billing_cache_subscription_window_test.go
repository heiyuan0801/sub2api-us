//go:build unit

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBillingCache_SubscriptionRollingWindowRoundtripAndIncrement(t *testing.T) {
	c, mr := newMiniRedisCache(t)
	ctx := context.Background()

	windowStart := time.Date(2026, 8, 10, 10, 0, 0, 0, time.UTC)
	expiresAt := time.Date(2026, 9, 10, 10, 0, 0, 0, time.UTC)

	in := &service.SubscriptionCacheData{
		Status:            service.SubscriptionStatusActive,
		ExpiresAt:         expiresAt,
		WindowStart:       &windowStart,
		WindowUsage:       1.25,
		DailyUsage:        3.5,
		WeeklyUsage:       12.0,
		MonthlyUsage:      25.0,
		OverflowToBalance: false,
		Version:           99,
	}
	require.NoError(t, c.SetSubscriptionCache(ctx, 100, 20, in))

	got, err := c.GetSubscriptionCache(ctx, 100, 20)
	require.NoError(t, err)
	require.Equal(t, service.SubscriptionStatusActive, got.Status)
	require.Equal(t, expiresAt.Unix(), got.ExpiresAt.Unix())
	require.NotNil(t, got.WindowStart)
	require.Equal(t, windowStart.Unix(), got.WindowStart.Unix())
	require.InDelta(t, 1.25, got.WindowUsage, 1e-9)
	require.InDelta(t, 3.5, got.DailyUsage, 1e-9)
	require.InDelta(t, 12.0, got.WeeklyUsage, 1e-9)
	require.InDelta(t, 25.0, got.MonthlyUsage, 1e-9)
	require.False(t, got.OverflowToBalance)
	require.Equal(t, int64(99), got.Version)

	// UpdateSubscriptionUsage Lua script must increment window_usage alongside daily/weekly/monthly.
	require.NoError(t, c.UpdateSubscriptionUsage(ctx, 100, 20, 0.75))
	after, err := c.GetSubscriptionCache(ctx, 100, 20)
	require.NoError(t, err)
	require.InDelta(t, 2.0, after.WindowUsage, 1e-9)
	require.InDelta(t, 4.25, after.DailyUsage, 1e-9)
	require.InDelta(t, 12.75, after.WeeklyUsage, 1e-9)
	require.InDelta(t, 25.75, after.MonthlyUsage, 1e-9)

	// Nil WindowStart & OverflowToBalance=true roundtrip cleanly.
	in2 := &service.SubscriptionCacheData{
		Status:            service.SubscriptionStatusActive,
		ExpiresAt:         expiresAt,
		WindowStart:       nil,
		WindowUsage:       0,
		OverflowToBalance: true,
		Version:           100,
	}
	require.NoError(t, c.SetSubscriptionCache(ctx, 101, 20, in2))
	got2, err := c.GetSubscriptionCache(ctx, 101, 20)
	require.NoError(t, err)
	require.Nil(t, got2.WindowStart)
	require.Zero(t, got2.WindowUsage)
	require.True(t, got2.OverflowToBalance)

	// Backward compatibility: pre-281 Redis hash missing overflow_to_balance defaults to true.
	mr.HSet(billingSubKey(102, 20),
		subFieldStatus, service.SubscriptionStatusActive,
		subFieldExpiresAt, "1789034400",
		subFieldDailyUsage, "1.5",
	)
	legacy, err := c.GetSubscriptionCache(ctx, 102, 20)
	require.NoError(t, err)
	require.Nil(t, legacy.WindowStart)
	require.Zero(t, legacy.WindowUsage)
	require.True(t, legacy.OverflowToBalance)
}
