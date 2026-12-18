//go:build unit

package admin_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type emailBroadcastSettingRepoStub struct {
	service.SettingRepository
	values map[string]string
}

func (r *emailBroadcastSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}

func (r *emailBroadcastSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if v, ok := r.values[key]; ok {
		return v, nil
	}
	return "", service.ErrSettingNotFound
}

func (r *emailBroadcastSettingRepoStub) Set(_ context.Context, key, value string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[key] = value
	return nil
}

type emailBroadcastUserRepoStub struct {
	service.UserRepository
	users []service.User
}

func (r *emailBroadcastUserRepoStub) ListWithFilters(_ context.Context, params pagination.PaginationParams, filters service.UserListFilters) ([]service.User, *pagination.PaginationResult, error) {
	out := make([]service.User, 0, len(r.users))
	for _, u := range r.users {
		if filters.Status != "" && u.Status != filters.Status {
			continue
		}
		out = append(out, u)
	}
	return out, &pagination.PaginationResult{
		Total:    int64(len(out)),
		Page:     1,
		PageSize: params.Limit(),
		Pages:    1,
	}, nil
}

func newBroadcastHandlerRouter(t *testing.T, settings map[string]string, users []service.User, resendHandler http.HandlerFunc) (*gin.Engine, *httptest.Server) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	srv := httptest.NewServer(resendHandler)
	t.Cleanup(srv.Close)

	svc := service.NewResendBroadcastService(
		&emailBroadcastSettingRepoStub{values: settings},
		&emailBroadcastUserRepoStub{users: users},
		nil,
	)
	svc.SetRateControlForTesting(0, 2, func(context.Context, time.Duration) error { return nil }, nil)
	require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	broadcastHandler := adminhandler.NewEmailBroadcastHandler(svc)
	router := gin.New()
	v1 := router.Group("/api/v1")

	adminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		if c.GetHeader("X-Test-Admin") != "1" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
			return
		}
		c.Next()
	})
	noop := func(c *gin.Context) { c.Next() }

	routes.RegisterAdminRoutes(
		v1,
		&handler.Handlers{
			Admin: &handler.AdminHandlers{
				EmailBroadcast: broadcastHandler,
			},
		},
		adminAuth,
		middleware.AuditLogMiddleware(noop),
		middleware.StepUpAuthMiddleware(noop),
		nil,
		nil,
	)
	return router, srv
}

