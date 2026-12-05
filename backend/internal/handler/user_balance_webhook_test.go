//go:build unit

package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestUserHandlerBalanceNotifyWebhookProfileAndTestEndpoint(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	repo := &userHandlerRepoStub{
		user: &service.User{
			ID:       9,
			Email:    "alerts@example.com",
			Username: "alertuser",
			Balance:  25.5,
		},
	}
	userSvc := service.NewUserService(repo, nil, nil, nil)
	h := NewUserHandler(userSvc, nil, nil, nil, nil, nil)

	// 1. Update profile saves a valid public HTTPS webhook URL
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 9})
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/user", bytes.NewBufferString(`{"balance_notify_webhook_url":"https://discord.com/api/webhooks/1/abc"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateProfile(c)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "https://discord.com/api/webhooks/1/abc", repo.user.BalanceNotifyWebhookURL)

	var profileResp struct {
		Code int `json:"code"`
		Data struct {
			BalanceNotifyWebhookURL string `json:"balance_notify_webhook_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &profileResp))
	require.Equal(t, "https://discord.com/api/webhooks/1/abc", profileResp.Data.BalanceNotifyWebhookURL)

	// 2. Rejects SSRF loopback & metadata URLs on UpdateProfile
	for _, bad := range []string{
		`{"balance_notify_webhook_url":"http://127.0.0.1:8080/hook"}`,
		`{"balance_notify_webhook_url":"http://169.254.169.254/latest/meta-data/"}`,
		`{"balance_notify_webhook_url":"http://localhost/internal"}`,
	} {
		rec = httptest.NewRecorder()
		c, _ = gin.CreateTestContext(rec)
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 9})
		c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/user", bytes.NewBufferString(bad))
		c.Request.Header.Set("Content-Type", "application/json")
		h.UpdateProfile(c)
		require.Equal(t, http.StatusBadRequest, rec.Code, "payload=%s", bad)
	}

	// 3. Clearing webhook URL with empty string succeeds
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 9})
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/user", bytes.NewBufferString(`{"balance_notify_webhook_url":""}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.UpdateProfile(c)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "", repo.user.BalanceNotifyWebhookURL)

	// 4. TestBalanceNotifyWebhook returns 401 when unauthenticated
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/user/balance-notify/test-webhook", nil)
	h.TestBalanceNotifyWebhook(c)
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	// 5. TestBalanceNotifyWebhook returns 400 when no webhook URL is saved or provided
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 9})
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/user/balance-notify/test-webhook", nil)
	h.TestBalanceNotifyWebhook(c)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// 6. TestBalanceNotifyWebhook blocks SSRF override URL
	rec = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(rec)
	c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 9})
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/user/balance-notify/test-webhook", bytes.NewBufferString(`{"webhook_url":"http://169.254.169.254/latest/meta-data/"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	h.TestBalanceNotifyWebhook(c)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}
