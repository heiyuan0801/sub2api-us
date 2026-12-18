package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFestivalReminderBoundaries(t *testing.T) {
	c := ChristmasPreset()
	c.Enabled = true
	r := c.Ops.Reminders
	r.WarmupHours = 72
	at := func(now time.Time) string { p, _ := c.ReminderAt(now); return p }
	require.Empty(t, at(c.StartsAt.Add(-73*time.Hour)))
	require.Equal(t, "warmup", at(c.StartsAt.Add(-72*time.Hour)))
	require.True(t, c.WarmupSignup(c.StartsAt.Add(-72*time.Hour)))
	require.False(t, c.WarmupSignup(c.StartsAt))
	require.Equal(t, "started", at(c.StartsAt))
	require.Equal(t, "ending", at(c.EndsAt.Add(-24*time.Hour)))
	require.Empty(t, at(c.EndsAt))
	c.EndsAt = c.StartsAt.Add(time.Hour)
	require.Equal(t, "started", at(c.StartsAt))
	require.Equal(t, "ending", at(c.StartsAt.Add(30*time.Minute)))
	c.Paused = true
	require.Empty(t, at(c.StartsAt))
	require.False(t, c.WarmupSignup(c.StartsAt.Add(-time.Minute)))
	c.Paused = false
	c.Ops.Reminders = nil
	c.Defaults()
	require.False(t, c.Ops.Reminders.Started.Notify)
	require.False(t, c.WarmupSignup(c.StartsAt.Add(-time.Minute)))
	c.Ops.Reminders.Started.Frequency = "always"
	require.Error(t, c.Ops.Reminders.validate())
	c.Ops.Reminders.Started.Frequency = "daily"
	c.Ops.Reminders.EndHours = 0
	require.Error(t, c.Ops.Reminders.validate())
}
