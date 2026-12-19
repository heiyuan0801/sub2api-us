package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUsageUnrestrictedIncludesWeeklyWindowStart(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/usage", nil)

	weeklyWindowStart := time.Date(2026, time.July, 13, 0, 30, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	c.Set(string(middleware.ContextKeySubscription), &service.UserSubscription{
		WeeklyWindowStart: &weeklyWindowStart,
	})

	handler := &GatewayHandler{}
	handler.usageUnrestricted(
		c,
		context.Background(),
		&service.APIKey{Group: &service.Group{
			Name:             "Weekly plan",
			SubscriptionType: service.SubscriptionTypeSubscription,
		}},
		middleware.AuthSubject{},
		nil,
		nil,
		nil,
	)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Subscription struct {
			WeeklyWindowStart *time.Time `json:"weekly_window_start"`
		} `json:"subscription"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.NotNil(t, response.Subscription.WeeklyWindowStart)
	require.True(t, weeklyWindowStart.Equal(*response.Subscription.WeeklyWindowStart))
}

func TestUsageUnrestrictedIncludesRollingWindowAndRemaining(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/usage", nil)

	windowStart := time.Date(2026, time.July, 13, 1, 0, 0, 0, time.UTC)
	windowLimit := 2.0
	dailyLimit := 10.0
	c.Set(string(middleware.ContextKeySubscription), &service.UserSubscription{
		WindowStart:       &windowStart,
		WindowUsageUSD:    1.25,
		DailyUsageUSD:     3.0,
		OverflowToBalance: true,
	})

	handler := &GatewayHandler{}
	handler.usageUnrestricted(
		c,
		context.Background(),
		&service.APIKey{Group: &service.Group{
			Name:                 "Go plan",
			SubscriptionType:     service.SubscriptionTypeSubscription,
			WindowHours:          5,
			WindowLimitUSD:       &windowLimit,
			DailyLimitUSD:        &dailyLimit,
			AllowBalanceOverflow: true,
		}},
		middleware.AuthSubject{},
		nil,
		nil,
		nil,
	)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Remaining    float64 `json:"remaining"`
		Subscription struct {
			WindowHours          int        `json:"window_hours"`
			WindowUsageUSD       float64    `json:"window_usage_usd"`
			WindowLimitUSD       *float64   `json:"window_limit_usd"`
			WindowStart          *time.Time `json:"window_start"`
			AllowBalanceOverflow bool       `json:"allow_balance_overflow"`
			OverflowToBalance    bool       `json:"overflow_to_balance"`
		} `json:"subscription"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.InDelta(t, 0.75, response.Remaining, 0.0001)
	require.Equal(t, 5, response.Subscription.WindowHours)
	require.Equal(t, 1.25, response.Subscription.WindowUsageUSD)
	require.NotNil(t, response.Subscription.WindowLimitUSD)
	require.Equal(t, 2.0, *response.Subscription.WindowLimitUSD)
	require.NotNil(t, response.Subscription.WindowStart)
	require.True(t, windowStart.Equal(*response.Subscription.WindowStart))
	require.True(t, response.Subscription.AllowBalanceOverflow)
	require.True(t, response.Subscription.OverflowToBalance)
}

func TestUsageUnrestrictedNormalizesExpiredRollingWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodGet, "/v1/usage", nil)

	now := time.Now().UTC()
	expiredWindowStart := now.Add(-6 * time.Hour)
	windowLimit := 12.0
	dailyLimit := 30.0
	c.Set(string(middleware.ContextKeySubscription), &service.UserSubscription{
		StartsAt:          now.Add(-24 * time.Hour),
		ExpiresAt:         now.Add(29 * 24 * time.Hour),
		Status:            service.SubscriptionStatusActive,
		WindowStart:       &expiredWindowStart,
		WindowUsageUSD:    12.0,
		DailyUsageUSD:     12.0,
		OverflowToBalance: true,
	})

	handler := &GatewayHandler{}
	handler.usageUnrestricted(
		c,
		context.Background(),
		&service.APIKey{Group: &service.Group{
			Name:                 "OpenCode Go",
			SubscriptionType:     service.SubscriptionTypeSubscription,
			WindowHours:          5,
			WindowLimitUSD:       &windowLimit,
			DailyLimitUSD:        &dailyLimit,
			AllowBalanceOverflow: true,
		}},
		middleware.AuthSubject{},
		nil,
		nil,
		nil,
	)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Remaining    float64 `json:"remaining"`
		Subscription struct {
			WindowUsageUSD float64    `json:"window_usage_usd"`
			WindowStart    *time.Time `json:"window_start"`
		} `json:"subscription"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Zero(t, response.Subscription.WindowUsageUSD)
	require.Nil(t, response.Subscription.WindowStart)
	// Full 5h window ($12) is available again (min(12, 30-12) = 12)
	require.InDelta(t, 12.0, response.Remaining, 0.0001)
}
