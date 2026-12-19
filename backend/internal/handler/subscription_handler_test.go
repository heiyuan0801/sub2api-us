//go:build unit

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type userSubOverflowTestRepo struct {
	service.UserSubscriptionRepository
	subs map[int64]*service.UserSubscription
}

func (r *userSubOverflowTestRepo) GetByID(_ context.Context, id int64) (*service.UserSubscription, error) {
	sub, ok := r.subs[id]
	if !ok {
		return nil, service.ErrSubscriptionNotFound
	}
	clone := *sub
	if sub.Group != nil {
		g := *sub.Group
		clone.Group = &g
	}
	return &clone, nil
}

func (r *userSubOverflowTestRepo) ListActiveByUserID(_ context.Context, userID int64) ([]service.UserSubscription, error) {
	var out []service.UserSubscription
	for _, sub := range r.subs {
		if sub.UserID == userID && sub.Status == service.SubscriptionStatusActive {
			clone := *sub
			if sub.Group != nil {
				g := *sub.Group
				clone.Group = &g
			}
			out = append(out, clone)
		}
	}
	return out, nil
}

func (r *userSubOverflowTestRepo) ActivateRollingWindow(context.Context, int64, time.Time) error {
	return nil
}

func (r *userSubOverflowTestRepo) ResetRollingWindowUsage(context.Context, int64, *time.Time, time.Time) error {
	return nil
}

func (r *userSubOverflowTestRepo) ResetUsageWindowsWithRolling(context.Context, int64, bool, bool, bool, bool, time.Time, time.Time) error {
	return nil
}

func (r *userSubOverflowTestRepo) UpdateOverflowToBalance(_ context.Context, id int64, enabled bool) error {
	sub, ok := r.subs[id]
	if !ok {
		return service.ErrSubscriptionNotFound
	}
	sub.OverflowToBalance = enabled
	return nil
}

func newUserSubscriptionTestRouter(h *SubscriptionHandler, userID int64, withAuth bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	if withAuth {
		r.Use(func(c *gin.Context) {
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: userID})
			c.Next()
		})
	}
	r.GET("/api/v1/subscriptions/progress", h.GetProgress)
	r.GET("/api/v1/subscriptions/summary", h.GetSummary)
	r.PUT("/api/v1/subscriptions/:id/overflow", h.SetOverflow)
	r.PUT("/api/v1/subscriptions/:id/auto-renew", h.SetAutoRenew)
	r.POST("/api/v1/subscriptions/:id/waffo-portal", h.CreateWaffoPortal)
	return r
}

