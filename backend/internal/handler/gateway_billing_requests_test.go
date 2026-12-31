package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type unavailableBillingUser struct{ service.UserRepository }

func (unavailableBillingUser) GetByID(context.Context, int64) (*service.User, error) {
	return nil, errors.New("offline")
}

type billingRequestRows struct{ service.UsageLogRepository }

func (billingRequestRows) ListByAPIKeyAndRequestIDs(_ context.Context, userID, keyID int64, ids []string) ([]*service.UsageLog, error) {
	return []*service.UsageLog{{UserID: userID, APIKeyID: keyID, RequestID: ids[0], Model: "m", ActualCost: 0}}, nil
}

func TestBillingRequestsZeroCostAndBalanceFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &GatewayHandler{userService: service.NewUserService(unavailableBillingUser{}, nil, nil, nil), usageService: service.NewUsageService(billingRequestRows{}, nil, nil, nil)}
	for _, test := range []struct {
		name         string
		user         int64
		subscription bool
		want         int
	}{
		{"user-mismatch", 2, false, 401}, {"no-wallet", 1, false, 200}, {"subscription", 1, true, 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("POST", middleware.BillingRequestsPath, strings.NewReader(`{"client_request_ids":["98765432"]}`))
			key := &service.APIKey{ID: 9, UserID: 1, Group: &service.Group{}}
			if test.subscription {
				key.Group.SubscriptionType = service.SubscriptionTypeSubscription
			}
			c.Set(string(middleware.ContextKeyAPIKey), key)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: test.user})
			h.KeyBillingRequests(c)
			require.Equal(t, test.want, w.Code)
			if test.want != 200 {
				return
			}
			var result map[string]any
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
			require.Equal(t, []any{}, result["pending_client_request_ids"])
			items, ok := result["items"].([]any)
			require.True(t, ok)
			require.Len(t, items, 1)
			first, ok := items[0].(map[string]any)
			require.True(t, ok)
			require.Equal(t, 0.0, first["actual_cost"])
			if test.subscription {
				balance, ok := result["balance"].(map[string]any)
				require.True(t, ok)
				require.Equal(t, "subscription", balance["scope"])
				require.Nil(t, balance["remaining"])
			} else {
				require.Nil(t, result["balance"])
			}
		})
	}
}
