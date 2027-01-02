//go:build unit

package service

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type videoRelayReconcileMemCache struct {
	mu      sync.Mutex
	pending map[string][]byte
	billed  map[string]bool
	tasks   map[string][]byte
	dueAt   map[string]time.Time
}

func newVideoRelayReconcileMemCache() *videoRelayReconcileMemCache {
	return &videoRelayReconcileMemCache{
		pending: make(map[string][]byte),
		billed:  make(map[string]bool),
		tasks:   make(map[string][]byte),
		dueAt:   make(map[string]time.Time),
	}
}

func (c *videoRelayReconcileMemCache) GetSessionAccountID(context.Context, int64, string) (int64, error) {
	return 0, ErrStickySessionNotFound
}
func (c *videoRelayReconcileMemCache) SetSessionAccountID(context.Context, int64, string, int64, time.Duration) error {
	return nil
}
func (c *videoRelayReconcileMemCache) RefreshSessionTTL(context.Context, int64, string, time.Duration) error {
	return nil
}
func (c *videoRelayReconcileMemCache) DeleteSessionAccountID(context.Context, int64, string) error {
	return nil
}
func (c *videoRelayReconcileMemCache) SetReasoningContent(context.Context, string, string, time.Duration) error {
	return nil
}
func (c *videoRelayReconcileMemCache) GetReasoningContent(context.Context, string) (string, error) {
	return "", ErrReasoningContentNotFound
}

func (c *videoRelayReconcileMemCache) SetGrokVideoPendingBilling(_ context.Context, key string, payload []byte, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending[key] = append([]byte(nil), payload...)
	return nil
}

func (c *videoRelayReconcileMemCache) GetGrokVideoPendingBilling(_ context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.pending[key], nil
}

func (c *videoRelayReconcileMemCache) ClaimGrokVideoBilled(_ context.Context, key string, _ time.Duration) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.billed[key] {
		return false, nil
	}
	c.billed[key] = true
	return true, nil
}

func (c *videoRelayReconcileMemCache) IsGrokVideoBilled(_ context.Context, key string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.billed[key], nil
}

func (c *videoRelayReconcileMemCache) ReleaseGrokVideoBilled(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.billed, key)
	return nil
}

func (c *videoRelayReconcileMemCache) UpsertVideoRelayReconcileTask(_ context.Context, key string, payload []byte, nextCheckAt time.Time, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tasks[key] = append([]byte(nil), payload...)
	c.dueAt[key] = nextCheckAt
	return nil
}

func (c *videoRelayReconcileMemCache) ListDueVideoRelayReconcileTasks(_ context.Context, now time.Time, limit int64) ([]string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []string
	for k, due := range c.dueAt {
		if !due.After(now) {
			out = append(out, k)
			if limit > 0 && int64(len(out)) >= limit {
				break
			}
		}
	}
	return out, nil
}

func (c *videoRelayReconcileMemCache) GetVideoRelayReconcileTask(_ context.Context, key string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tasks[key], nil
}

func (c *videoRelayReconcileMemCache) RemoveVideoRelayReconcileTask(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.tasks, key)
	delete(c.dueAt, key)
	return nil
}

type videoRelayReconcileAccountRepo struct {
	AccountRepository
	accounts map[int64]*Account
}

func (r *videoRelayReconcileAccountRepo) GetByID(_ context.Context, id int64) (*Account, error) {
	acc, ok := r.accounts[id]
	if !ok {
		return nil, ErrAccountNotFound
	}
	return acc, nil
}

type videoRelayReconcileAPIKeyRepo struct {
	APIKeyRepository
	keys map[int64]*APIKey
}

func (r *videoRelayReconcileAPIKeyRepo) GetByID(_ context.Context, id int64) (*APIKey, error) {
	key, ok := r.keys[id]
	if !ok {
		return nil, ErrAPIKeyNotFound
	}
	return key, nil
}

type videoRelayReconcileUserRepo struct {
	UserRepository
	users map[int64]*User
}

