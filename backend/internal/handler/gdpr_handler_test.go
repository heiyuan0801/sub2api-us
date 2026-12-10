//go:build unit

package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/config"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type gdprHandlerTestSettingRepo struct {
	service.SettingRepository
	values map[string]string
}

func (r *gdprHandlerTestSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	v, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return v, nil
}

func (r *gdprHandlerTestSettingRepo) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *gdprHandlerTestSettingRepo) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func TestGDPRHandlerEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)

	db, err := sql.Open("sqlite", "file:gdpr_handler_test?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)
	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS user_trial_credit_balances (
			user_id INTEGER PRIMARY KEY,
			remaining_balance REAL NOT NULL DEFAULT 0,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	trialGroup, err := client.Group.Create().
		SetName("Trial OpenAI").
		SetPlatform(service.PlatformOpenAI).
		SetStatus(service.StatusActive).
		Save(ctx)
	require.NoError(t, err)
	u, err := client.User.Create().
		SetEmail("gdpr-http@example.com").
		SetUsername("gdprhttp").
		SetPasswordHash("secret-hash-must-not-leak").
		SetSignupSource("google").
		Save(ctx)
	require.NoError(t, err)

	settingRepo := &gdprHandlerTestSettingRepo{
		values: map[string]string{
			service.SettingKeyTrialCreditEnabled:         "true",
			service.SettingKeyTrialCreditSignupAmount:    "0.5",
			service.SettingKeyTrialCreditOAuthBindAmount: "0.5",
			service.SettingKeyTrialCreditOAuthProviders:  "google,github",
			service.SettingKeyTrialCreditMaxPerUser:      "1.0",
			service.SettingKeyTrialCreditAllowedGroupIDs: service.MarshalTrialCreditAllowedGroupIDs([]int64{trialGroup.ID}),
		},
	}
	settingSvc := service.NewSettingService(settingRepo, &config.Config{})
	trialSvc := service.NewTrialCreditService(client, settingSvc, nil, nil)
	gdprSvc := service.NewGDPRService(client, nil, nil, nil)
	h := NewGDPRHandler(gdprSvc, trialSvc)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: u.ID, Concurrency: 5})
		c.Next()
	})
	r.GET("/api/v1/user/trial-credit-status", h.GetTrialCreditStatus)
	r.GET("/api/v1/user/gdpr/export", h.ExportData)
	r.POST("/api/v1/user/gdpr/delete-account", h.DeleteAccount)

	// 1. GET /api/v1/user/trial-credit-status
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/user/trial-credit-status", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var statusResp struct {
		Code int                       `json:"code"`
		Data service.TrialCreditStatus `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &statusResp))
	require.Equal(t, 0, statusResp.Code)
	require.True(t, statusResp.Data.Enabled)
	require.InDelta(t, 1.0, statusResp.Data.RemainingClaimable, 1e-9)
	require.Equal(t, []int64{trialGroup.ID}, statusResp.Data.AllowedGroupIDs)
	require.Len(t, statusResp.Data.AllowedGroups, 1)
	require.Equal(t, "Trial OpenAI", statusResp.Data.AllowedGroups[0].Name)

	// 2. GET /api/v1/user/gdpr/export
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/user/gdpr/export", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Contains(t, rec.Header().Get("Content-Disposition"), "account-data-export.json")
	require.NotContains(t, rec.Body.String(), "secret-hash-must-not-leak")
	var exported service.GDPRExportData
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &exported))
	require.Equal(t, "gdpr-http@example.com", exported.Profile.Email)

	// 3. POST /api/v1/user/gdpr/delete-account (wrong email -> 400)
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/user/gdpr/delete-account", bytes.NewBufferString(`{"confirm_email":"other@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Contains(t, rec.Body.String(), "CONFIRM_EMAIL_MISMATCH")

	// 4. POST /api/v1/user/gdpr/delete-account (valid -> 200)
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/user/gdpr/delete-account", bytes.NewBufferString(`{"confirm_email":"gdpr-http@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	require.Contains(t, rec.Body.String(), `"deleted":true`)
}
