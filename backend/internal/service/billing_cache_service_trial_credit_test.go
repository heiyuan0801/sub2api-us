//go:build unit

package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type trialCreditBalanceCacheStub struct {
	billingCacheWorkerStub
	mu                  sync.Mutex
	balances            map[int64]float64
	subscriptions       map[int64]*SubscriptionCacheData
	lastReservedBalance float64
	inflightUsed        float64
}

func (s *trialCreditBalanceCacheStub) GetUserBalance(_ context.Context, userID int64) (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.balances[userID], nil
}

func (s *trialCreditBalanceCacheStub) GetSubscriptionCache(_ context.Context, _ int64, groupID int64) (*SubscriptionCacheData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sub, ok := s.subscriptions[groupID]; ok {
		return sub, nil
	}
	return nil, ErrSubscriptionNotFound
}

func (s *trialCreditBalanceCacheStub) ReserveInflightBalance(_ context.Context, _ int64, _ string, amount, balance float64, _ time.Duration) (bool, float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastReservedBalance = balance
	if s.inflightUsed+amount > balance {
		return false, s.inflightUsed, nil
	}
	s.inflightUsed += amount
	return true, s.inflightUsed, nil
}

func (s *trialCreditBalanceCacheStub) ReleaseInflightBalance(_ context.Context, _ int64, _ string) error {
	return nil
}

func (s *trialCreditBalanceCacheStub) ReserveInflightScope(_ context.Context, _ int64, _ string, _ string, _ float64, _ time.Duration) (float64, error) {
	return 0, nil
}

func (s *trialCreditBalanceCacheStub) ReleaseInflightScope(_ context.Context, _ int64, _ string, _ string) error {
	return nil
}

type trialCreditPolicyStub struct {
	allowedIDs map[int64]struct{}
}

func (p *trialCreditPolicyStub) IsTrialCreditGroupAllowed(_ context.Context, groupID *int64) (bool, bool) {
	if len(p.allowedIDs) == 0 {
		return true, false
	}
	if groupID == nil || *groupID <= 0 {
		return false, true
	}
	_, ok := p.allowedIDs[*groupID]
	return ok, true
}

type trialCreditWalletStub struct {
	remaining map[int64]float64
	err       error
}

func (w *trialCreditWalletStub) GetUserRemainingTrialCredit(_ context.Context, userID int64) (float64, error) {
	if w.err != nil {
		return 0, w.err
	}
	return w.remaining[userID], nil
}

type trialCreditMutableSettingRepo struct {
	SettingRepository
	mu     sync.Mutex
	values map[string]string
}

func (r *trialCreditMutableSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return v, nil
}