func (r *videoRelayReconcileUserRepo) GetByID(_ context.Context, id int64) (*User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

type videoRelayReconcileGroupRepo struct {
	GroupRepository
	groups map[int64]*Group
}

func (r *videoRelayReconcileGroupRepo) GetByID(_ context.Context, id int64) (*Group, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	return g, nil
}

type videoRelayReconcileBillingRepo struct {
	UsageBillingRepository
	mu   sync.Mutex
	cmds []*UsageBillingCommand
	err  error
}

func (r *videoRelayReconcileBillingRepo) Apply(_ context.Context, cmd *UsageBillingCommand) (*UsageBillingApplyResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.err != nil {
		return nil, r.err
	}
	copied := *cmd
	r.cmds = append(r.cmds, &copied)
	return &UsageBillingApplyResult{Applied: true}, nil
}

type videoRelayReconcileUsageLogRepo struct {
	UsageLogRepository
	mu   sync.Mutex
	logs []*UsageLog
}

func (r *videoRelayReconcileUsageLogRepo) Create(_ context.Context, log *UsageLog) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *log
	r.logs = append(r.logs, &copied)
	return true, nil
}

func newPixVerseReconcilerTestRig(
	t *testing.T,
	responses []*http.Response,
	apiKeyDeleted bool,
) (
	*VideoRelayReconcilerService,
	*OpenAIGatewayService,
	*videoRelayReconcileMemCache,
	*happyWanSequentialUpstreamStub,
	*videoRelayReconcileBillingRepo,
	*videoRelayReconcileUsageLogRepo,
	*time.Time,
) {
	t.Helper()
	p := func(v float64) *float64 { return &v }
	groupID := int64(501)
	user := &User{ID: 101, Email: "video@example.com", Balance: 100}
	group := &Group{ID: groupID, Name: "AI Video", Platform: PlatformVideo, RateMultiplier: 1.0}
	apiKey := &APIKey{ID: 202, UserID: user.ID, GroupID: &groupID, User: user, Group: group}
	account := videoRelayTestAccount()

	channelSvc := newTestChannelServiceWithCache(t, &channelCache{
		pricingByGroupModel: map[channelModelKey]*ChannelModelPricing{
			{groupID: groupID, platform: PlatformVideo, model: "pixverse-v7"}: {
				Platform:    PlatformVideo,
				Models:      []string{"pixverse-v7"},
				BillingMode: BillingModeVideo,
				Intervals: []PricingInterval{
					{TierLabel: "480P", PerRequestPrice: p(0.04)},
					{TierLabel: "2K", PerRequestPrice: p(0.17)},
				},
			},
		},
		channelByGroupID: map[int64]*Channel{
			groupID: {ID: 88, Status: StatusActive},
		},
		groupPlatform:           map[int64]string{groupID: PlatformVideo},
		wildcardByGroupPlatform: map[channelGroupPlatformKey][]*wildcardPricingEntry{},
		mappingByGroupModel:     map[channelModelKey]string{},
	})
	resolver := NewModelPricingResolver(channelSvc, nil)

	cache := newVideoRelayReconcileMemCache()
	upstream := &happyWanSequentialUpstreamStub{responses: responses}
	billingRepo := &videoRelayReconcileBillingRepo{}
	usageLogRepo := &videoRelayReconcileUsageLogRepo{}
	cfg := &config.Config{}

	accRepo := &videoRelayReconcileAccountRepo{accounts: map[int64]*Account{account.ID: account}}
	keyMap := map[int64]*APIKey{}
	if !apiKeyDeleted {
		keyMap[apiKey.ID] = apiKey
	}
	keyRepo := &videoRelayReconcileAPIKeyRepo{keys: keyMap}
	userRepo := &videoRelayReconcileUserRepo{users: map[int64]*User{user.ID: user}}
	groupRepo := &videoRelayReconcileGroupRepo{groups: map[int64]*Group{group.ID: group}}

	gateway := NewOpenAIGatewayService(
		accRepo, usageLogRepo, billingRepo, userRepo, nil, nil, cache, cfg,
		nil, nil, NewBillingService(cfg, nil), nil, nil, upstream, &DeferredService{},
		nil, nil, nil, nil, nil, nil, nil,
	)
	gateway.channelService = channelSvc
	gateway.resolver = resolver

	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	reconciler := NewVideoRelayReconcilerService(
		gateway, accRepo, keyRepo, nil, userRepo, groupRepo, nil, time.Second,
	)
	reconciler.nowFn = func() time.Time { return now }
	return reconciler, gateway, cache, upstream, billingRepo, usageLogRepo, &now
}

