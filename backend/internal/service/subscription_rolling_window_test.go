//go:build unit

package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type rollingWindowSubRepoStub struct {
	userSubRepoNoop

	sub *UserSubscription

	activateWindowsCalls int
	activateRollingCalls int
	activateRollingStart time.Time

	resetRollingCalls int
	resetRollingStart time.Time

	resetQuotaCalls     int
	lastResetWindow     bool
	lastResetDaily      bool
	lastResetWeekly     bool
	lastResetMonthly    bool
	lastResetDailyAt    time.Time
	lastResetPeriodicAt time.Time

	updateOverflowCalls int
	lastOverflowValue   bool
}

var _ UserSubscriptionRollingWindowRepository = (*rollingWindowSubRepoStub)(nil)

func (r *rollingWindowSubRepoStub) GetByID(_ context.Context, id int64) (*UserSubscription, error) {
	if r.sub == nil || r.sub.ID != id {
		return nil, ErrSubscriptionNotFound
	}
	cp := *r.sub
	return &cp, nil
}

func (r *rollingWindowSubRepoStub) GetActiveByUserIDAndGroupID(_ context.Context, userID, groupID int64) (*UserSubscription, error) {
	if r.sub == nil || r.sub.UserID != userID || r.sub.GroupID != groupID {
		return nil, ErrSubscriptionNotFound
	}
	cp := *r.sub
	return &cp, nil
}