func (r *trialCreditMutableSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *trialCreditMutableSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func (r *trialCreditMutableSettingRepo) SetMultiple(_ context.Context, settings map[string]string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.values == nil {
		r.values = map[string]string{}
	}
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}

type trialCreditCaptureBillingRepo struct {
	UsageBillingRepository
	cmds []*UsageBillingCommand
}

func (r *trialCreditCaptureBillingRepo) Apply(_ context.Context, cmd *UsageBillingCommand) (*UsageBillingApplyResult, error) {
	r.cmds = append(r.cmds, cmd)
	return &UsageBillingApplyResult{Applied: true}, nil
}

func TestBillingCacheService_TrialCreditAllowedGroupsEnforcement(t *testing.T) {
	ctx := context.Background()
	cache := &trialCreditBalanceCacheStub{
		balances: map[int64]float64{
			1: 1.0,  // pure trial user (B=1.0, T=1.0, P=0)
			2: 11.0, // hybrid user (B=11.0, T=1.0, P=10.0)
			3: 5.0,  // pure paid user (B=5.0, T=0, P=5.0)
			4: 0.0,  // empty balance user
		},
		subscriptions: map[int64]*SubscriptionCacheData{
			20: {
				Status:    SubscriptionStatusActive,
				ExpiresAt: time.Now().Add(24 * time.Hour),
			},
		},
	}
	policy := &trialCreditPolicyStub{
		allowedIDs: map[int64]struct{}{10: {}},
	}
	wallet := &trialCreditWalletStub{
		remaining: map[int64]float64{
			1: 1.0,
			2: 1.0,
			3: 0.0,
			4: 0.0,
		},
	}

	svc := NewBillingCacheService(cache, nil, nil, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(svc.Stop)
	svc.SetTrialCreditPolicy(policy, wallet)

	allowedGroup := &Group{ID: 10, SubscriptionType: SubscriptionTypeStandard}
	restrictedGroup := &Group{ID: 20, SubscriptionType: SubscriptionTypeStandard}
	subGroup := &Group{ID: 20, SubscriptionType: SubscriptionTypeSubscription}
	activeSub := &UserSubscription{ID: 99, UserID: 1, GroupID: 20, Status: SubscriptionStatusActive}

	// Pure trial user: allowed in group 10, blocked in group 20 and ungrouped
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 1}, &APIKey{ID: 1}, allowedGroup, nil, PlatformOpenAI))
	require.ErrorIs(t, svc.CheckBillingEligibility(ctx, &User{ID: 1}, &APIKey{ID: 1}, restrictedGroup, nil, PlatformOpenAI), ErrTrialCreditGroupRestricted)
	require.ErrorIs(t, svc.CheckBillingEligibility(ctx, &User{ID: 1}, &APIKey{ID: 1}, nil, nil, PlatformOpenAI), ErrTrialCreditGroupRestricted)

	// Subscription group is exempt from trial credit balance restriction
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 1}, &APIKey{ID: 1}, subGroup, activeSub, PlatformOpenAI))

	// Hybrid user: paid balance ($10) allows restricted group
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 2}, &APIKey{ID: 2}, restrictedGroup, nil, PlatformOpenAI))
	// Once paid balance is depleted down to only trial credit ($1.0), restricted group blocks while allowed group still works
	cache.mu.Lock()
	cache.balances[2] = 1.0
	cache.mu.Unlock()
	require.ErrorIs(t, svc.CheckBillingEligibility(ctx, &User{ID: 2}, &APIKey{ID: 2}, restrictedGroup, nil, PlatformOpenAI), ErrTrialCreditGroupRestricted)
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 2}, &APIKey{ID: 2}, allowedGroup, nil, PlatformOpenAI))

	// Pure paid user: allowed everywhere
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 3}, &APIKey{ID: 3}, restrictedGroup, nil, PlatformOpenAI))

	// Zero balance user gets ErrInsufficientBalance (not ErrTrialCreditGroupRestricted)
	require.ErrorIs(t, svc.CheckBillingEligibility(ctx, &User{ID: 4}, &APIKey{ID: 4}, restrictedGroup, nil, PlatformOpenAI), ErrInsufficientBalance)

	// When restriction is cleared (empty allowed list), pure trial user can use any group
	policy.allowedIDs = nil
	require.NoError(t, svc.CheckBillingEligibility(ctx, &User{ID: 1}, &APIKey{ID: 1}, restrictedGroup, nil, PlatformOpenAI))
}

func TestBillingCacheService_ReserveFixedChargeAndInflightRespectTrialRestriction(t *testing.T) {
	ctx := context.Background()
	cache := &trialCreditBalanceCacheStub{
		balances: map[int64]float64{
			10: 1.5, // total $1.50 = $1.00 trial + $0.50 paid
		},
	}
	policy := &trialCreditPolicyStub{
		allowedIDs: map[int64]struct{}{10: {}},
	}
	wallet := &trialCreditWalletStub{
		remaining: map[int64]float64{10: 1.0},
	}

	cfg := &config.Config{}
	cfg.Billing.InflightReservation.Enabled = true
	svc := NewBillingCacheService(cache, nil, nil, nil, nil, nil, cfg, nil)
	t.Cleanup(svc.Stop)
	svc.SetTrialCreditPolicy(policy, wallet)

	user := &User{ID: 10}
	allowedGroup := &Group{ID: 10, SubscriptionType: SubscriptionTypeStandard}
	restrictedGroup := &Group{ID: 20, SubscriptionType: SubscriptionTypeStandard}

	// Fixed charge $0.80 in restricted group exceeds paid balance ($0.50) -> ErrTrialCreditGroupRestricted
	_, err := svc.ReserveFixedCharge(ctx, user, &APIKey{ID: 1}, restrictedGroup, nil, 0.8)
	require.ErrorIs(t, err, ErrTrialCreditGroupRestricted)

	// Fixed charge $0.40 in restricted group fits in paid balance ($0.50) -> allowed, and passes spendable=0.50 to inflight cache
	res, err := svc.ReserveFixedCharge(ctx, user, &APIKey{ID: 1}, restrictedGroup, nil, 0.4)
	require.NoError(t, err)
	require.NotNil(t, res)
	require.InDelta(t, 0.5, cache.lastReservedBalance, 1e-9)

	// Second inflight charge of $0.20 in restricted group exceeds remaining paid headroom ($0.50 - $0.40 = $0.10) -> ErrTrialCreditGroupRestricted
	_, err = svc.reserveInflight(ctx, user, restrictedGroup, nil, 0.2, false, false)
	require.ErrorIs(t, err, ErrTrialCreditGroupRestricted)

	// Allowed group sees full $1.50 balance (so $0.40 existing + $1.00 new <= $1.50)
	res2, err := svc.reserveInflight(ctx, user, allowedGroup, nil, 1.0, false, false)
	require.NoError(t, err)
	require.NotNil(t, res2)
	require.InDelta(t, 1.5, cache.lastReservedBalance, 1e-9)
}

