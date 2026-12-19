//go:build unit

package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type overflowTestCase struct {
	name                 string
	group                *service.Group
	sub                  *service.UserSubscription
	balance              float64
	wantStatus           int
	wantCode             string // standard middleware error code (empty when 200)
	wantGoogleStatus     string // google middleware status (empty when 200)
	wantOverflowHeader   string
	wantSubscriptionInCx bool
}

func runAPIKeyAuthOverflowScenario(t *testing.T, tc overflowTestCase) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{RunMode: config.RunModeStandard}
	user := &service.User{
		ID:          77,
		Role:        service.RoleUser,
		Status:      service.StatusActive,
		Balance:     tc.balance,
		Concurrency: 3,
	}
	group := *tc.group
	group.ID = 42
	group.Name = "opencode-go"
	group.Status = service.StatusActive
	group.Hydrated = true
	group.SubscriptionType = service.SubscriptionTypeSubscription

	apiKey := &service.APIKey{
		ID:      101,
		UserID:  user.ID,
		Key:     "sk-overflow-test",
		Status:  service.StatusActive,
		User:    user,
		Group:   &group,
		GroupID: &group.ID,
	}

	sub := *tc.sub
	sub.ID = 501
	sub.UserID = user.ID
	sub.GroupID = group.ID

	apiKeyRepo := &stubApiKeyRepo{
		getByKey: func(ctx context.Context, key string) (*service.APIKey, error) {
			if key != apiKey.Key {
				return nil, service.ErrAPIKeyNotFound
			}
			clone := *apiKey
			userClone := *user
			groupClone := group
			clone.User = &userClone
			clone.Group = &groupClone
			return &clone, nil
		},
	}
	subRepo := &stubUserSubscriptionRepo{
		getByID: func(ctx context.Context, id int64) (*service.UserSubscription, error) {
			clone := sub
			return &clone, nil
		},
		getActive: func(ctx context.Context, userID, groupID int64) (*service.UserSubscription, error) {
			if userID != user.ID || groupID != group.ID {
				return nil, service.ErrSubscriptionNotFound
			}
			clone := sub
			return &clone, nil
		},
		updateStatus:   func(context.Context, int64, string) error { return nil },
		activateWindow: func(context.Context, int64, time.Time, time.Time) error { return nil },
		resetDaily:     func(context.Context, int64, time.Time) error { return nil },
		resetWeekly:    func(context.Context, int64, time.Time) error { return nil },
		resetMonthly:   func(context.Context, int64, time.Time) error { return nil },
	}

	apiKeyService := service.NewAPIKeyService(apiKeyRepo, nil, nil, nil, nil, nil, cfg)
	subscriptionService := service.NewSubscriptionService(nil, subRepo, nil, nil, cfg)
	t.Cleanup(subscriptionService.Stop)

	t.Run("standard", func(t *testing.T) {
		var sawSub bool
		var gotSub *service.UserSubscription
		r := gin.New()
		r.Use(gin.HandlerFunc(NewAPIKeyAuthMiddleware(apiKeyService, subscriptionService, cfg)))
		r.POST("/v1/messages", func(c *gin.Context) {
			gotSub, sawSub = GetSubscriptionFromContext(c)
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
		req.Header.Set("x-api-key", apiKey.Key)
		r.ServeHTTP(w, req)

		require.Equal(t, tc.wantStatus, w.Code, w.Body.String())
		require.Equal(t, tc.wantOverflowHeader, w.Header().Get(headerSubscriptionOverflow))
		if tc.wantStatus == http.StatusOK {
			require.Equal(t, tc.wantSubscriptionInCx, sawSub)
			if tc.wantSubscriptionInCx {
				require.NotNil(t, gotSub)
			} else {
				require.Nil(t, gotSub)
			}
		} else if tc.wantCode != "" {
			var resp ErrorResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			require.Equal(t, tc.wantCode, resp.Code)
		}
	})

	t.Run("google", func(t *testing.T) {
		var sawSub bool
		var gotSub *service.UserSubscription
		r := gin.New()
		r.Use(APIKeyAuthWithSubscriptionGoogle(apiKeyService, subscriptionService, cfg))
		r.POST("/v1beta/models/gemini-2.5-pro:generateContent", func(c *gin.Context) {
			gotSub, sawSub = GetSubscriptionFromContext(c)
			c.JSON(http.StatusOK, gin.H{"ok": true})
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent", nil)
		req.Header.Set("x-goog-api-key", apiKey.Key)
		r.ServeHTTP(w, req)

		require.Equal(t, tc.wantStatus, w.Code, w.Body.String())
		require.Equal(t, tc.wantOverflowHeader, w.Header().Get(headerSubscriptionOverflow))
		if tc.wantStatus == http.StatusOK {
			require.Equal(t, tc.wantSubscriptionInCx, sawSub)
			if tc.wantSubscriptionInCx {
				require.NotNil(t, gotSub)
			} else {
				require.Nil(t, gotSub)
			}
		} else if tc.wantGoogleStatus != "" {
			var resp googleErrorResponse
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			require.Equal(t, tc.wantStatus, resp.Error.Code)
			require.Equal(t, tc.wantGoogleStatus, resp.Error.Status)
		}
	})
}

func TestAPIKeyAuth_RollingWindowAndExtraUsageOverflow(t *testing.T) {
	now := time.Now()
	future := now.Add(24 * time.Hour)
	past := now.Add(-1 * time.Hour)
	limit2 := 2.0
	limit10 := 10.0

	cases := []overflowTestCase{
		{
			name: "5h_window_under_limit_attaches_subscription_without_overflow_header",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     1.0,
				OverflowToBalance:  true,
			},
			balance:              25.0,
			wantStatus:           http.StatusOK,
			wantOverflowHeader:   "",
			wantSubscriptionInCx: true,
		},
		{
			name: "5h_window_exceeded_returns_429_when_group_overflow_disabled",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: false,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     2.5,
				OverflowToBalance:  true,
			},
			balance:          25.0,
			wantStatus:       http.StatusTooManyRequests,
			wantCode:         "USAGE_LIMIT_EXCEEDED",
			wantGoogleStatus: "RESOURCE_EXHAUSTED",
		},
		{
			name: "5h_window_exceeded_returns_429_when_sub_overflow_disabled",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     2.5,
				OverflowToBalance:  false,
			},
			balance:          25.0,
			wantStatus:       http.StatusTooManyRequests,
			wantCode:         "USAGE_LIMIT_EXCEEDED",
			wantGoogleStatus: "RESOURCE_EXHAUSTED",
		},
		{
			name: "5h_window_exceeded_returns_429_when_balance_is_zero",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     2.5,
				OverflowToBalance:  true,
			},
			balance:          0,
			wantStatus:       http.StatusTooManyRequests,
			wantCode:         "USAGE_LIMIT_EXCEEDED",
			wantGoogleStatus: "RESOURCE_EXHAUSTED",
		},
		{
			name: "5h_window_exceeded_overflows_to_balance",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     2.5,
				OverflowToBalance:  true,
			},
			balance:              15.0,
			wantStatus:           http.StatusOK,
			wantOverflowHeader:   "balance",
			wantSubscriptionInCx: false,
		},
		{
			name: "daily_limit_exceeded_overflows_to_balance",
			group: &service.Group{
				DailyLimitUSD:        &limit10,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				DailyUsageUSD:      12.0,
				OverflowToBalance:  true,
			},
			balance:              15.0,
			wantStatus:           http.StatusOK,
			wantOverflowHeader:   "balance",
			wantSubscriptionInCx: false,
		},
		{
			name: "weekly_limit_exceeded_overflows_to_balance",
			group: &service.Group{
				WeeklyLimitUSD:       &limit10,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WeeklyUsageUSD:     12.0,
				OverflowToBalance:  true,
			},
			balance:              15.0,
			wantStatus:           http.StatusOK,
			wantOverflowHeader:   "balance",
			wantSubscriptionInCx: false,
		},
		{
			name: "monthly_limit_exceeded_overflows_to_balance",
			group: &service.Group{
				MonthlyLimitUSD:      &limit10,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          future,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				MonthlyUsageUSD:    12.0,
				OverflowToBalance:  true,
			},
			balance:              15.0,
			wantStatus:           http.StatusOK,
			wantOverflowHeader:   "balance",
			wantSubscriptionInCx: false,
		},
		{
			name: "expired_subscription_by_time_never_overflows_returns_403",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusActive,
				ExpiresAt:          past,
				WindowStart:        &past,
				DailyWindowStart:   &past,
				WeeklyWindowStart:  &past,
				MonthlyWindowStart: &past,
				WindowUsageUSD:     5.0,
				OverflowToBalance:  true,
			},
			balance:          100.0,
			wantStatus:       http.StatusForbidden,
			wantCode:         "SUBSCRIPTION_INVALID",
			wantGoogleStatus: "PERMISSION_DENIED",
		},
		{
			name: "expired_subscription_by_status_never_overflows_returns_403",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusExpired,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     5.0,
				OverflowToBalance:  true,
			},
			balance:          100.0,
			wantStatus:       http.StatusForbidden,
			wantCode:         "SUBSCRIPTION_INVALID",
			wantGoogleStatus: "PERMISSION_DENIED",
		},
		{
			name: "suspended_subscription_never_overflows_returns_403",
			group: &service.Group{
				WindowHours:          5,
				WindowLimitUSD:       &limit2,
				AllowBalanceOverflow: true,
			},
			sub: &service.UserSubscription{
				Status:             service.SubscriptionStatusSuspended,
				ExpiresAt:          future,
				WindowStart:        &now,
				DailyWindowStart:   &now,
				WeeklyWindowStart:  &now,
				MonthlyWindowStart: &now,
				WindowUsageUSD:     5.0,
				OverflowToBalance:  true,
			},
			balance:          100.0,
			wantStatus:       http.StatusForbidden,
			wantCode:         "SUBSCRIPTION_INVALID",
			wantGoogleStatus: "PERMISSION_DENIED",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAPIKeyAuthOverflowScenario(t, tc)
		})
	}
}