func TestVideoRelayReconcilerSettlesUnpolledPixVerseAfterProvisionalBecomesFinal(t *testing.T) {
	reconciler, gateway, cache, upstream, billingRepo, usageLogRepo, now := newPixVerseReconcilerTestRig(t, []*http.Response{
		// 1st poll: completed but still provisional (no reference_video_seconds yet) -> MUST NOT settle $10.20!
		grokMediaContentStatusResponse(`{"id":"pix_unpolled","model":"pixverse-v7","status":"completed","usage":{"state":"provisional","seconds":60,"resolution":"2k"}}`),
		// 2nd poll: final usage with 10s reference video -> settles exact $11.90 (70 * $0.17)!
		grokMediaContentStatusResponse(`{"id":"pix_unpolled","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`),
	}, false)

	ctx := context.Background()
	task := VideoRelayReconcileTask{
		TaskKey:                VideoRelayTaskKey("pix_unpolled"),
		UserID:                 101,
		APIKeyID:               202,
		GroupID:                501,
		AccountID:              71,
		QuotaPlatform:          PlatformVideo,
		Model:                  "pixverse-v7",
		BillingModel:           "pixverse-v7",
		VideoResolution:        VideoBillingResolution2K,
		VideoDurationSeconds:   60,
		VideoHasReferenceVideo: true,
		PricingAt:              *now,
		CreatedAt:              *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, task, *now))

	// Tick 1: provisional -> 0 settled, 0 billing commands, task remains indexed for retry.
	require.Equal(t, 0, reconciler.ReconcileOnce(ctx))
	require.Empty(t, billingRepo.cmds)
	require.Len(t, cache.tasks, 1)

	// Advance past 15s expedited retry delay.
	*now = now.Add(20 * time.Second)
	require.Equal(t, 1, reconciler.ReconcileOnce(ctx))
	require.Len(t, billingRepo.cmds, 1)
	require.InDelta(t, 11.90, billingRepo.cmds[0].BalanceCost, 1e-9)
	require.Equal(t, StableGrokVideoBillingRequestID("video:pix_unpolled"), billingRepo.cmds[0].RequestID)
	require.Len(t, usageLogRepo.logs, 1)
	require.NotNil(t, usageLogRepo.logs[0].VideoDurationSeconds)
	require.Equal(t, 70, *usageLogRepo.logs[0].VideoDurationSeconds)
	require.InDelta(t, 11.90, usageLogRepo.logs[0].ActualCost, 1e-9)
	require.Empty(t, cache.tasks)

	// Tick 3: nothing left, zero extra upstream calls.
	*now = now.Add(time.Minute)
	require.Equal(t, 0, reconciler.ReconcileOnce(ctx))
	require.Len(t, upstream.requests, 2)
}

func TestVideoRelayReconcilerSkipsAlreadyClaimedAndCleansFailedTasks(t *testing.T) {
	reconciler, gateway, cache, upstream, billingRepo, _, now := newPixVerseReconcilerTestRig(t, []*http.Response{
		grokMediaContentStatusResponse(`{"id":"pix_failed","status":"failed","error":{"message":"moderation"}}`),
	}, false)

	ctx := context.Background()
	// Task 1: already claimed by live client -> reconciler makes 0 upstream calls and removes index.
	claimedTask := VideoRelayReconcileTask{
		TaskKey:   VideoRelayTaskKey("pix_claimed"),
		UserID:    101,
		APIKeyID:  202,
		GroupID:   501,
		AccountID: 71,
		Model:     "pixverse-v7",
		CreatedAt: *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, claimedTask, *now))
	ok, err := gateway.ClaimGrokVideoBilling(ctx, claimedTask.TaskKey, 101, 202)
	require.NoError(t, err)
	require.True(t, ok)

	// Task 2: terminal failure -> zero charge and removed from index.
	failedTask := VideoRelayReconcileTask{
		TaskKey:   VideoRelayTaskKey("pix_failed"),
		UserID:    101,
		APIKeyID:  202,
		GroupID:   501,
		AccountID: 71,
		Model:     "pixverse-v7",
		CreatedAt: *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, failedTask, *now))

	require.Equal(t, 0, reconciler.ReconcileOnce(ctx))
	require.Empty(t, billingRepo.cmds)
	require.Empty(t, cache.tasks)
	require.Len(t, upstream.requests, 1)
	require.Contains(t, upstream.requests[0].URL.Path, "/v1/videos/pix_failed")
}