func TestSettingService_TrialCreditAllowedGroupsCacheAndUsageBillingDeductible(t *testing.T) {
	ctx := context.Background()
	repo := &trialCreditMutableSettingRepo{
		values: map[string]string{
			SettingKeyTrialCreditAllowedGroupIDs: "[10, 12]",
		},
	}
	settingSvc := NewSettingService(repo, &config.Config{})

	gid10 := int64(10)
	gid99 := int64(99)
	allowed, restricted := settingSvc.IsTrialCreditGroupAllowed(ctx, &gid10)
	require.True(t, allowed)
	require.True(t, restricted)

	allowed, restricted = settingSvc.IsTrialCreditGroupAllowed(ctx, &gid99)
	require.False(t, allowed)
	require.True(t, restricted)

	// Updating settings refreshes the cache immediately
	require.NoError(t, settingSvc.UpdateSettings(ctx, &SystemSettings{
		TrialCreditAllowedGroupIDs: []int64{99},
	}))
	allowed, restricted = settingSvc.IsTrialCreditGroupAllowed(ctx, &gid99)
	require.True(t, allowed)
	require.True(t, restricted)
	allowed, restricted = settingSvc.IsTrialCreditGroupAllowed(ctx, &gid10)
	require.False(t, allowed)
	require.True(t, restricted)

	// Verify applyUsageBilling marks TrialCreditDeductible based on group allowlist
	// while keeping RequestFingerprint completely unchanged.
	billingCacheSvc := NewBillingCacheService(&trialCreditBalanceCacheStub{}, nil, nil, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(billingCacheSvc.Stop)
	billingCacheSvc.SetTrialCreditPolicy(settingSvc, &trialCreditWalletStub{})

	captureRepo := &trialCreditCaptureBillingRepo{}
	deps := &billingDeps{
		billingCacheService: billingCacheSvc,
		deferredService:     &DeferredService{},
	}

	_, err := applyUsageBilling(ctx, "req-allowed", nil, &postUsageBillingParams{
		Cost:    &CostBreakdown{ActualCost: 0.25, TotalCost: 0.25},
		User:    &User{ID: 7},
		APIKey:  &APIKey{ID: 1, GroupID: &gid99},
		Account: &Account{ID: 2, Type: AccountTypeAPIKey},
	}, deps, captureRepo)
	require.NoError(t, err)

	_, err = applyUsageBilling(ctx, "req-restricted", nil, &postUsageBillingParams{
		Cost:    &CostBreakdown{ActualCost: 0.25, TotalCost: 0.25},
		User:    &User{ID: 7},
		APIKey:  &APIKey{ID: 1, GroupID: &gid10},
		Account: &Account{ID: 2, Type: AccountTypeAPIKey},
	}, deps, captureRepo)
	require.NoError(t, err)

	require.Len(t, captureRepo.cmds, 2)
	require.True(t, captureRepo.cmds[0].TrialCreditDeductible)
	require.False(t, captureRepo.cmds[1].TrialCreditDeductible)

	// Fingerprint invariance check
	cmdA := &UsageBillingCommand{RequestID: "fp-1", APIKeyID: 1, UserID: 7, AccountID: 2, BalanceCost: 0.25, TrialCreditDeductible: true}
	cmdB := &UsageBillingCommand{RequestID: "fp-1", APIKeyID: 1, UserID: 7, AccountID: 2, BalanceCost: 0.25, TrialCreditDeductible: false}
	cmdA.Normalize()
	cmdB.Normalize()
	require.Equal(t, cmdA.RequestFingerprint, cmdB.RequestFingerprint)
}