func (r *rollingWindowSubRepoStub) ActivateWindows(_ context.Context, _ int64, dailyStart, periodicStart time.Time) error {
	r.activateWindowsCalls++
	if r.sub != nil {
		d, p := dailyStart, periodicStart
		r.sub.DailyWindowStart = &d
		r.sub.WeeklyWindowStart = &p
		r.sub.MonthlyWindowStart = &p
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ActivateRollingWindow(_ context.Context, _ int64, windowStart time.Time) error {
	r.activateRollingCalls++
	r.activateRollingStart = windowStart
	if r.sub != nil && r.sub.WindowStart == nil {
		w := windowStart
		r.sub.WindowStart = &w
		r.sub.WindowUsageUSD = 0
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ResetRollingWindowUsage(_ context.Context, _ int64, expectedWindowStart *time.Time, newWindowStart time.Time) error {
	r.resetRollingCalls++
	r.resetRollingStart = newWindowStart
	if r.sub != nil {
		if expectedWindowStart == nil || (r.sub.WindowStart != nil && r.sub.WindowStart.Equal(*expectedWindowStart)) {
			w := newWindowStart
			r.sub.WindowStart = &w
			r.sub.WindowUsageUSD = 0
		}
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ResetDailyUsage(_ context.Context, _ int64, _ *time.Time, newStart time.Time) error {
	if r.sub != nil {
		d := newStart
		r.sub.DailyWindowStart = &d
		r.sub.DailyUsageUSD = 0
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ResetWeeklyUsage(_ context.Context, _ int64, _ *time.Time, newStart time.Time) error {
	if r.sub != nil {
		w := newStart
		r.sub.WeeklyWindowStart = &w
		r.sub.WeeklyUsageUSD = 0
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ResetMonthlyUsage(_ context.Context, _ int64, _ *time.Time, newStart time.Time) error {
	if r.sub != nil {
		m := newStart
		r.sub.MonthlyWindowStart = &m
		r.sub.MonthlyUsageUSD = 0
	}
	return nil
}

func (r *rollingWindowSubRepoStub) ResetUsageWindows(_ context.Context, id int64, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	return r.ResetUsageWindowsWithRolling(context.Background(), id, false, resetDaily, resetWeekly, resetMonthly, dailyStart, periodicStart)
}

func (r *rollingWindowSubRepoStub) ResetUsageWindowsWithRolling(_ context.Context, _ int64, resetWindow, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	r.resetQuotaCalls++
	r.lastResetWindow = resetWindow
	r.lastResetDaily = resetDaily
	r.lastResetWeekly = resetWeekly
	r.lastResetMonthly = resetMonthly
	r.lastResetDailyAt = dailyStart
	r.lastResetPeriodicAt = periodicStart
	if r.sub != nil {
		if resetWindow {
			w := periodicStart
			r.sub.WindowStart = &w
			r.sub.WindowUsageUSD = 0
		}
		if resetDaily {
			d := dailyStart
			r.sub.DailyWindowStart = &d
			r.sub.DailyUsageUSD = 0
		}
		if resetWeekly {
			wk := periodicStart
			r.sub.WeeklyWindowStart = &wk
			r.sub.WeeklyUsageUSD = 0
		}
		if resetMonthly {
			mo := periodicStart
			r.sub.MonthlyWindowStart = &mo
			r.sub.MonthlyUsageUSD = 0
		}
	}
	return nil
}

func (r *rollingWindowSubRepoStub) UpdateOverflowToBalance(_ context.Context, _ int64, enabled bool) error {
	r.updateOverflowCalls++
	r.lastOverflowValue = enabled
	if r.sub != nil {
		r.sub.OverflowToBalance = enabled
	}
	return nil
}

type rollingWindowBillingCacheStub struct {
	billingCacheWorkerStub

	balance            float64
	subData            *SubscriptionCacheData
	invalidateSubCalls int
	setSubCalls        int
}

func (c *rollingWindowBillingCacheStub) GetUserBalance(context.Context, int64) (float64, error) {
	return c.balance, nil
}

func (c *rollingWindowBillingCacheStub) GetSubscriptionCache(context.Context, int64, int64) (*SubscriptionCacheData, error) {
	if c.subData == nil {
		return nil, errors.New("cache miss")
	}
	cp := *c.subData
	return &cp, nil
}

func (c *rollingWindowBillingCacheStub) SetSubscriptionCache(_ context.Context, _, _ int64, data *SubscriptionCacheData) error {
	c.setSubCalls++
	if data != nil {
		cp := *data
		c.subData = &cp
	}
	return nil
}

func (c *rollingWindowBillingCacheStub) InvalidateSubscriptionCache(context.Context, int64, int64) error {
	c.invalidateSubCalls++
	c.subData = nil
	return nil
}

type rollingWindowGroupRepoStub struct {
	groupRepoNoop
	created *Group
	stored  *Group
}

func (r *rollingWindowGroupRepoStub) Create(_ context.Context, g *Group) error {
	cp := *g
	cp.ID = 101
	r.created = &cp
	r.stored = &cp
	g.ID = cp.ID
	return nil
}

func (r *rollingWindowGroupRepoStub) GetByID(_ context.Context, id int64) (*Group, error) {
	if r.stored == nil || r.stored.ID != id {
		return nil, ErrGroupNotFound
	}
	cp := *r.stored
	return &cp, nil
}

func (r *rollingWindowGroupRepoStub) Update(_ context.Context, g *Group) error {
	cp := *g
	r.stored = &cp
	return nil
}

type rollingWindowUsageBillingRepoStub struct {
	UsageBillingRepository
	lastCmd *UsageBillingCommand
	calls   int
}

func (r *rollingWindowUsageBillingRepoStub) Apply(_ context.Context, cmd *UsageBillingCommand) (*UsageBillingApplyResult, error) {
	r.calls++
	cp := *cmd
	r.lastCmd = &cp
	bal := 9.0
	return &UsageBillingApplyResult{Applied: true, NewBalance: &bal}, nil
}

func TestGroupRollingWindowHelpersAndValidation(t *testing.T) {
	t.Parallel()

	limit := 2.0
	zero := 0.0
	require.False(t, (&Group{WindowHours: 0, WindowLimitUSD: &limit}).HasRollingWindowLimit())
	require.False(t, (&Group{WindowHours: 5, WindowLimitUSD: nil}).HasRollingWindowLimit())
	require.False(t, (&Group{WindowHours: 5, WindowLimitUSD: &zero}).HasRollingWindowLimit())
	require.True(t, (&Group{WindowHours: 5, WindowLimitUSD: &limit}).HasRollingWindowLimit())
	require.Equal(t, 5*time.Hour, (&Group{WindowHours: 5}).RollingWindowDuration())
	require.Equal(t, time.Duration(0), (&Group{WindowHours: 0}).RollingWindowDuration())

	repo := &rollingWindowGroupRepoStub{}
	adminSvc := &adminServiceImpl{groupRepo: repo}

	// Reject window_hours < 0 and > 168 on CreateGroup.
	_, err := adminSvc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:             "bad-neg",
		RateMultiplier:   1,
		SubscriptionType: SubscriptionTypeSubscription,
		WindowHours:      -1,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "window_hours")

	_, err = adminSvc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:             "bad-high",
		RateMultiplier:   1,
		SubscriptionType: SubscriptionTypeSubscription,
		WindowHours:      169,
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "window_hours")

	// Valid CreateGroup with 5h rolling window + Extra Usage overflow.
	created, err := adminSvc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:                 "opencode-go",
		RateMultiplier:       1,
		SubscriptionType:     SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &limit,
		AllowBalanceOverflow: true,
	})
	require.NoError(t, err)
	require.Equal(t, 5, created.WindowHours)
	require.NotNil(t, created.WindowLimitUSD)
	require.InDelta(t, 2.0, *created.WindowLimitUSD, 1e-9)
	require.True(t, created.AllowBalanceOverflow)

	// Duplicate clones rolling window and overflow fields.
	cloned := cloneGroupForDuplicate(created, "op-1")
	require.Equal(t, 5, cloned.WindowHours)
	require.NotNil(t, cloned.WindowLimitUSD)
	require.InDelta(t, 2.0, *cloned.WindowLimitUSD, 1e-9)
	require.True(t, cloned.AllowBalanceOverflow)

	// UpdateGroup rejects invalid window_hours.
	badHours := 169
	_, err = adminSvc.UpdateGroup(context.Background(), created.ID, &UpdateGroupInput{WindowHours: &badHours})
	require.Error(t, err)

	// UpdateGroup clears WindowLimitUSD when negative and updates hours/overflow.
	neg := -1.0
	hours6 := 6
	overflowOff := false
	updated, err := adminSvc.UpdateGroup(context.Background(), created.ID, &UpdateGroupInput{
		WindowHours:          &hours6,
		WindowLimitUSD:       &neg,
		AllowBalanceOverflow: &overflowOff,
	})
	require.NoError(t, err)
	require.Equal(t, 6, updated.WindowHours)
	require.Nil(t, updated.WindowLimitUSD)
	require.False(t, updated.AllowBalanceOverflow)
}

func TestRollingWindow_ActivationOnFirstUsageAndPreExistingSub(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	limit := 2.0
	group := &Group{
		ID:                   10,
		Name:                 "Go Plan",
		SubscriptionType:     SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &limit,
		AllowBalanceOverflow: true,
	}

	t.Run("brand_new_subscription_activates_rolling_and_standard_windows", func(t *testing.T) {
		repo := &rollingWindowSubRepoStub{
			sub: &UserSubscription{
				ID:                1,
				UserID:            100,
				GroupID:           group.ID,
				Status:            SubscriptionStatusActive,
				StartsAt:          now.Add(-time.Hour),
				ExpiresAt:         now.Add(30 * 24 * time.Hour),
				OverflowToBalance: true,
			},
		}
		cacheStub := &rollingWindowBillingCacheStub{}
		billingCache := NewBillingCacheService(cacheStub, nil, repo, nil, nil, nil, &config.Config{}, nil)
		t.Cleanup(billingCache.Stop)
		svc := NewSubscriptionService(groupRepoNoop{}, repo, billingCache, nil, nil)
		svc.now = func() time.Time { return now }

		subCopy := *repo.sub
		needsMaintenance, err := svc.ValidateAndCheckLimits(&subCopy, group)
		require.NoError(t, err)
		require.True(t, needsMaintenance)

		refreshed, err := svc.EnsureWindowMaintenance(context.Background(), &subCopy)
		require.NoError(t, err)
		require.Equal(t, 1, repo.activateWindowsCalls)
		require.Equal(t, 1, repo.activateRollingCalls)
		require.Equal(t, now, repo.activateRollingStart)
		require.NotNil(t, refreshed.WindowStart)
		require.Equal(t, now, *refreshed.WindowStart)
		require.GreaterOrEqual(t, cacheStub.invalidateSubCalls, 1)
	})

	t.Run("existing_subscription_without_window_start_activates_rolling_window_only", func(t *testing.T) {
		dailyStart := now.Add(-2 * time.Hour)
		repo := &rollingWindowSubRepoStub{
			sub: &UserSubscription{
				ID:                 2,
				UserID:             100,
				GroupID:            group.ID,
				Status:             SubscriptionStatusActive,
				StartsAt:           now.Add(-48 * time.Hour),
				ExpiresAt:          now.Add(28 * 24 * time.Hour),
				DailyWindowStart:   &dailyStart,
				WeeklyWindowStart:  &dailyStart,
				MonthlyWindowStart: &dailyStart,
				WindowStart:        nil,
				WindowUsageUSD:     99.0, // stale pre-activation value must be zeroed
				OverflowToBalance:  true,
			},
		}
		svc := NewSubscriptionService(groupRepoNoop{}, repo, nil, nil, nil)
		svc.now = func() time.Time { return now }

		subCopy := *repo.sub
		needsMaintenance, err := svc.ValidateAndCheckLimits(&subCopy, group)
		require.True(t, needsMaintenance)
		// Before activation WindowUsageUSD was stale, EnsureWindowMaintenance zeroes it.
		_ = err

		refreshed, err := svc.EnsureWindowMaintenance(context.Background(), &subCopy)
		require.NoError(t, err)
		require.Equal(t, 0, repo.activateWindowsCalls, "already-activated daily/weekly/monthly should not re-run ActivateWindows")
		require.Equal(t, 1, repo.activateRollingCalls)
		require.NotNil(t, refreshed.WindowStart)
		require.Equal(t, now, *refreshed.WindowStart)
		require.Zero(t, refreshed.WindowUsageUSD)

		needsMaintenance, err = svc.ValidateAndCheckLimits(refreshed, group)
		require.NoError(t, err)
		require.False(t, needsMaintenance)
	})
}

func TestRollingWindow_IntegerStepResetAndExpiryGuard(t *testing.T) {
	t.Parallel()

	t0 := time.Date(2026, 8, 10, 10, 0, 0, 0, time.UTC)
	limit := 2.0
	group := &Group{
		ID:               10,
		SubscriptionType: SubscriptionTypeSubscription,
		WindowHours:      5,
		WindowLimitUSD:   &limit,
	}

	sub := &UserSubscription{
		ID:          1,
		UserID:      100,
		GroupID:     group.ID,
		Status:      SubscriptionStatusActive,
		StartsAt:    t0.Add(-time.Hour),
		ExpiresAt:   t0.Add(30 * 24 * time.Hour),
		WindowStart: &t0,
		Group:       group,
	}

	// Before 5h: no reset.
	_, ok := sub.automaticRollingWindowStartAt(group, t0.Add(4*time.Hour+59*time.Minute))
	require.False(t, ok)
	require.Equal(t, t0.Add(5*time.Hour), *sub.WindowResetTime(group))

	// At exact 5h: steps by 1 period -> t0 + 5h.
	next, ok := sub.automaticRollingWindowStartAt(group, t0.Add(5*time.Hour))
	require.True(t, ok)
	require.Equal(t, t0.Add(5*time.Hour), next)

	// After 12h30m idle: steps by integer 2 periods -> t0 + 10h (NOT t0 + 12h30m).
	next, ok = sub.automaticRollingWindowStartAt(group, t0.Add(12*time.Hour+30*time.Minute))
	require.True(t, ok)
	require.Equal(t, t0.Add(10*time.Hour), next)

	// Expiry guard: expires at t0 + 8h.
	nearExpiry := *sub
	nearExpiry.ExpiresAt = t0.Add(8 * time.Hour)
	// At t0 + 5h: 1 period fits before expiry -> resets to t0 + 5h.
	next, ok = nearExpiry.automaticRollingWindowStartAt(group, t0.Add(6*time.Hour))
	require.True(t, ok)
	require.Equal(t, t0.Add(5*time.Hour), next)
	// Even if now = t0 + 11h (past expiry), cap does not cross ExpiresAt -> clamped to t0 + 5h.
	nearExpiry.WindowStart = &next
	_, ok = nearExpiry.automaticRollingWindowStartAt(group, t0.Add(11*time.Hour))
	require.False(t, ok, "next period t0+10h crosses ExpiresAt t0+8h and must not reset")

	// Full service EnsureWindowMaintenance resets DB window and zeroes usage.
	repo := &rollingWindowSubRepoStub{
		sub: &UserSubscription{
			ID:                 5,
			UserID:             100,
			GroupID:            group.ID,
			Status:             SubscriptionStatusActive,
			StartsAt:           t0.Add(-time.Hour),
			ExpiresAt:          t0.Add(30 * 24 * time.Hour),
			WindowStart:        &t0,
			WindowUsageUSD:     2.5,
			DailyWindowStart:   &t0,
			WeeklyWindowStart:  &t0,
			MonthlyWindowStart: &t0,
			Group:              group,
		},
	}
	svc := NewSubscriptionService(groupRepoNoop{}, repo, nil, nil, nil)
	now := t0.Add(12*time.Hour + 30*time.Minute)
	svc.now = func() time.Time { return now }

	copySub := *repo.sub
	needsMaintenance, err := svc.ValidateAndCheckLimits(&copySub, group)
	require.NoError(t, err)
	require.True(t, needsMaintenance)
	require.Zero(t, copySub.WindowUsageUSD)

	refreshed, err := svc.EnsureWindowMaintenance(context.Background(), &copySub)
	require.NoError(t, err)
	require.Equal(t, 1, repo.resetRollingCalls)
	require.Equal(t, t0.Add(10*time.Hour), repo.resetRollingStart)
	require.Equal(t, t0.Add(10*time.Hour), *refreshed.WindowStart)
	require.Zero(t, refreshed.WindowUsageUSD)
}

func TestRollingWindow_LimitExceededPrecedenceAndExpiredState(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	windowStart := now.Add(-1 * time.Hour)
	windowLimit := 2.0
	dailyLimit := 10.0
	group := &Group{
		ID:               10,
		SubscriptionType: SubscriptionTypeSubscription,
		WindowHours:      5,
		WindowLimitUSD:   &windowLimit,
		DailyLimitUSD:    &dailyLimit,
	}

	svc := NewSubscriptionService(groupRepoNoop{}, userSubRepoNoop{}, nil, nil, nil)
	svc.now = func() time.Time { return now }

	// Boundary checks on CheckWindowLimit.
	subAtBoundary := &UserSubscription{
		Status:             SubscriptionStatusActive,
		StartsAt:           now.Add(-24 * time.Hour),
		ExpiresAt:          now.Add(24 * time.Hour),
		WindowStart:        &windowStart,
		DailyWindowStart:   &windowStart,
		WeeklyWindowStart:  &windowStart,
		MonthlyWindowStart: &windowStart,
		WindowUsageUSD:     2.0, // == limit
		DailyUsageUSD:      15.0, // also exceeds daily limit
	}
	require.False(t, subAtBoundary.CheckWindowLimit(group, 0))
	require.True(t, (&UserSubscription{WindowUsageUSD: 1.5}).CheckWindowLimit(group, 0.5))
	require.False(t, (&UserSubscription{WindowUsageUSD: 1.5}).CheckWindowLimit(group, 0.51))

	// Rolling window is checked FIRST before daily/weekly/monthly!
	_, err := svc.ValidateAndCheckLimits(subAtBoundary, group)
	require.ErrorIs(t, err, ErrWindowLimitExceeded)

	// Expired subscription MUST return ErrSubscriptionExpired, NEVER ErrWindowLimitExceeded.
	expiredSub := *subAtBoundary
	expiredSub.ExpiresAt = now.Add(-time.Second)
	_, err = svc.ValidateAndCheckLimits(&expiredSub, group)
	require.ErrorIs(t, err, ErrSubscriptionExpired)

	// Suspended subscription MUST return ErrSubscriptionSuspended.
	suspendedSub := *subAtBoundary
	suspendedSub.Status = SubscriptionStatusSuspended
	_, err = svc.ValidateAndCheckLimits(&suspendedSub, group)
	require.ErrorIs(t, err, ErrSubscriptionSuspended)
}

func TestResetSubscriptionQuota_RollingWindowAndBulkAction(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 10, 15, 0, 0, 0, time.UTC)
	oldStart := now.Add(-2 * time.Hour)
	repo := &rollingWindowSubRepoStub{
		sub: &UserSubscription{
			ID:                 7,
			UserID:             100,
			GroupID:            10,
			Status:             SubscriptionStatusActive,
			StartsAt:           now.Add(-24 * time.Hour),
			ExpiresAt:          now.Add(29 * 24 * time.Hour),
			WindowStart:        &oldStart,
			WindowUsageUSD:     2.0,
			DailyWindowStart:   &oldStart,
			DailyUsageUSD:      5.0,
			WeeklyWindowStart:  &oldStart,
			WeeklyUsageUSD:     10.0,
			MonthlyWindowStart: &oldStart,
			MonthlyUsageUSD:    20.0,
		},
	}
	svc := NewSubscriptionService(groupRepoNoop{}, repo, nil, nil, nil)
	svc.now = func() time.Time { return now }

	// All 4 false -> ErrInvalidInput.
	_, err := svc.ResetSubscriptionQuota(context.Background(), 7, false, false, false, false)
	require.ErrorIs(t, err, ErrInvalidInput)

	// Reset rolling window only.
	refreshed, err := svc.ResetSubscriptionQuota(context.Background(), 7, true, false, false, false)
	require.NoError(t, err)
	require.Equal(t, 1, repo.resetQuotaCalls)
	require.True(t, repo.lastResetWindow)
	require.False(t, repo.lastResetDaily)
	require.Zero(t, refreshed.WindowUsageUSD)
	require.Equal(t, now, *refreshed.WindowStart)
	require.InDelta(t, 5.0, refreshed.DailyUsageUSD, 1e-9, "daily usage must stay untouched")

	// Bulk action supports Window: true alone.
	repo.sub.WindowUsageUSD = 1.8
	bulkRes, err := svc.BulkSubscriptionAction(context.Background(), &BulkSubscriptionActionInput{
		SubscriptionIDs: []int64{7},
		Action:          "reset_quota",
		Window:          true,
	})
	require.NoError(t, err)
	require.Equal(t, 1, bulkRes.SuccessCount)
	require.Zero(t, repo.sub.WindowUsageUSD)
}

func TestSetOverflowToBalance_EnforcesOwnershipAndInvalidatesCaches(t *testing.T) {
	t.Parallel()

	repo := &rollingWindowSubRepoStub{
		sub: &UserSubscription{
			ID:                9,
			UserID:            100,
			GroupID:           10,
			Status:            SubscriptionStatusActive,
			OverflowToBalance: true,
		},
	}
	cacheStub := &rollingWindowBillingCacheStub{}
	billingCache := NewBillingCacheService(cacheStub, nil, repo, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(billingCache.Stop)
	svc := NewSubscriptionService(groupRepoNoop{}, repo, billingCache, nil, nil)

	// Non-owner must be rejected with ErrSubscriptionNotFound and zero mutations.
	_, err := svc.SetOverflowToBalance(context.Background(), 999, 9, false)
	require.ErrorIs(t, err, ErrSubscriptionNotFound)
	require.Equal(t, 0, repo.updateOverflowCalls)
	require.True(t, repo.sub.OverflowToBalance)

	// Owner can disable overflow; cache invalidated.
	updated, err := svc.SetOverflowToBalance(context.Background(), 100, 9, false)
	require.NoError(t, err)
	require.Equal(t, 1, repo.updateOverflowCalls)
	require.False(t, updated.OverflowToBalance)
	require.Equal(t, 1, cacheStub.invalidateSubCalls)

	// Owner can re-enable overflow.
	updated, err = svc.SetOverflowToBalance(context.Background(), 100, 9, true)
	require.NoError(t, err)
	require.True(t, updated.OverflowToBalance)
	require.Equal(t, 2, cacheStub.invalidateSubCalls)
}

func TestCalculateProgress_IncludesRollingWindowAndOverflowFlags(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	windowStart := now.Add(-2 * time.Hour)
	limit := 2.0
	group := &Group{
		ID:                   10,
		Name:                 "OpenCode Go",
		SubscriptionType:     SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &limit,
		AllowBalanceOverflow: true,
	}
	sub := &UserSubscription{
		ID:                42,
		StartsAt:          now.Add(-24 * time.Hour),
		ExpiresAt:         now.Add(29 * 24 * time.Hour),
		WindowStart:       &windowStart,
		WindowUsageUSD:    1.2,
		OverflowToBalance: true,
	}
	svc := &SubscriptionService{now: func() time.Time { return now }}

	progress := svc.calculateProgress(sub, group)
	require.Equal(t, 5, progress.WindowHours)
	require.True(t, progress.AllowBalanceOverflow)
	require.True(t, progress.OverflowToBalance)
	require.NotNil(t, progress.Window)
	require.Equal(t, 5, progress.Window.Hours)
	require.InDelta(t, 2.0, progress.Window.LimitUSD, 1e-9)
	require.InDelta(t, 1.2, progress.Window.UsedUSD, 1e-9)
	require.InDelta(t, 0.8, progress.Window.RemainingUSD, 1e-9)
	require.InDelta(t, 60.0, progress.Window.Percentage, 1e-9)
	require.Equal(t, windowStart, progress.Window.WindowStart)
	require.Equal(t, windowStart.Add(5*time.Hour), progress.Window.ResetsAt)
	require.Equal(t, int64(3*3600), progress.Window.ResetsInSeconds)

	// Once rolled past 5h, progress reflects reset window cleanly.
	svc.now = func() time.Time { return windowStart.Add(6 * time.Hour) }
	rolled := svc.calculateProgress(sub, group)
	require.NotNil(t, rolled.Window)
	require.Zero(t, rolled.Window.UsedUSD)
	require.InDelta(t, 2.0, rolled.Window.RemainingUSD, 1e-9)
	require.Equal(t, windowStart.Add(5*time.Hour), rolled.Window.WindowStart)
	require.Equal(t, windowStart.Add(10*time.Hour), rolled.Window.ResetsAt)
}

func TestBillingCacheService_RollingWindowAndOverflowFallback(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC().Truncate(time.Second)
	windowStart := now.Add(-1 * time.Hour)
	windowLimit := 2.0
	dailyLimit := 10.0

	group := &Group{
		ID:                   10,
		SubscriptionType:     SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &windowLimit,
		DailyLimitUSD:        &dailyLimit,
		AllowBalanceOverflow: true,
	}
	user := &User{ID: 100, Balance: 25.0}
	sub := &UserSubscription{
		ID:                77,
		UserID:            user.ID,
		GroupID:           group.ID,
		Status:            SubscriptionStatusActive,
		ExpiresAt:         now.Add(24 * time.Hour),
		WindowStart:       &windowStart,
		WindowUsageUSD:    2.0,
		DailyUsageUSD:     12.0,
		OverflowToBalance: true,
	}

	cacheStub := &rollingWindowBillingCacheStub{
		balance: 25.0,
		subData: &SubscriptionCacheData{
			Status:            SubscriptionStatusActive,
			ExpiresAt:         sub.ExpiresAt,
			WindowStart:       &windowStart,
			WindowUsage:       2.0,
			DailyUsage:        12.0,
			OverflowToBalance: true,
			Version:           1,
		},
	}
	subRepo := &rollingWindowSubRepoStub{sub: sub}
	svc := NewBillingCacheService(cacheStub, nil, subRepo, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(svc.Stop)

	// Active subscription hitting rolling window returns ErrWindowLimitExceeded before daily.
	err := svc.CheckBillingEligibility(context.Background(), user, nil, group, sub, PlatformAnthropic)
	require.ErrorIs(t, err, ErrWindowLimitExceeded)

	// Cached rolling window roundtrip preserves WindowStart, WindowUsage, OverflowToBalance.
	status, err := svc.GetSubscriptionStatus(context.Background(), user.ID, group.ID)
	require.NoError(t, err)
	require.NotNil(t, status.WindowStart)
	require.Equal(t, windowStart, *status.WindowStart)
	require.InDelta(t, 2.0, status.WindowUsage, 1e-9)
	require.True(t, status.OverflowToBalance)

	// Overflowed request: middleware clears subscription == nil on a subscription-type group.
	// BillingCacheService MUST treat it as BillingTypeBalance and succeed because balance=25 > 0.
	err = svc.CheckBillingEligibility(context.Background(), user, nil, group, nil, PlatformAnthropic)
	require.NoError(t, err)

	// Overflowed request with zero balance returns ErrInsufficientBalance.
	cacheStub.balance = 0
	err = svc.CheckBillingEligibility(context.Background(), user, nil, group, nil, PlatformAnthropic)
	require.ErrorIs(t, err, ErrInsufficientBalance)

	// Stale rolling window in cache (>5h old, <ExpiresAt) does not false-reject.
	staleStart := now.Add(-6 * time.Hour)
	cacheStub.subData.WindowStart = &staleStart
	cacheStub.subData.DailyUsage = 1.0
	err = svc.CheckBillingEligibility(context.Background(), user, nil, group, sub, PlatformAnthropic)
	require.NoError(t, err)
}

func TestAPIKeyAuthSnapshot_RollingWindowAndOverflowRoundtrip(t *testing.T) {
	t.Parallel()

	groupID := int64(55)
	limit := 2.5
	apiKey := &APIKey{
		ID:      1,
		UserID:  2,
		GroupID: &groupID,
		Key:     "sk-rolling-roundtrip",
		Status:  StatusActive,
		User:    &User{ID: 2, Status: StatusActive},
		Group: &Group{
			ID:                   groupID,
			Name:                 "Go Plan",
			Platform:             PlatformAnthropic,
			Status:               StatusActive,
			Hydrated:             true,
			SubscriptionType:     SubscriptionTypeSubscription,
			RateMultiplier:       1.0,
			WindowHours:          5,
			WindowLimitUSD:       &limit,
			AllowBalanceOverflow: true,
		},
	}

	svc := &APIKeyService{}
	snapshot := svc.snapshotFromAPIKey(context.Background(), apiKey)
	require.NotNil(t, snapshot)
	require.Equal(t, apiKeyAuthSnapshotVersion, snapshot.Version)

	raw, err := json.Marshal(&APIKeyAuthCacheEntry{Snapshot: snapshot})
	require.NoError(t, err)
	var cached APIKeyAuthCacheEntry
	require.NoError(t, json.Unmarshal(raw, &cached))

	restored, used, err := svc.applyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.True(t, used)
	require.NotNil(t, restored.Group)
	require.Equal(t, 5, restored.Group.WindowHours)
	require.NotNil(t, restored.Group.WindowLimitUSD)
	require.InDelta(t, 2.5, *restored.Group.WindowLimitUSD, 1e-9)
	require.True(t, restored.Group.AllowBalanceOverflow)

	// Stale v29 snapshot must be rejected so rolling window & overflow fields refresh from DB.
	cached.Snapshot.Version = 29
	staleKey, staleUsed, err := svc.applyAuthCacheEntry(apiKey.Key, &cached)
	require.NoError(t, err)
	require.False(t, staleUsed)
	require.Nil(t, staleKey)
}

func TestGateways_OverflowedSubscriptionGroupBillsToBalance(t *testing.T) {
	t.Parallel()

	groupID := int64(88)
	limit := 2.0
	subGroup := &Group{
		ID:                   groupID,
		Name:                 "OpenCode Go",
		Platform:             PlatformAnthropic,
		Status:               StatusActive,
		Hydrated:             true,
		SubscriptionType:     SubscriptionTypeSubscription,
		RateMultiplier:       1.0,
		WindowHours:          5,
		WindowLimitUSD:       &limit,
		AllowBalanceOverflow: true,
	}

	t.Run("gateway_service_record_usage_bills_balance_when_subscription_nil", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		userRepo := &openAIRecordUsageUserRepoStub{}
		subRepo := &openAIRecordUsageSubRepoStub{}
		billingRepo := &rollingWindowUsageBillingRepoStub{}
		svc := newGatewayRecordUsageServiceForTest(usageRepo, userRepo, subRepo)
		svc.usageBillingRepo = billingRepo

		apiKey := &APIKey{
			ID:      301,
			UserID:  401,
			GroupID: &groupID,
			User:    &User{ID: 401, Balance: 50.0},
			Group:   subGroup,
		}
		err := svc.RecordUsage(context.Background(), &RecordUsageInput{
			Result: &ForwardResult{
				RequestID: "req-overflow-anthropic",
				Model:     "claude-sonnet-4-5",
				Usage:     ClaudeUsage{InputTokens: 1000, OutputTokens: 500},
			},
			APIKey:       apiKey,
			User:         apiKey.User,
			Account:      &Account{ID: 501, Platform: PlatformAnthropic},
			Subscription: nil, // cleared by middleware on Extra Usage overflow
		})
		require.NoError(t, err)
		require.NotNil(t, usageRepo.lastLog)
		require.Equal(t, BillingTypeBalance, usageRepo.lastLog.BillingType)
		require.Nil(t, usageRepo.lastLog.SubscriptionID)
		require.Equal(t, 1, billingRepo.calls)
		require.NotNil(t, billingRepo.lastCmd)
		require.Nil(t, billingRepo.lastCmd.SubscriptionID)
		require.Zero(t, billingRepo.lastCmd.SubscriptionCost)
		require.Greater(t, billingRepo.lastCmd.BalanceCost, 0.0)
		require.Equal(t, 0, subRepo.incrementCalls)
	})

	t.Run("openai_gateway_service_record_usage_bills_balance_when_subscription_nil", func(t *testing.T) {
		usageRepo := &openAIRecordUsageLogRepoStub{inserted: true}
		userRepo := &openAIRecordUsageUserRepoStub{}
		subRepo := &openAIRecordUsageSubRepoStub{}
		billingRepo := &rollingWindowUsageBillingRepoStub{}
		svc := newOpenAIRecordUsageServiceWithBillingRepoForTest(usageRepo, billingRepo, userRepo, subRepo, nil)

		openAISubGroup := *subGroup
		openAISubGroup.Platform = PlatformOpenAI
		apiKey := &APIKey{
			ID:      302,
			UserID:  402,
			GroupID: &groupID,
			User:    &User{ID: 402, Balance: 50.0},
			Group:   &openAISubGroup,
		}
		err := svc.RecordUsage(context.Background(), &OpenAIRecordUsageInput{
			Result: &OpenAIForwardResult{
				RequestID: "req-overflow-openai",
				Model:     "gpt-5",
				Usage:     OpenAIUsage{InputTokens: 1000, OutputTokens: 500},
			},
			APIKey:       apiKey,
			User:         apiKey.User,
			Account:      &Account{ID: 502, Platform: PlatformOpenAI},
			Subscription: nil, // cleared by middleware on Extra Usage overflow
		})
		require.NoError(t, err)
		require.NotNil(t, usageRepo.lastLog)
		require.Equal(t, BillingTypeBalance, usageRepo.lastLog.BillingType)
		require.Nil(t, usageRepo.lastLog.SubscriptionID)
		require.Equal(t, 1, billingRepo.calls)
		require.NotNil(t, billingRepo.lastCmd)
		require.Nil(t, billingRepo.lastCmd.SubscriptionID)
		require.Zero(t, billingRepo.lastCmd.SubscriptionCost)
		require.Greater(t, billingRepo.lastCmd.BalanceCost, 0.0)
		require.Equal(t, 0, subRepo.incrementCalls)
	})
}

func TestSubscriptionRollingWindowRegressionFixes(t *testing.T) {
	t.Run("overlay_live_usage_tolerates_redis_unix_second_truncation", func(t *testing.T) {
		now := time.Date(2026, 12, 19, 12, 30, 0, 0, time.UTC)
		dbWindowStart := time.Date(2026, 12, 19, 12, 0, 5, 456789000, time.UTC) // Postgres sub-second timestamp
		redisWindowStart := time.Unix(dbWindowStart.Unix(), 0).UTC()           // Redis integer Unix second

		limit := 12.0
		group := &Group{
			ID:                   42,
			SubscriptionType:     SubscriptionTypeSubscription,
			WindowHours:          5,
			WindowLimitUSD:       &limit,
			AllowBalanceOverflow: true,
		}
		sub := &UserSubscription{
			ID:                501,
			UserID:            77,
			GroupID:           42,
			StartsAt:          now.Add(-2 * time.Hour),
			ExpiresAt:         now.Add(24 * time.Hour),
			Status:            SubscriptionStatusActive,
			WindowStart:       &dbWindowStart,
			WindowUsageUSD:    5.0, // stale L1 cache
			OverflowToBalance: true,
		}

		cacheStub := &rollingWindowBillingCacheStub{
			subData: &SubscriptionCacheData{
				Status:            SubscriptionStatusActive,
				ExpiresAt:         sub.ExpiresAt,
				WindowStart:       &redisWindowStart,
				WindowUsage:       12.5, // fresh Redis usage
				OverflowToBalance: true,
			},
		}
		billingSvc := NewBillingCacheService(cacheStub, nil, nil, nil, nil, nil, &config.Config{}, nil)
		t.Cleanup(billingSvc.Stop)
		svc := NewSubscriptionService(nil, &rollingWindowSubRepoStub{sub: sub}, billingSvc, nil, nil)
		svc.now = func() time.Time { return now }

		svc.OverlayLiveBillingUsage(context.Background(), sub, group)
		require.InDelta(t, 12.5, sub.WindowUsageUSD, 1e-9)

		_, err := svc.ValidateAndCheckLimits(sub, group)
		require.ErrorIs(t, err, ErrWindowLimitExceeded)
	})

	t.Run("exact_limit_equality_matches_billing_cache_for_daily_weekly_monthly", func(t *testing.T) {
		limit := 10.0
		group := &Group{
			DailyLimitUSD:   &limit,
			WeeklyLimitUSD:  &limit,
			MonthlyLimitUSD: &limit,
		}
		sub := &UserSubscription{
			DailyUsageUSD:   10.0,
			WeeklyUsageUSD:  10.0,
			MonthlyUsageUSD: 10.0,
		}
		require.False(t, sub.CheckDailyLimit(group, 0))
		require.False(t, sub.CheckWeeklyLimit(group, 0))
		require.False(t, sub.CheckMonthlyLimit(group, 0))
		// Strictly under limit with additionalCost == 0 passes; additionalCost pushing to exact limit passes.
		sub.DailyUsageUSD = 9.0
		require.True(t, sub.CheckDailyLimit(group, 0))
		require.True(t, sub.CheckDailyLimit(group, 1.0))
		require.False(t, sub.CheckDailyLimit(group, 1.01))
	})

	t.Run("calculate_progress_clamps_window_resets_at_to_expires_at", func(t *testing.T) {
		now := time.Date(2026, 12, 19, 10, 30, 0, 0, time.UTC)
		windowStart := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
		expiresAt := time.Date(2026, 12, 19, 13, 0, 0, 0, time.UTC) // Only 3h left (< 5h window)
		limit := 12.0
		group := &Group{
			ID:               42,
			Name:             "OpenCode Go",
			SubscriptionType: SubscriptionTypeSubscription,
			WindowHours:      5,
			WindowLimitUSD:   &limit,
		}
		sub := &UserSubscription{
			ID:             501,
			UserID:         77,
			GroupID:        42,
			StartsAt:       windowStart,
			ExpiresAt:      expiresAt,
			Status:         SubscriptionStatusActive,
			WindowStart:    &windowStart,
			WindowUsageUSD: 3.0,
		}
		svc := NewSubscriptionService(nil, &rollingWindowSubRepoStub{sub: sub}, nil, nil, nil)
		svc.now = func() time.Time { return now }

		progress := svc.calculateProgress(sub, group)
		require.NotNil(t, progress.Window)
		require.True(t, progress.Window.ResetsAt.Equal(expiresAt), "resets_at %v should clamp to expires_at %v", progress.Window.ResetsAt, expiresAt)
	})
}
