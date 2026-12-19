//go:build unit

package server_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// e2eOpenCodeGoStore simulates PostgreSQL state for the OpenCode Go end-to-end
// subscription simulation (paired with a real miniredis server, real Ristretto L1
// subscription cache, real BillingCacheService, real SubscriptionService, real
// APIKeyAuth / APIKeyAuthGoogle middlewares, and real user/admin HTTP handlers).
type e2eOpenCodeGoStore struct {
	mu    sync.RWMutex
	user  *service.User
	group *service.Group
	sub   *service.UserSubscription
	key   *service.APIKey
}

type e2eUserRepo struct {
	stubUserRepo
	store *e2eOpenCodeGoStore
}

func (r *e2eUserRepo) GetByID(_ context.Context, id int64) (*service.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.user == nil || r.store.user.ID != id {
		return nil, service.ErrUserNotFound
	}
	cp := *r.store.user
	return &cp, nil
}

func (r *e2eUserRepo) DeductBalance(_ context.Context, id int64, amount float64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.user == nil || r.store.user.ID != id {
		return service.ErrUserNotFound
	}
	r.store.user.Balance -= amount
	return nil
}

type e2eGroupRepo struct {
	stubGroupRepo
	store *e2eOpenCodeGoStore
}

func (r *e2eGroupRepo) GetByID(_ context.Context, id int64) (*service.Group, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.group == nil || r.store.group.ID != id {
		return nil, service.ErrGroupNotFound
	}
	cp := *r.store.group
	return &cp, nil
}

type e2eAPIKeyRepo struct {
	*stubApiKeyRepo
	store         *e2eOpenCodeGoStore
	staleBalance  *float64 // simulates stale APIKeyAuthSnapshot balance if set
}

func (r *e2eAPIKeyRepo) GetByKey(_ context.Context, key string) (*service.APIKey, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.key == nil || r.store.key.Key != key {
		return nil, service.ErrAPIKeyNotFound
	}
	k := *r.store.key
	u := *r.store.user
	if r.staleBalance != nil {
		u.Balance = *r.staleBalance
	}
	g := *r.store.group
	k.User = &u
	k.Group = &g
	return &k, nil
}

func (r *e2eAPIKeyRepo) GetByKeyForAuth(ctx context.Context, key string) (*service.APIKey, error) {
	return r.GetByKey(ctx, key)
}

func (r *e2eAPIKeyRepo) UpdateLastUsed(_ context.Context, _ int64, _ time.Time) error {
	return nil
}

type e2eSubRepo struct {
	stubUserSubscriptionRepo
	store *e2eOpenCodeGoStore
}

var _ service.UserSubscriptionRollingWindowRepository = (*e2eSubRepo)(nil)

func (r *e2eSubRepo) snapshotLocked() *service.UserSubscription {
	if r.store.sub == nil {
		return nil
	}
	cp := *r.store.sub
	if r.store.sub.WindowStart != nil {
		t := *r.store.sub.WindowStart
		cp.WindowStart = &t
	}
	if r.store.sub.DailyWindowStart != nil {
		t := *r.store.sub.DailyWindowStart
		cp.DailyWindowStart = &t
	}
	if r.store.sub.WeeklyWindowStart != nil {
		t := *r.store.sub.WeeklyWindowStart
		cp.WeeklyWindowStart = &t
	}
	if r.store.sub.MonthlyWindowStart != nil {
		t := *r.store.sub.MonthlyWindowStart
		cp.MonthlyWindowStart = &t
	}
	if r.store.group != nil {
		g := *r.store.group
		cp.Group = &g
	}
	if r.store.user != nil {
		u := *r.store.user
		cp.User = &u
	}
	return &cp
}

func (r *e2eSubRepo) GetByID(_ context.Context, id int64) (*service.UserSubscription, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return nil, service.ErrSubscriptionNotFound
	}
	return r.snapshotLocked(), nil
}

func (r *e2eSubRepo) GetActiveByUserIDAndGroupID(_ context.Context, userID, groupID int64) (*service.UserSubscription, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.sub == nil || r.store.sub.UserID != userID || r.store.sub.GroupID != groupID {
		return nil, service.ErrSubscriptionNotFound
	}
	return r.snapshotLocked(), nil
}

func (r *e2eSubRepo) ListByUserID(_ context.Context, userID int64) ([]service.UserSubscription, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	if r.store.sub == nil || r.store.sub.UserID != userID {
		return nil, nil
	}
	return []service.UserSubscription{*r.snapshotLocked()}, nil
}