func doBroadcastRequest(t *testing.T, router *gin.Engine, method, path string, body any, asAdmin bool) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		buf.Write(raw)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if asAdmin {
		req.Header.Set("X-Test-Admin", "1")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestEmailBroadcastHandler_AllRoutesAndAdminAuth(t *testing.T) {
	secret := "re_handler_secret_key"
	router, _ := newBroadcastHandlerRouter(
		t,
		map[string]string{
			service.SettingKeyEmailProvider:            service.EmailProviderResend,
			service.SettingKeyResendAPIKey:             secret,
			service.SettingKeyResendFromEmail:          "noreply@mail.example.com",
			service.SettingKeyResendBroadcastFromEmail: "news@news.example.com",
			service.SettingKeyResendBroadcastFromName:  "Sub2API News",
		},
		[]service.User{
			{ID: 1, Email: "alice@example.com", Username: "Alice", Status: service.StatusActive, Balance: 25},
		},
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/segments":
				_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"seg_1","name":"Active"}],"has_more":false}`))
			case r.Method == http.MethodPost && r.URL.Path == "/segments":
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"seg_2","name":"VIP","object":"segment"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_1":
				_, _ = w.Write([]byte(`{"id":"seg_1","name":"Active","object":"segment"}`))
			case r.Method == http.MethodDelete && r.URL.Path == "/segments/seg_2":
				_, _ = w.Write([]byte(`{"id":"seg_2","deleted":true}`))
			case r.Method == http.MethodGet && r.URL.Path == "/contacts":
				_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
			case r.Method == http.MethodGet && r.URL.Path == "/segments/seg_1/contacts":
				_, _ = w.Write([]byte(`{"object":"list","data":[],"has_more":false}`))
			case r.Method == http.MethodPost && r.URL.Path == "/contacts":
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"object":"contact","id":"ct_1"}`))
			case r.Method == http.MethodGet && r.URL.Path == "/broadcasts":
				_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"bc_1","name":"Demo","segment_id":"seg_1","status":"draft"}],"has_more":false}`))
			case r.Method == http.MethodGet && r.URL.Path == "/broadcasts/bc_1":
				_, _ = w.Write([]byte(`{"id":"bc_1","name":"Demo","segment_id":"seg_1","status":"draft","html":"<p>Hi</p>"}`))
			case r.Method == http.MethodPost && r.URL.Path == "/broadcasts":
				w.WriteHeader(http.StatusCreated)
				_, _ = w.Write([]byte(`{"id":"bc_1"}`))
			case r.Method == http.MethodPost && r.URL.Path == "/broadcasts/bc_1/send":
				_, _ = w.Write([]byte(`{"id":"bc_1"}`))
			case r.Method == http.MethodDelete && r.URL.Path == "/broadcasts/bc_1":
				_, _ = w.Write([]byte(`{"id":"bc_1","deleted":true}`))
			case r.Method == http.MethodPost && r.URL.Path == "/emails":
				_, _ = w.Write([]byte(`{"id":"re_test_1"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		},
	)

	// 1. Unauthenticated requests are rejected by AdminAuthMiddleware
	rec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/config", nil, false)
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	// 2. GET /config
	rec = doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/config", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotContains(t, rec.Body.String(), secret)
	require.Contains(t, rec.Body.String(), `"using_dedicated_broadcast_from":true`)

	// 3. Segments CRUD
	rec = doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/segments", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"seg_1"`)

	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/segments", map[string]any{"name": "VIP"}, true)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Contains(t, rec.Body.String(), `"seg_2"`)

	rec = doBroadcastRequest(t, router, http.MethodDelete, "/api/v1/admin/email-broadcasts/segments/seg_2", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"deleted":true`)

	// 4. Sync preview & sync
	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/sync/preview", map[string]any{
		"audience_filter": "positive_balance",
	}, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"total_matched":1`)

	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/sync", map[string]any{
		"segment_id":      "seg_1",
		"audience_filter": "all_active",
	}, true)
	require.Equal(t, http.StatusAccepted, rec.Code)
	var startEnv struct {
		Data service.SyncContactsJob `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &startEnv))
	require.NotEmpty(t, startEnv.Data.JobID)
	require.Equal(t, "seg_1", startEnv.Data.SegmentID)
	require.Equal(t, 1, startEnv.Data.TotalMatched)

	// Poll async sync job until completed
	var polled service.SyncContactsJob
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		statusRec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/sync/jobs/"+startEnv.Data.JobID, nil, true)
		require.Equal(t, http.StatusOK, statusRec.Code)
		var pollEnv struct {
			Data service.SyncContactsJob `json:"data"`
		}
		require.NoError(t, json.Unmarshal(statusRec.Body.Bytes(), &pollEnv))
		polled = pollEnv.Data
		if polled.Status != service.SyncJobStatusRunning {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Equal(t, service.SyncJobStatusCompleted, polled.Status)
	require.Equal(t, 1, polled.Created)
	require.Equal(t, 1, polled.Processed)

	// Latest sync status endpoint returns the completed job
	latestRec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/sync/status", nil, true)
	require.Equal(t, http.StatusOK, latestRec.Code)
	require.Contains(t, latestRec.Body.String(), startEnv.Data.JobID)

	// 5. Broadcasts CRUD + Send + Test Preview
	rec = doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"bc_1"`)

	rec = doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/bc_1", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"Demo"`)

	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts", map[string]any{
		"name":       "Demo",
		"segment_id": "seg_1",
		"subject":    "Hello",
		"html":       "<p>World</p>",
	}, true)
	require.Equal(t, http.StatusCreated, rec.Code)
	require.Contains(t, rec.Body.String(), `"bc_1"`)

	// Send with empty body (no Content-Length) works cleanly
	emptyReq := httptest.NewRequest(http.MethodPost, "/api/v1/admin/email-broadcasts/bc_1/send", nil)
	emptyReq.Header.Set("X-Test-Admin", "1")
	emptyRec := httptest.NewRecorder()
	router.ServeHTTP(emptyRec, emptyReq)
	require.Equal(t, http.StatusOK, emptyRec.Code)
	require.Contains(t, emptyRec.Body.String(), `"status":"queued"`)

	rec = doBroadcastRequest(t, router, http.MethodDelete, "/api/v1/admin/email-broadcasts/bc_1", nil, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"deleted":true`)

	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/test-send", map[string]any{
		"to_email": "admin@example.com",
		"subject":  "Preview Test",
		"html":     "<p>Hi {{{FIRST_NAME|there}}}</p>",
	}, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"email_id":"re_test_1"`)
}