type rollingWindowMaintenanceStubRepo struct {
	*stubUserSubscriptionRepo
	resetRollingCalls int
}

func (r *rollingWindowMaintenanceStubRepo) ActivateRollingWindow(ctx context.Context, id int64, windowStart time.Time) error {
	return nil
}

func (r *rollingWindowMaintenanceStubRepo) ResetRollingWindowUsage(ctx context.Context, id int64, expectedWindowStart *time.Time, newWindowStart time.Time) error {
	r.resetRollingCalls++
	return nil
}

func (r *rollingWindowMaintenanceStubRepo) ResetUsageWindowsWithRolling(ctx context.Context, id int64, resetWindow, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	return nil
}

func (r *rollingWindowMaintenanceStubRepo) UpdateOverflowToBalance(ctx context.Context, id int64, enabled bool) error {
	return nil
}

func TestAPIKeyAuth_RollingWindowMaintenancePopulatesGroupAndRevalidates(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{RunMode: config.RunModeStandard}
	limit2 := 2.0
	now := time.Now()
	staleWindowStart := now.Add(-6 * time.Hour)
	group := &service.Group{
		ID:                   42,
		Name:                 "opencode-go",
		Status:               service.StatusActive,
		Hydrated:             true,
		SubscriptionType:     service.SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &limit2,
		AllowBalanceOverflow: true,
	}
	user := &service.User{
		ID:          77,
		Role:        service.RoleUser,
		Status:      service.StatusActive,
		Balance:     20.0,
		Concurrency: 3,
	}
	apiKey := &service.APIKey{
		ID:      101,
		UserID:  user.ID,
		Key:     "sk-maint-rolling",
		Status:  service.StatusActive,
		User:    user,
		Group:   group,
		GroupID: &group.ID,
	}
	// Note: Group is intentionally nil on the returned subscription to verify
	// middleware attaches apiKey.Group before EnsureWindowMaintenance.
	staleSub := &service.UserSubscription{
		ID:                 502,
		UserID:             user.ID,
		GroupID:            group.ID,
		Status:             service.SubscriptionStatusActive,
		ExpiresAt:          now.Add(24 * time.Hour),
		WindowStart:        &staleWindowStart,
		DailyWindowStart:   &now,
		WeeklyWindowStart:  &now,
		MonthlyWindowStart: &now,
		WindowUsageUSD:     2.5,
		OverflowToBalance:  true,
	}
	refreshedSub := *staleSub
	refreshedSub.WindowStart = &now
	refreshedSub.WindowUsageUSD = 0

	apiKeyRepo := &stubApiKeyRepo{
		getByKey: func(ctx context.Context, key string) (*service.APIKey, error) {
			clone := *apiKey
			return &clone, nil
		},
	}
	rwRepo := &rollingWindowMaintenanceStubRepo{
		stubUserSubscriptionRepo: &stubUserSubscriptionRepo{
			getActive: func(ctx context.Context, userID, groupID int64) (*service.UserSubscription, error) {
				clone := *staleSub
				return &clone, nil
			},
			getByID: func(ctx context.Context, id int64) (*service.UserSubscription, error) {
				clone := refreshedSub
				return &clone, nil
			},
		},
	}

	apiKeyService := service.NewAPIKeyService(apiKeyRepo, nil, nil, nil, nil, nil, cfg)
	subscriptionService := service.NewSubscriptionService(nil, rwRepo, nil, nil, cfg)
	t.Cleanup(subscriptionService.Stop)

	var gotSub *service.UserSubscription
	r := gin.New()
	r.Use(gin.HandlerFunc(NewAPIKeyAuthMiddleware(apiKeyService, subscriptionService, cfg)))
	r.POST("/v1/messages", func(c *gin.Context) {
		gotSub, _ = GetSubscriptionFromContext(c)
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/messages", nil)
	req.Header.Set("x-api-key", apiKey.Key)
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, 1, rwRepo.resetRollingCalls, "rolling window reset should have run even when sub.Group was nil")
	require.Empty(t, w.Header().Get(headerSubscriptionOverflow))
	require.NotNil(t, gotSub)
}