func (r *e2eSubRepo) ListActiveByUserID(ctx context.Context, userID int64) ([]service.UserSubscription, error) {
	return r.ListByUserID(ctx, userID)
}

func (r *e2eSubRepo) ActivateWindows(_ context.Context, id int64, dailyStart, periodicStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	if r.store.sub.DailyWindowStart == nil {
		d := dailyStart
		r.store.sub.DailyWindowStart = &d
	}
	if r.store.sub.WeeklyWindowStart == nil {
		p := periodicStart
		r.store.sub.WeeklyWindowStart = &p
	}
	if r.store.sub.MonthlyWindowStart == nil {
		p := periodicStart
		r.store.sub.MonthlyWindowStart = &p
	}
	return nil
}

func (r *e2eSubRepo) ActivateRollingWindow(_ context.Context, id int64, windowStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	if r.store.sub.WindowStart == nil {
		w := windowStart
		r.store.sub.WindowStart = &w
		r.store.sub.WindowUsageUSD = 0
	}
	return nil
}

func (r *e2eSubRepo) ResetRollingWindowUsage(_ context.Context, id int64, expectedWindowStart *time.Time, newWindowStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	if expectedWindowStart == nil || (r.store.sub.WindowStart != nil && r.store.sub.WindowStart.Equal(*expectedWindowStart)) {
		w := newWindowStart
		r.store.sub.WindowStart = &w
		r.store.sub.WindowUsageUSD = 0
	}
	return nil
}

func (r *e2eSubRepo) ResetDailyUsage(_ context.Context, id int64, _ *time.Time, newWindowStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	d := newWindowStart
	r.store.sub.DailyWindowStart = &d
	r.store.sub.DailyUsageUSD = 0
	return nil
}

func (r *e2eSubRepo) ResetWeeklyUsage(_ context.Context, id int64, _ *time.Time, newWindowStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	w := newWindowStart
	r.store.sub.WeeklyWindowStart = &w
	r.store.sub.WeeklyUsageUSD = 0
	return nil
}

func (r *e2eSubRepo) ResetMonthlyUsage(_ context.Context, id int64, _ *time.Time, newWindowStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	m := newWindowStart
	r.store.sub.MonthlyWindowStart = &m
	r.store.sub.MonthlyUsageUSD = 0
	return nil
}

func (r *e2eSubRepo) ResetUsageWindows(ctx context.Context, id int64, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	return r.ResetUsageWindowsWithRolling(ctx, id, false, resetDaily, resetWeekly, resetMonthly, dailyStart, periodicStart)
}

func (r *e2eSubRepo) ResetUsageWindowsWithRolling(_ context.Context, id int64, resetWindow, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	if resetWindow {
		w := periodicStart
		r.store.sub.WindowStart = &w
		r.store.sub.WindowUsageUSD = 0
	}
	if resetDaily {
		d := dailyStart
		r.store.sub.DailyWindowStart = &d
		r.store.sub.DailyUsageUSD = 0
	}
	if resetWeekly {
		w := periodicStart
		r.store.sub.WeeklyWindowStart = &w
		r.store.sub.WeeklyUsageUSD = 0
	}
	if resetMonthly {
		m := periodicStart
		r.store.sub.MonthlyWindowStart = &m
		r.store.sub.MonthlyUsageUSD = 0
	}
	return nil
}

func (r *e2eSubRepo) UpdateOverflowToBalance(_ context.Context, id int64, enabled bool) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	r.store.sub.OverflowToBalance = enabled
	return nil
}

func (r *e2eSubRepo) IncrementUsage(_ context.Context, id int64, costUSD float64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if r.store.sub == nil || r.store.sub.ID != id {
		return service.ErrSubscriptionNotFound
	}
	r.store.sub.WindowUsageUSD += costUSD
	r.store.sub.DailyUsageUSD += costUSD
	r.store.sub.WeeklyUsageUSD += costUSD
	r.store.sub.MonthlyUsageUSD += costUSD
	return nil
}