func TestSubscriptionHandler_SetOverflow(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	windowLimit := 2.0
	group := &service.Group{
		ID:                   10,
		Name:                 "Go Plan",
		SubscriptionType:     service.SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &windowLimit,
		AllowBalanceOverflow: true,
	}
	repo := &userSubOverflowTestRepo{
		subs: map[int64]*service.UserSubscription{
			100: {
				ID:                100,
				UserID:            1,
				GroupID:           group.ID,
				Status:            service.SubscriptionStatusActive,
				StartsAt:          now.Add(-time.Hour),
				ExpiresAt:         now.Add(24 * time.Hour),
				WindowStart:       &now,
				WindowUsageUSD:    1.25,
				OverflowToBalance: true,
				Group:             group,
			},
			200: {
				ID:                200,
				UserID:            2,
				GroupID:           group.ID,
				Status:            service.SubscriptionStatusActive,
				StartsAt:          now.Add(-time.Hour),
				ExpiresAt:         now.Add(24 * time.Hour),
				OverflowToBalance: true,
				Group:             group,
			},
		},
	}
	svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewSubscriptionHandler(svc)

	t.Run("owner toggles overflow false then true", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 1, true)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/overflow", bytes.NewBufferString(`{"overflow_to_balance":false}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var resp struct {
			Code int `json:"code"`
			Data struct {
				ID                int64      `json:"id"`
				WindowStart       *time.Time `json:"window_start"`
				WindowUsageUSD    float64    `json:"window_usage_usd"`
				OverflowToBalance bool       `json:"overflow_to_balance"`
				Group             *struct {
					WindowHours          int      `json:"window_hours"`
					WindowLimitUSD       *float64 `json:"window_limit_usd"`
					AllowBalanceOverflow bool     `json:"allow_balance_overflow"`
				} `json:"group"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Equal(t, 0, resp.Code)
		require.Equal(t, int64(100), resp.Data.ID)
		require.False(t, resp.Data.OverflowToBalance)
		require.Equal(t, 1.25, resp.Data.WindowUsageUSD)
		require.NotNil(t, resp.Data.WindowStart)
		require.NotNil(t, resp.Data.Group)
		require.Equal(t, 5, resp.Data.Group.WindowHours)
		require.NotNil(t, resp.Data.Group.WindowLimitUSD)
		require.Equal(t, 2.0, *resp.Data.Group.WindowLimitUSD)
		require.True(t, resp.Data.Group.AllowBalanceOverflow)

		req2 := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/overflow", bytes.NewBufferString(`{"overflow_to_balance":true}`))
		req2.Header.Set("Content-Type", "application/json")
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, req2)
		require.Equal(t, http.StatusOK, w2.Code, w2.Body.String())
		require.True(t, repo.subs[100].OverflowToBalance)
	})

	t.Run("cannot toggle another users subscription", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 1, true)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/200/overflow", bytes.NewBufferString(`{"overflow_to_balance":false}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())
		require.True(t, repo.subs[200].OverflowToBalance, "other user's subscription must remain unchanged")
	})

	t.Run("rejects missing body field and invalid id", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 1, true)

		req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/overflow", bytes.NewBufferString(`{}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code)

		reqBadID := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/abc/overflow", bytes.NewBufferString(`{"overflow_to_balance":true}`))
		reqBadID.Header.Set("Content-Type", "application/json")
		wBadID := httptest.NewRecorder()
		r.ServeHTTP(wBadID, reqBadID)
		require.Equal(t, http.StatusBadRequest, wBadID.Code)
	})

	t.Run("rejects unauthenticated request", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 0, false)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/overflow", bytes.NewBufferString(`{"overflow_to_balance":false}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestSubscriptionHandler_ProgressAndSummaryExposeRollingWindowAndOverflow(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	windowLimit := 2.0
	group := &service.Group{
		ID:                   10,
		Name:                 "Go Plan",
		SubscriptionType:     service.SubscriptionTypeSubscription,
		WindowHours:          5,
		WindowLimitUSD:       &windowLimit,
		AllowBalanceOverflow: true,
	}
	repo := &userSubOverflowTestRepo{
		subs: map[int64]*service.UserSubscription{
			100: {
				ID:                100,
				UserID:            1,
				GroupID:           group.ID,
				Status:            service.SubscriptionStatusActive,
				StartsAt:          now.Add(-time.Hour),
				ExpiresAt:         now.Add(24 * time.Hour),
				WindowStart:       &now,
				WindowUsageUSD:    1.2,
				OverflowToBalance: true,
				Group:             group,
			},
		},
	}
	svc := service.NewSubscriptionService(nil, repo, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewSubscriptionHandler(svc)
	r := newUserSubscriptionTestRouter(h, 1, true)

	t.Run("progress", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/progress", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var resp struct {
			Data []struct {
				Subscription struct {
					WindowUsageUSD    float64 `json:"window_usage_usd"`
					OverflowToBalance bool    `json:"overflow_to_balance"`
				} `json:"subscription"`
				Progress struct {
					WindowHours          int  `json:"window_hours"`
					AllowBalanceOverflow bool `json:"allow_balance_overflow"`
					OverflowToBalance    bool `json:"overflow_to_balance"`
					Window               *struct {
						Hours           int     `json:"hours"`
						LimitUSD        float64 `json:"limit_usd"`
						UsedUSD         float64 `json:"used_usd"`
						RemainingUSD    float64 `json:"remaining_usd"`
						Percentage      float64 `json:"percentage"`
						ResetsInSeconds int64   `json:"resets_in_seconds"`
					} `json:"window"`
				} `json:"progress"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Len(t, resp.Data, 1)
		require.Equal(t, 1.2, resp.Data[0].Subscription.WindowUsageUSD)
		require.True(t, resp.Data[0].Subscription.OverflowToBalance)
		require.Equal(t, 5, resp.Data[0].Progress.WindowHours)
		require.True(t, resp.Data[0].Progress.AllowBalanceOverflow)
		require.True(t, resp.Data[0].Progress.OverflowToBalance)
		require.NotNil(t, resp.Data[0].Progress.Window)
		require.Equal(t, 5, resp.Data[0].Progress.Window.Hours)
		require.Equal(t, 2.0, resp.Data[0].Progress.Window.LimitUSD)
		require.Equal(t, 1.2, resp.Data[0].Progress.Window.UsedUSD)
		require.InDelta(t, 60.0, resp.Data[0].Progress.Window.Percentage, 0.01)
		require.Greater(t, resp.Data[0].Progress.Window.ResetsInSeconds, int64(0))
	})

	t.Run("summary", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/subscriptions/summary", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var resp struct {
			Data struct {
				Subscriptions []SubscriptionSummaryItem `json:"subscriptions"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Len(t, resp.Data.Subscriptions, 1)
		item := resp.Data.Subscriptions[0]
		require.Equal(t, 5, item.WindowHours)
		require.Equal(t, 1.2, item.WindowUsedUSD)
		require.Equal(t, 2.0, item.WindowLimitUSD)
		require.True(t, item.AllowBalanceOverflow)
		require.True(t, item.OverflowToBalance)
	})
}