func TestVideoRelayReconcilerStillBillsWhenAPIKeyDeletedMidGeneration(t *testing.T) {
	reconciler, gateway, cache, _, billingRepo, _, now := newPixVerseReconcilerTestRig(t, []*http.Response{
		grokMediaContentStatusResponse(`{"id":"pix_delkey","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`),
	}, true)

	ctx := context.Background()
	task := VideoRelayReconcileTask{
		TaskKey:                VideoRelayTaskKey("pix_delkey"),
		UserID:                 101,
		APIKeyID:               202,
		GroupID:                501,
		AccountID:              71,
		QuotaPlatform:          PlatformVideo,
		Model:                  "pixverse-v7",
		BillingModel:           "pixverse-v7",
		VideoResolution:        VideoBillingResolution2K,
		VideoDurationSeconds:   60,
		VideoHasReferenceVideo: true,
		PricingAt:              *now,
		CreatedAt:              *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, task, *now))

	require.Equal(t, 1, reconciler.ReconcileOnce(ctx))
	require.Len(t, billingRepo.cmds, 1)
	require.Equal(t, int64(101), billingRepo.cmds[0].UserID)
	require.InDelta(t, 11.90, billingRepo.cmds[0].BalanceCost, 1e-9)
	require.Empty(t, cache.tasks)
}

func TestVideoRelayReconcilerReleasesClaimAndRetriesOnBillingWriteFailure(t *testing.T) {
	reconciler, gateway, cache, _, billingRepo, _, now := newPixVerseReconcilerTestRig(t, []*http.Response{
		grokMediaContentStatusResponse(`{"id":"pix_retry","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`),
		grokMediaContentStatusResponse(`{"id":"pix_retry","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`),
	}, false)

	ctx := context.Background()
	task := VideoRelayReconcileTask{
		TaskKey:                VideoRelayTaskKey("pix_retry"),
		UserID:                 101,
		APIKeyID:               202,
		GroupID:                501,
		AccountID:              71,
		QuotaPlatform:          PlatformVideo,
		Model:                  "pixverse-v7",
		BillingModel:           "pixverse-v7",
		VideoResolution:        VideoBillingResolution2K,
		VideoDurationSeconds:   60,
		VideoHasReferenceVideo: true,
		PricingAt:              *now,
		CreatedAt:              *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, task, *now))

	// First attempt fails billing write -> claim released and task rescheduled.
	billingRepo.err = errors.New("temporary db outage")
	require.Equal(t, 0, reconciler.ReconcileOnce(ctx))
	claimed, err := gateway.IsGrokVideoBillingClaimed(ctx, task.TaskKey, 101, 202)
	require.NoError(t, err)
	require.False(t, claimed)
	require.Len(t, cache.tasks, 1)

	// Second attempt succeeds once DB recovers.
	billingRepo.err = nil
	*now = now.Add(20 * time.Second)
	require.Equal(t, 1, reconciler.ReconcileOnce(ctx))
	require.Len(t, billingRepo.cmds, 1)
	require.InDelta(t, 11.90, billingRepo.cmds[0].BalanceCost, 1e-9)
	require.Empty(t, cache.tasks)
}

func TestVideoRelayReconcilerFallsBackAfterProvisionalGraceElapsed(t *testing.T) {
	reconciler, gateway, cache, _, billingRepo, _, now := newPixVerseReconcilerTestRig(t, []*http.Response{
		grokMediaContentStatusResponse(`{"id":"pix_stuck","model":"pixverse-v7","status":"completed","usage":{"state":"provisional","seconds":60,"resolution":"2k"}}`),
		grokMediaContentStatusResponse(`{"id":"pix_stuck","model":"pixverse-v7","status":"completed","usage":{"state":"provisional","seconds":60,"resolution":"2k"}}`),
	}, false)
	reconciler.provisionalGraceWindow = 30 * time.Minute

	ctx := context.Background()
	task := VideoRelayReconcileTask{
		TaskKey:                VideoRelayTaskKey("pix_stuck"),
		UserID:                 101,
		APIKeyID:               202,
		GroupID:                501,
		AccountID:              71,
		QuotaPlatform:          PlatformVideo,
		Model:                  "pixverse-v7",
		BillingModel:           "pixverse-v7",
		VideoResolution:        VideoBillingResolution2K,
		VideoDurationSeconds:   60,
		VideoHasReferenceVideo: true,
		PricingAt:              *now,
		CreatedAt:              *now,
	}
	require.NoError(t, gateway.EnqueueVideoRelayReconcileTask(ctx, task, *now))

	// Tick 1: starts provisional grace timer without settling.
	require.Equal(t, 0, reconciler.ReconcileOnce(ctx))
	require.Empty(t, billingRepo.cmds)

	// After 31m stuck in provisional, reconciler settles best available usage instead of losing 100%.
	*now = now.Add(31 * time.Minute)
	require.Equal(t, 1, reconciler.ReconcileOnce(ctx))
	require.Len(t, billingRepo.cmds, 1)
	require.InDelta(t, 10.20, billingRepo.cmds[0].BalanceCost, 1e-9)
	require.Empty(t, cache.tasks)
}