func TestEmailBroadcastHandler_SendingOnlyKeyErrorCode(t *testing.T) {
	secret := "re_sending_only_secret"
	router, _ := newBroadcastHandlerRouter(
		t,
		map[string]string{
			service.SettingKeyResendAPIKey: secret,
		},
		nil,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"restricted_api_key","message":"This API key is restricted to only send emails (` + secret + `)"}`))
		},
	)

	rec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/segments", nil, true)
	require.Equal(t, http.StatusForbidden, rec.Code)
	require.True(t, strings.Contains(rec.Body.String(), `"reason":"RESEND_FULL_ACCESS_KEY_REQUIRED"`), rec.Body.String())
	require.NotContains(t, rec.Body.String(), secret)
}

func TestEmailBroadcastHandler_InvalidKeyDoesNotReturnHTTP401(t *testing.T) {
	secret := "re_invalid_secret_key_must_redact"
	router, _ := newBroadcastHandlerRouter(
		t,
		map[string]string{
			service.SettingKeyResendAPIKey: secret,
		},
		nil,
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"validation_error","message":"API key is invalid: ` + secret + `"}`))
		},
	)

	rec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/segments", nil, true)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.NotEqual(t, http.StatusUnauthorized, rec.Code)
	require.Contains(t, rec.Body.String(), `"reason":"RESEND_AUTH_FAILED"`)
	require.NotContains(t, rec.Body.String(), secret)
	require.Contains(t, rec.Body.String(), "[REDACTED]")
}

type handlerMarketingUnsubStub struct {
	emails map[string]string
}

func (r *handlerMarketingUnsubStub) ListUnsubscribedEmails(_ context.Context) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(r.emails))
	for k := range r.emails {
		out[k] = struct{}{}
	}
	return out, nil
}

func (r *handlerMarketingUnsubStub) Unsubscribe(_ context.Context, email, reason string) error {
	if r.emails == nil {
		r.emails = map[string]string{}
	}
	r.emails[strings.ToLower(strings.TrimSpace(email))] = reason
	return nil
}

func (r *handlerMarketingUnsubStub) Count(_ context.Context) (int64, error) {
	return int64(len(r.emails)), nil
}