func TestOpenCodeGoSubscriptionFullLifecycleSimulation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	now := time.Now().UTC().Truncate(time.Second)
	windowLimit := 12.0
	weeklyLimit := 30.0
	monthlyLimit := 60.0
	groupID := int64(42)

	store := &e2eOpenCodeGoStore{
		user: &service.User{
			ID:          77,
			Email:       "coder@openmo.dev",
			Role:        service.RoleUser,
			Status:      service.StatusActive,
			Balance:     50.0,
			Concurrency: 10,
		},
		group: &service.Group{
			ID:                   groupID,
			Name:                 "OpenCode Go",
			Platform:             service.PlatformComposite,
			RateMultiplier:       1.0,
			Status:               service.StatusActive,
			Hydrated:             true,
			SubscriptionType:     service.SubscriptionTypeSubscription,
			WindowHours:          5,
			WindowLimitUSD:       &windowLimit,
			WeeklyLimitUSD:       &weeklyLimit,
			MonthlyLimitUSD:      &monthlyLimit,
			AllowBalanceOverflow: true,
		},
		sub: &service.UserSubscription{
			ID:                501,
			UserID:            77,
			GroupID:           groupID,
			StartsAt:          now.Add(-1 * time.Hour),
			ExpiresAt:         now.Add(29 * 24 * time.Hour),
			Status:            service.SubscriptionStatusActive,
			OverflowToBalance: true,
			UpdatedAt:         now,
		},
		key: &service.APIKey{
			ID:      101,
			UserID:  77,
			GroupID: &groupID,
			Key:     "sk-opencode-go-live-sim",
			Status:  service.StatusActive,
		},
	}

	cfg := &config.Config{
		RunMode: config.RunModeStandard,
		SubscriptionCache: config.SubscriptionCacheConfig{
			L1Size:        1024,
			L1TTLSeconds:  30, // Real Ristretto L1 cache enabled!
			JitterPercent: 0,
		},
	}

	userRepo := &e2eUserRepo{store: store}
	groupRepo := &e2eGroupRepo{store: store}
	subRepo := &e2eSubRepo{store: store}
	apiKeyRepo := &e2eAPIKeyRepo{stubApiKeyRepo: newStubApiKeyRepo(now), store: store}

	billingCache := repository.NewBillingCache(rdb)
	billingCacheSvc := service.NewBillingCacheService(billingCache, userRepo, subRepo, nil, nil, nil, cfg, nil)
	t.Cleanup(billingCacheSvc.Stop)

	subSvc := service.NewSubscriptionService(groupRepo, subRepo, billingCacheSvc, nil, cfg)
	t.Cleanup(subSvc.Stop)

	apiKeySvc := service.NewAPIKeyService(apiKeyRepo, userRepo, groupRepo, subRepo, nil, nil, cfg)
	userSubHandler := handler.NewSubscriptionHandler(subSvc)
	adminSubHandler := adminhandler.NewSubscriptionHandler(subSvc)

	// Simulated gateway route handler: mirrors real GatewayHandler + OpenAI/Gemini billing flow.
	makeGatewayHandler := func(cost float64, platform string) gin.HandlerFunc {
		return func(c *gin.Context) {
			apiKey, ok := middleware.GetAPIKeyFromContext(c)
			require.True(t, ok)
			sub, _ := middleware.GetSubscriptionFromContext(c)

			if err := billingCacheSvc.CheckBillingEligibility(c.Request.Context(), apiKey.User, apiKey, apiKey.Group, sub, platform); err != nil {
				c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
				return
			}

			isSubBill := sub != nil && apiKey.Group != nil && apiKey.Group.IsSubscriptionType()
			if isSubBill {
				require.NoError(t, subRepo.IncrementUsage(c.Request.Context(), sub.ID, cost))
				// Synchronously update Redis via real Lua script (matching post-billing worker;
				// notably does NOT clear subCacheL1, exercising real stale-L1 production behavior!).
				require.NoError(t, billingCacheSvc.UpdateSubscriptionUsage(c.Request.Context(), apiKey.User.ID, apiKey.Group.ID, cost))
				c.JSON(http.StatusOK, gin.H{"billing_mode": "subscription", "cost": cost})
				return
			}

			require.NoError(t, userRepo.DeductBalance(c.Request.Context(), apiKey.User.ID, cost))
			require.NoError(t, billingCacheSvc.DeductBalanceCache(c.Request.Context(), apiKey.User.ID, cost))
			c.JSON(http.StatusOK, gin.H{"billing_mode": "balance", "cost": cost})
		}
	}

	router := gin.New()
	authStd := gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(apiKeySvc, subSvc, cfg))
	authGoogle := middleware.APIKeyAuthWithSubscriptionGoogle(apiKeySvc, subSvc, cfg)

	router.POST("/v1/messages/cost5", authStd, makeGatewayHandler(5.0, "anthropic"))
	router.POST("/v1/messages/cost7_5", authStd, makeGatewayHandler(7.5, "openai"))
	router.POST("/v1/messages/cost2", authStd, makeGatewayHandler(2.0, "anthropic"))
	router.POST("/v1beta/models/gemini-2.5-pro:generateContent", authGoogle, makeGatewayHandler(1.5, "gemini"))

	// Authenticated user JWT routes
	userGroup := router.Group("/api/v1/subscriptions", func(c *gin.Context) {
		uid := int64(77)
		if c.GetHeader("X-Test-User") == "other" {
			uid = 999
		}
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: uid, Concurrency: 10})
		c.Next()
	})
	userGroup.GET("/progress", userSubHandler.GetProgress)
	userGroup.GET("/summary", userSubHandler.GetSummary)
	userGroup.PUT("/:id/overflow", userSubHandler.SetOverflow)

	// Admin routes
	router.POST("/api/v1/admin/subscriptions/:id/reset-quota", adminSubHandler.ResetQuota)

	doGateway := func(method, path, headerName string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set(headerName, store.key.Key)
		router.ServeHTTP(w, req)
		return w
	}

	// ── Step 1: First request auto-activates rolling 5h window and bills to subscription ──
	w := doGateway(http.MethodPost, "/v1/messages/cost5", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.Contains(t, w.Body.String(), `"billing_mode":"subscription"`)
	require.NotNil(t, store.sub.WindowStart, "rolling 5h window must auto-activate on first request")
	require.InDelta(t, 5.0, store.sub.WindowUsageUSD, 1e-6)
	require.InDelta(t, 50.0, store.user.Balance, 1e-6, "wallet must not be charged during subscription billing")

	// Wait briefly for async cache-set from CheckBillingEligibility to settle in miniredis,
	// then ensure Redis reflects the $5.00 subscription usage cleanly.
	require.Eventually(t, func() bool {
		_, err := billingCache.GetSubscriptionCache(context.Background(), 77, groupID)
		return err == nil
	}, 2*time.Second, 10*time.Millisecond)
	require.NoError(t, billingCache.SetSubscriptionCache(context.Background(), 77, groupID, &service.SubscriptionCacheData{
		Status:            service.SubscriptionStatusActive,
		ExpiresAt:         store.sub.ExpiresAt,
		WindowStart:       store.sub.WindowStart,
		WindowUsage:       store.sub.WindowUsageUSD,
		DailyUsage:        store.sub.DailyUsageUSD,
		WeeklyUsage:       store.sub.WeeklyUsageUSD,
		MonthlyUsage:      store.sub.MonthlyUsageUSD,
		OverflowToBalance: store.sub.OverflowToBalance,
	}))

	// Progress endpoint reports 5h rolling window progress + overflow flags
	progW := httptest.NewRecorder()
	router.ServeHTTP(progW, httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/progress", nil))
	require.Equal(t, http.StatusOK, progW.Code, progW.Body.String())
	require.Contains(t, progW.Body.String(), `"window_hours":5`)
	require.Contains(t, progW.Body.String(), `"allow_balance_overflow":true`)
	require.Contains(t, progW.Body.String(), `"overflow_to_balance":true`)
	require.Contains(t, progW.Body.String(), `"used_usd":5`)
	require.Contains(t, progW.Body.String(), `"limit_usd":12`)

	// ── Step 2: Request #2 populates L1 cache ($5.00) and pushes DB & Redis to $12.50 (>= $12 cap) ──
	w = doGateway(http.MethodPost, "/v1/messages/cost7_5", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.Contains(t, w.Body.String(), `"billing_mode":"subscription"`)
	require.InDelta(t, 12.5, store.sub.WindowUsageUSD, 1e-6)
	require.InDelta(t, 50.0, store.user.Balance, 1e-6)

	// Confirm Redis cache has $12.50 while L1 cache STILL holds stale $5.00!
	cachedSub, err := billingCache.GetSubscriptionCache(context.Background(), 77, groupID)
	require.NoError(t, err)
	require.InDelta(t, 12.5, cachedSub.WindowUsage, 1e-6)

	// ── Step 3 (CRITICAL BUG #1 PROOF): Request #3 arrives IMMEDIATELY while subCacheL1 is still stale ($5.00) ──
	// Middleware must overlay live Redis usage ($12.50 >= $12), overflow to wallet balance,
	// set X-Subscription-Overflow: balance, and bill wallet ($50 -> $48) without touching subscription usage!
	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, "must seamlessly overflow instead of returning 429 during L1 TTL: %s", w.Body.String())
	require.Equal(t, "balance", w.Header().Get("X-Subscription-Overflow"))
	require.Contains(t, w.Body.String(), `"billing_mode":"balance"`)
	require.InDelta(t, 48.0, store.user.Balance, 1e-6)
	require.InDelta(t, 12.5, store.sub.WindowUsageUSD, 1e-6, "overflow request must never increment subscription usage")

	// Also verify Google/Gemini route overflows seamlessly with the same live cache!
	w = doGateway(http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent", "x-goog-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "balance", w.Header().Get("X-Subscription-Overflow"))
	require.Contains(t, w.Body.String(), `"billing_mode":"balance"`)
	require.InDelta(t, 46.5, store.user.Balance, 1e-6)
	require.InDelta(t, 12.5, store.sub.WindowUsageUSD, 1e-6)

	// ── Step 4: Ownership check & user toggling Extra Usage OFF -> immediate HTTP 429 ──
	otherReq := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/501/overflow", bytes.NewBufferString(`{"overflow_to_balance":false}`))
	otherReq.Header.Set("Content-Type", "application/json")
	otherReq.Header.Set("X-Test-User", "other")
	otherW := httptest.NewRecorder()
	router.ServeHTTP(otherW, otherReq)
	require.Equal(t, http.StatusNotFound, otherW.Code, "other user must not toggle someone else's subscription")

	toggleOffReq := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/501/overflow", bytes.NewBufferString(`{"overflow_to_balance":false}`))
	toggleOffReq.Header.Set("Content-Type", "application/json")
	toggleOffW := httptest.NewRecorder()
	router.ServeHTTP(toggleOffW, toggleOffReq)
	require.Equal(t, http.StatusOK, toggleOffW.Code, toggleOffW.Body.String())
	require.Contains(t, toggleOffW.Body.String(), `"overflow_to_balance":false`)

	// Next standard & Google requests must return 429 even though wallet has $46.50
	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusTooManyRequests, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 46.5, store.user.Balance, 1e-6)

	w = doGateway(http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent", "x-goog-api-key")
	require.Equal(t, http.StatusTooManyRequests, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))

	// Re-enable Extra Usage -> immediately overflows again
	toggleOnReq := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/501/overflow", bytes.NewBufferString(`{"overflow_to_balance":true}`))
	toggleOnReq.Header.Set("Content-Type", "application/json")
	toggleOnW := httptest.NewRecorder()
	router.ServeHTTP(toggleOnW, toggleOnReq)
	require.Equal(t, http.StatusOK, toggleOnW.Code)

	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Equal(t, "balance", w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 44.5, store.user.Balance, 1e-6)

	// ── Step 5: Stale APIKeyAuth $0 balance vs live top-up balance ──
	zero := 0.0
	apiKeyRepo.staleBalance = &zero
	require.NoError(t, billingCache.SetUserBalance(context.Background(), 77, 44.5))
	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, "live balance in Redis must allow immediate overflow even when auth snapshot still shows $0")
	require.Equal(t, "balance", w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 42.5, store.user.Balance, 1e-6)

	// When actual wallet balance is $0 -> cannot overflow -> HTTP 429
	store.mu.Lock()
	store.user.Balance = 0
	store.mu.Unlock()
	require.NoError(t, billingCache.SetUserBalance(context.Background(), 77, 0))
	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusTooManyRequests, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))

	// Restore wallet balance to $42.50 for remaining checks
	apiKeyRepo.staleBalance = nil
	store.mu.Lock()
	store.user.Balance = 42.5
	store.mu.Unlock()
	require.NoError(t, billingCache.SetUserBalance(context.Background(), 77, 42.5))

	// ── Step 6 (BUG #2 PROOF): Exact boundary daily_usage == daily_limit ($10 == $10) overflows cleanly ──
	dailyLimit10 := 10.0
	store.mu.Lock()
	store.group.WindowHours = 0
	store.group.WindowLimitUSD = nil
	store.group.DailyLimitUSD = &dailyLimit10
	store.sub.DailyUsageUSD = 10.0 // Exact equality!
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)
	require.NoError(t, billingCacheSvc.InvalidateSubscription(context.Background(), 77, groupID))

	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, "exact daily_usage == daily_limit must overflow instead of passing middleware and failing 429: %s", w.Body.String())
	require.Equal(t, "balance", w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 40.5, store.user.Balance, 1e-6)

	// Restore 5h rolling window config
	store.mu.Lock()
	store.group.WindowHours = 5
	store.group.WindowLimitUSD = &windowLimit
	store.group.DailyLimitUSD = nil
	store.sub.WindowUsageUSD = 12.5
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)
	require.NoError(t, billingCacheSvc.InvalidateSubscription(context.Background(), 77, groupID))

	// ── Step 7: Expired and suspended subscriptions MUST NEVER overflow (always 403) ──
	origExpires := store.sub.ExpiresAt
	store.mu.Lock()
	store.sub.ExpiresAt = now.Add(-1 * time.Minute)
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)

	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusForbidden, w.Code, "expired subscription must never overflow")
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 40.5, store.user.Balance, 1e-6)

	store.mu.Lock()
	store.sub.ExpiresAt = origExpires
	store.sub.Status = service.SubscriptionStatusSuspended
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)

	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusForbidden, w.Code, "suspended subscription must never overflow")
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.InDelta(t, 40.5, store.user.Balance, 1e-6)

	// Restore active status
	store.mu.Lock()
	store.sub.Status = service.SubscriptionStatusActive
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)

	// ── Step 8: 5 hours later -> rolling window auto-resets and returns to subscription billing ──
	oldWindowStart := now.Add(-5*time.Hour - 2*time.Minute)
	store.mu.Lock()
	store.sub.WindowStart = &oldWindowStart
	store.sub.WindowUsageUSD = 12.5
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)
	require.NoError(t, billingCache.SetSubscriptionCache(context.Background(), 77, groupID, &service.SubscriptionCacheData{
		Status:            service.SubscriptionStatusActive,
		ExpiresAt:         store.sub.ExpiresAt,
		WindowStart:       &oldWindowStart,
		WindowUsage:       12.5,
		WeeklyUsage:       store.sub.WeeklyUsageUSD,
		MonthlyUsage:      store.sub.MonthlyUsageUSD,
		OverflowToBalance: true,
	}))

	w = doGateway(http.MethodPost, "/v1/messages/cost5", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"), "expired 5h window must auto-reset back to subscription mode")
	require.Contains(t, w.Body.String(), `"billing_mode":"subscription"`)
	require.InDelta(t, 5.0, store.sub.WindowUsageUSD, 1e-6, "fresh rolling window usage should be $5.00")
	require.True(t, store.sub.WindowStart.Equal(oldWindowStart.Add(5*time.Hour)), "window_start should advance by integer 5h step")
	require.InDelta(t, 40.5, store.user.Balance, 1e-6, "wallet must not be charged after window auto-reset")

	// ── Step 9: Admin resets ONLY rolling window -> immediate subscription recovery while preserving weekly/monthly ──
	store.mu.Lock()
	store.sub.WindowUsageUSD = 12.5
	weeklyBefore := store.sub.WeeklyUsageUSD
	store.mu.Unlock()
	subSvc.InvalidateSubCacheSync(77, groupID)
	require.NoError(t, billingCache.SetSubscriptionCache(context.Background(), 77, groupID, &service.SubscriptionCacheData{
		Status:            service.SubscriptionStatusActive,
		ExpiresAt:         store.sub.ExpiresAt,
		WindowStart:       store.sub.WindowStart,
		WindowUsage:       12.5,
		WeeklyUsage:       weeklyBefore,
		MonthlyUsage:      store.sub.MonthlyUsageUSD,
		OverflowToBalance: true,
	}))

	resetReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions/501/reset-quota", bytes.NewBufferString(`{"window":true}`))
	resetReq.Header.Set("Content-Type", "application/json")
	resetW := httptest.NewRecorder()
	router.ServeHTTP(resetW, resetReq)
	require.Equal(t, http.StatusOK, resetW.Code, resetW.Body.String())
	require.Zero(t, store.sub.WindowUsageUSD)
	require.InDelta(t, weeklyBefore, store.sub.WeeklyUsageUSD, 1e-6, "resetting only window must preserve weekly usage")

	// Very next request bills to subscription again (no overflow)
	w = doGateway(http.MethodPost, "/v1/messages/cost2", "x-api-key")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Empty(t, w.Header().Get("X-Subscription-Overflow"))
	require.Contains(t, w.Body.String(), `"billing_mode":"subscription"`)
	require.InDelta(t, 2.0, store.sub.WindowUsageUSD, 1e-6)
	require.InDelta(t, 40.5, store.user.Balance, 1e-6)
}
