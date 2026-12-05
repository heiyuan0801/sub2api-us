//go:build unit

package usagestats

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComputeSavings(t *testing.T) {
	t.Parallel()

	saved, pct := ComputeSavings(100, 65)
	require.InDelta(t, 35.0, saved, 1e-9)
	require.Equal(t, 35.0, pct)

	// Rounds percentage to 1 decimal place
	saved, pct = ComputeSavings(3, 2)
	require.InDelta(t, 1.0, saved, 1e-9)
	require.Equal(t, 33.3, pct)

	// No savings when actual >= total
	saved, pct = ComputeSavings(10, 10)
	require.Equal(t, 0.0, saved)
	require.Equal(t, 0.0, pct)

	saved, pct = ComputeSavings(10, 12)
	require.Equal(t, 0.0, saved)
	require.Equal(t, 0.0, pct)

	// Zero / invalid inputs
	saved, pct = ComputeSavings(0, 0)
	require.Equal(t, 0.0, saved)
	require.Equal(t, 0.0, pct)

	saved, pct = ComputeSavings(math.NaN(), 1)
	require.Equal(t, 0.0, saved)
	require.Equal(t, 0.0, pct)
}

func TestUsageStatsAndDashboardPopulateSavings(t *testing.T) {
	t.Parallel()

	stats := &UsageStats{
		TotalCost:       200,
		TotalActualCost: 120,
	}
	stats.PopulateSavings()
	require.Equal(t, 120.0, stats.ActualCost)
	require.InDelta(t, 80.0, stats.SavedCost, 1e-9)
	require.Equal(t, 40.0, stats.SavedPercent)

	dash := &UserDashboardStats{
		TotalCost:       50,
		TotalActualCost: 30,
		TodayCost:       10,
		TodayActualCost: 7.5,
	}
	dash.PopulateSavings()
	require.Equal(t, 30.0, dash.ActualCost)
	require.InDelta(t, 20.0, dash.SavedCost, 1e-9)
	require.Equal(t, 40.0, dash.SavedPercent)
	require.InDelta(t, 2.5, dash.TodaySavedCost, 1e-9)
	require.Equal(t, 25.0, dash.TodaySavedPercent)
}