func TestEmailBroadcastHandler_DirectBatchAndMarketingUnsubscribe(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var capturedUnsubURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/emails/batch", r.URL.Path)
		var payload []struct {
			To      []string          `json:"to"`
			Headers map[string]string `json:"headers"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Len(t, payload, 1)
		header := payload[0].Headers["List-Unsubscribe"]
		capturedUnsubURL = strings.TrimSuffix(strings.TrimPrefix(header, "<"), ">")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "em_batch_1"}}})
	}))
	defer srv.Close()

	unsubStub := &handlerMarketingUnsubStub{emails: map[string]string{}}
	svc := service.NewResendBroadcastService(
		&emailBroadcastSettingRepoStub{values: map[string]string{
			service.SettingKeyResendAPIKey:               "re_batch_test_key",
			service.SettingKeyResendBroadcastFromEmail:   "news@mail.openmo.dev",
			service.SettingKeyFrontendURL:                "https://openmo.dev",
			service.SettingKeyBroadcastUnsubscribeSecret: "handler-test-secret",
		}},
		&emailBroadcastUserRepoStub{users: []service.User{
			{ID: 1, Email: "alice@example.com", Username: "Alice", Status: service.StatusActive, Balance: 5},
		}},
		nil,
	)
	svc.SetUnsubscribeRepository(unsubStub)
	svc.SetRateControlForTesting(0, 2, func(context.Context, time.Duration) error { return nil }, nil)
	require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	broadcastHandler := adminhandler.NewEmailBroadcastHandler(svc)
	router := gin.New()
	v1 := router.Group("/api/v1")
	v1.GET("/settings/marketing-unsubscribe", broadcastHandler.HandleMarketingUnsubscribe)
	v1.POST("/settings/marketing-unsubscribe", broadcastHandler.HandleMarketingUnsubscribe)

	adminAuth := middleware.AdminAuthMiddleware(func(c *gin.Context) { c.Next() })
	noop := func(c *gin.Context) { c.Next() }
	routes.RegisterAdminRoutes(
		v1,
		&handler.Handlers{Admin: &handler.AdminHandlers{EmailBroadcast: broadcastHandler}},
		adminAuth,
		middleware.AuditLogMiddleware(noop),
		middleware.StepUpAuthMiddleware(noop),
		nil,
		nil,
	)

	// 1. Preview returns 1 eligible recipient.
	rec := doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/direct/preview", map[string]any{
		"audience_filter": "all_active",
	}, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"eligible_recipients":1`)
	require.Contains(t, rec.Body.String(), `"batch_count":1`)

	// 2. Start direct batch send.
	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/direct/send", map[string]any{
		"name":            "Holiday Test",
		"audience_filter": "all_active",
		"subject":         "Holiday Greetings",
		"html":            "<p>Hello {{{FIRST_NAME|there}}}</p>",
	}, true)
	require.True(t, rec.Code == http.StatusAccepted || rec.Code == http.StatusOK, rec.Body.String())

	// Wait for completion via status endpoint.
	require.Eventually(t, func() bool {
		statusRec := doBroadcastRequest(t, router, http.MethodGet, "/api/v1/admin/email-broadcasts/direct/status", nil, true)
		return statusRec.Code == http.StatusOK && strings.Contains(statusRec.Body.String(), `"status":"completed"`)
	}, 3*time.Second, 20*time.Millisecond)

	require.Contains(t, capturedUnsubURL, "/api/v1/settings/marketing-unsubscribe?token=")
	unsubPath := strings.TrimPrefix(capturedUnsubURL, "https://openmo.dev")

	// 3. GET renders confirmation form without opting out yet.
	getReq := httptest.NewRequest(http.MethodGet, unsubPath, nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	require.Equal(t, http.StatusOK, getRec.Code)
	require.Contains(t, getRec.Body.String(), "Confirm Unsubscribe")
	require.Empty(t, unsubStub.emails)

	// 4. POST executes RFC 8058 one-click opt-out and subsequent preview skips alice.
	postReq := httptest.NewRequest(http.MethodPost, unsubPath, strings.NewReader("List-Unsubscribe=One-Click"))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRec := httptest.NewRecorder()
	router.ServeHTTP(postRec, postReq)
	require.Equal(t, http.StatusOK, postRec.Code)
	require.Contains(t, postRec.Body.String(), "Unsubscribed Successfully")
	require.Equal(t, "rfc8058_one_click", unsubStub.emails["alice@example.com"])

	rec = doBroadcastRequest(t, router, http.MethodPost, "/api/v1/admin/email-broadcasts/direct/preview", map[string]any{
		"audience_filter": "all_active",
	}, true)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"eligible_recipients":0`)
	require.Contains(t, rec.Body.String(), `"skipped_unsubscribed":1`)
}