func TestSubscriptionHandler_AutoRenewAndWaffoPortalGuards(t *testing.T) {
	svc := service.NewSubscriptionService(nil, &userSubOverflowTestRepo{}, nil, nil, nil)
	t.Cleanup(svc.Stop)
	h := NewSubscriptionHandler(svc)

	t.Run("unauthenticated rejected", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 1, false)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/auto-renew", bytes.NewBufferString(`{"auto_renew":true}`)))
		require.Equal(t, http.StatusUnauthorized, w.Code)

		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions/100/waffo-portal", nil))
		require.Equal(t, http.StatusUnauthorized, w2.Code)
	})

	t.Run("service unavailable when paymentService not wired", func(t *testing.T) {
		r := newUserSubscriptionTestRouter(h, 1, true)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/auto-renew", bytes.NewBufferString(`{"auto_renew":true}`)))
		require.Equal(t, http.StatusServiceUnavailable, w.Code)

		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions/100/waffo-portal", nil))
		require.Equal(t, http.StatusServiceUnavailable, w2.Code)
	})

	t.Run("validation rejects invalid id or missing auto_renew when paymentService wired", func(t *testing.T) {
		h.SetPaymentService(&service.PaymentService{})
		r := newUserSubscriptionTestRouter(h, 1, true)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/abc/auto-renew", bytes.NewBufferString(`{"auto_renew":true}`)))
		require.Equal(t, http.StatusBadRequest, w.Code)

		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, httptest.NewRequest(http.MethodPut, "/api/v1/subscriptions/100/auto-renew", bytes.NewBufferString(`{}`)))
		require.Equal(t, http.StatusBadRequest, w2.Code)

		w3 := httptest.NewRecorder()
		r.ServeHTTP(w3, httptest.NewRequest(http.MethodPost, "/api/v1/subscriptions/0/waffo-portal", nil))
		require.Equal(t, http.StatusBadRequest, w3.Code)
	})
}
