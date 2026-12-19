//go:build unit

package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type resetQuotaTestRepo struct {
	service.UserSubscriptionRepository
	sub        *service.UserSubscription
	lastReset  [4]bool // window, daily, weekly, monthly
	resetCalls int
}

func (r *resetQuotaTestRepo) GetByID(_ context.Context, id int64) (*service.UserSubscription, error) {
	if r.sub == nil || r.sub.ID != id {
		return nil, service.ErrSubscriptionNotFound
	}
	clone := *r.sub
	if r.sub.Group != nil {
		g := *r.sub.Group
		clone.Group = &g
	}
	return &clone, nil
}

func (r *resetQuotaTestRepo) ActivateRollingWindow(context.Context, int64, time.Time) error {
	return nil
}

func (r *resetQuotaTestRepo) ResetRollingWindowUsage(context.Context, int64, *time.Time, time.Time) error {
	return nil
}

func (r *resetQuotaTestRepo) ResetUsageWindowsWithRolling(_ context.Context, _ int64, resetWindow, resetDaily, resetWeekly, resetMonthly bool, dailyStart, periodicStart time.Time) error {
	r.resetCalls++
	r.lastReset = [4]bool{resetWindow, resetDaily, resetWeekly, resetMonthly}
	if resetWindow {
		r.sub.WindowUsageUSD = 0
		r.sub.WindowStart = &periodicStart
	}
	if resetDaily {
		r.sub.DailyUsageUSD = 0
		r.sub.DailyWindowStart = &dailyStart
	}
	if resetWeekly {
		r.sub.WeeklyUsageUSD = 0
		r.sub.WeeklyWindowStart = &periodicStart
	}
	if resetMonthly {
		r.sub.MonthlyUsageUSD = 0
		r.sub.MonthlyWindowStart = &periodicStart
	}
	return nil
}

func (r *resetQuotaTestRepo) UpdateOverflowToBalance(context.Context, int64, bool) error {
	return nil
}

func TestAdminSubscriptionHandler_ResetQuotaSupportsRollingWindowAndAliases(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Now().UTC().Truncate(time.Second)
	windowLimit := 2.0
	makeHandler := func() (*SubscriptionHandler, *resetQuotaTestRepo, *gin.Engine) {
		repo := &resetQuotaTestRepo{
			sub: &service.UserSubscription{
				ID:                42,
				UserID:            7,
				GroupID:           9,
				Status:            service.SubscriptionStatusActive,
				StartsAt:          now.Add(-24 * time.Hour),
				ExpiresAt:         now.Add(29 * 24 * time.Hour),
				WindowStart:       &now,
				WindowUsageUSD:    1.8,
				DailyUsageUSD:     5.0,
				WeeklyUsageUSD:    12.0,
				MonthlyUsageUSD:   30.0,
				OverflowToBalance: true,
				Group: &service.Group{
					ID:                   9,
					Name:                 "Go Plan",
					SubscriptionType:     service.SubscriptionTypeSubscription,
					WindowHours:          5,
					WindowLimitUSD:       &windowLimit,
					AllowBalanceOverflow: true,
				},
			},
		}
		svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
		t.Cleanup(svc.Stop)
		h := NewSubscriptionHandler(svc)
		r := gin.New()
		r.POST("/api/v1/admin/subscriptions/:id/reset-quota", h.ResetQuota)
		r.GET("/api/v1/admin/subscriptions/:id/progress", h.GetProgress)
		return h, repo, r
	}

	tests := []struct {
		name      string
		body      string
		wantCode  int
		wantFlags [4]bool
	}{
		{
			name:      "canonical window only",
			body:      `{"window":true}`,
			wantCode:  http.StatusOK,
			wantFlags: [4]bool{true, false, false, false},
		},
		{
			name:      "reset_window alias only",
			body:      `{"reset_window":true}`,
			wantCode:  http.StatusOK,
			wantFlags: [4]bool{true, false, false, false},
		},
		{
			name:      "reset_* aliases mixed",
			body:      `{"reset_window":true,"reset_daily":true,"reset_monthly":true}`,
			wantCode:  http.StatusOK,
			wantFlags: [4]bool{true, true, false, true},
		},
		{
			name:      "canonical daily weekly monthly",
			body:      `{"daily":true,"weekly":true,"monthly":true}`,
			wantCode:  http.StatusOK,
			wantFlags: [4]bool{false, true, true, true},
		},
		{
			name:     "all false rejected with 400",
			body:     `{}`,
			wantCode: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, repo, r := makeHandler()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions/42/reset-quota", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tc.wantCode, w.Code, w.Body.String())
			if tc.wantCode == http.StatusOK {
				require.Equal(t, 1, repo.resetCalls)
				require.Equal(t, tc.wantFlags, repo.lastReset)
				if tc.wantFlags[0] {
					require.Contains(t, w.Body.String(), `"window_usage_usd":0`)
				} else {
					require.Contains(t, w.Body.String(), `"window_usage_usd":1.8`)
				}
				require.Contains(t, w.Body.String(), `"overflow_to_balance":true`)
			} else {
				require.Zero(t, repo.resetCalls)
			}
		})
	}

	t.Run("admin get progress includes rolling window and overflow flags", func(t *testing.T) {
		_, _, r := makeHandler()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/subscriptions/42/progress", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var resp struct {
			Data service.SubscriptionProgress `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, 5, resp.Data.WindowHours)
		require.True(t, resp.Data.AllowBalanceOverflow)
		require.True(t, resp.Data.OverflowToBalance)
		require.NotNil(t, resp.Data.Window)
		require.Equal(t, 5, resp.Data.Window.Hours)
		require.Equal(t, 2.0, resp.Data.Window.LimitUSD)
		require.Equal(t, 1.8, resp.Data.Window.UsedUSD)
	})

	t.Run("scoped admin projection includes rolling window fields only with subscriptions.read", func(t *testing.T) {
		h, _, _ := makeHandler()
		for _, readable := range []bool{false, true} {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/subscriptions/42", nil)
			c.Params = gin.Params{{Key: "id", Value: "42"}}
			perms := []string{}
			if readable {
				perms = append(perms, "subscriptions.read")
			}
			c.Request = c.Request.WithContext(adminaccess.WithPrincipal(c.Request.Context(), &adminaccess.Principal{Policy: adminaccess.Policy{GlobalPermissions: perms}}))
			h.GetByID(c)
			require.Equal(t, http.StatusOK, w.Code)
			if readable {
				require.Contains(t, w.Body.String(), `"window_usage_usd":1.8`)
				require.Contains(t, w.Body.String(), `"overflow_to_balance":true`)
				require.Contains(t, w.Body.String(), `"window_start"`)
			} else {
				require.NotContains(t, w.Body.String(), `"window_usage_usd"`)
				require.NotContains(t, w.Body.String(), `"overflow_to_balance"`)
			}
		}
	})
}
