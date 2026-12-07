//go:build unit

package admin

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newResendSettingTestHandler(t *testing.T, stored map[string]string) (*SettingHandler, *settingHandlerRepoStub, *service.EmailService) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := &settingHandlerRepoStub{values: stored}
	settingSvc := service.NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
	emailSvc := service.NewEmailService(repo, nil)
	return NewSettingHandler(settingSvc, emailSvc, nil, nil, nil, nil, nil), repo, emailSvc
}

func doAdminJSONRequest(t *testing.T, method, path string, body map[string]any, fn func(*gin.Context)) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(method, path, reader)
	c.Request.Header.Set("Content-Type", "application/json")
	fn(c)
	return rec
}

func TestAdminSettings_ResendSecretMaskingPreservationAndValidation(t *testing.T) {
	secret := "re_admin_secret_do_not_echo"
	h, repo, _ := newResendSettingTestHandler(t, map[string]string{
		service.SettingKeySiteName: "Sub2API US",
	})

	// 1. Save Resend settings via PUT /api/v1/admin/settings
	rec := doUpdateSettings(t, h, map[string]any{
		"email_provider":              "resend",
		"resend_api_key":              secret,
		"resend_from_email":           "onboarding@resend.dev",
		"resend_from_name":            "Sub2API Mail",
		"resend_reply_to":             "support@example.com",
		"resend_broadcast_from_email": "news@news.example.com",
		"resend_broadcast_from_name":  "Sub2API News",
		"resend_broadcast_reply_to":   "news-reply@example.com",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NotContains(t, rec.Body.String(), secret, "PUT response must never echo resend_api_key")

	var putResp struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &putResp))
	require.Equal(t, "resend", putResp.Data["email_provider"])
	require.Equal(t, true, putResp.Data["resend_api_key_configured"])
	require.Equal(t, "onboarding@resend.dev", putResp.Data["resend_from_email"])
	require.Equal(t, "Sub2API Mail", putResp.Data["resend_from_name"])
	require.Equal(t, "support@example.com", putResp.Data["resend_reply_to"])
	require.Equal(t, "news@news.example.com", putResp.Data["resend_broadcast_from_email"])
	require.Equal(t, "Sub2API News", putResp.Data["resend_broadcast_from_name"])
	require.Equal(t, "news-reply@example.com", putResp.Data["resend_broadcast_reply_to"])
	_, hasPlainKey := putResp.Data["resend_api_key"]
	require.False(t, hasPlainKey)

	// 2. GET /api/v1/admin/settings masks secret
	getRec := doAdminJSONRequest(t, http.MethodGet, "/api/v1/admin/settings", nil, h.GetSettings)
	require.Equal(t, http.StatusOK, getRec.Code)
	require.NotContains(t, getRec.Body.String(), secret, "GET response must never echo resend_api_key")
	var getResp struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(getRec.Body.Bytes(), &getResp))
	require.Equal(t, "resend", getResp.Data["email_provider"])
	require.Equal(t, true, getResp.Data["resend_api_key_configured"])
	_, hasPlainKey = getResp.Data["resend_api_key"]
	require.False(t, hasPlainKey)

	// 3. Partial update omitting Resend fields preserves everything
	rec = doUpdateSettings(t, h, map[string]any{
		"site_name": "Sub2API Global",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "resend", repo.values[service.SettingKeyEmailProvider])
	require.Equal(t, secret, repo.values[service.SettingKeyResendAPIKey])
	require.Equal(t, "onboarding@resend.dev", repo.values[service.SettingKeyResendFromEmail])
	require.Equal(t, "Sub2API Mail", repo.values[service.SettingKeyResendFromName])
	require.Equal(t, "support@example.com", repo.values[service.SettingKeyResendReplyTo])
	require.Equal(t, "news@news.example.com", repo.values[service.SettingKeyResendBroadcastFromEmail])
	require.Equal(t, "Sub2API News", repo.values[service.SettingKeyResendBroadcastFromName])
	require.Equal(t, "news-reply@example.com", repo.values[service.SettingKeyResendBroadcastReplyTo])

	// 4. Empty resend_api_key on PUT preserves stored key
	rec = doUpdateSettings(t, h, map[string]any{
		"email_provider":    "resend",
		"resend_api_key":    "",
		"resend_from_email": "noreply@mail.example.com",
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, secret, repo.values[service.SettingKeyResendAPIKey])
	require.Equal(t, "noreply@mail.example.com", repo.values[service.SettingKeyResendFromEmail])

	// 5. Explicit clear_resend_api_key clears stored key
	rec = doUpdateSettings(t, h, map[string]any{
		"clear_resend_api_key": true,
	}, nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "", repo.values[service.SettingKeyResendAPIKey])
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &putResp))
	require.Equal(t, false, putResp.Data["resend_api_key_configured"])

	// 6. Strict validation rejects invalid values
	invalidPayloads := []map[string]any{
		{"email_provider": "sendgrid"},
		{"email_provider": ""},
		{"resend_from_email": "not-an-email"},
		{"resend_from_email": "Display <a@example.com>"},
		{"resend_reply_to": "bad@localhost"},
		{"resend_from_name": "Injected\r\nBcc: evil@example.com"},
		{"resend_broadcast_from_email": "not-an-email"},
		{"resend_broadcast_reply_to": "bad@localhost"},
		{"resend_broadcast_from_name": "Broadcast\r\nBcc: evil@example.com"},
		{"resend_api_key": "re_bad\nkey"},
	}
	for _, payload := range invalidPayloads {
		rec = doUpdateSettings(t, h, payload, nil)
		require.Equal(t, http.StatusBadRequest, rec.Code, "expected 400 for payload %#v", payload)
	}
}

func TestAdminSendTestEmail_ResendSuccessFallbackAndError(t *testing.T) {
	var (
		gotAuth string
		gotBody map[string]any
		status  = http.StatusOK
		respRaw = `{"id":"re_test_email_789"}`
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotBody))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respRaw))
	}))
	defer srv.Close()

	h, _, emailSvc := newResendSettingTestHandler(t, map[string]string{
		service.SettingKeySiteName:        "Sub2API US",
		service.SettingKeyEmailProvider:   service.EmailProviderResend,
		service.SettingKeyResendAPIKey:    "re_saved_secret_key",
		service.SettingKeyResendFromEmail: "noreply@mail.example.com",
		service.SettingKeyResendFromName:  "Sub2API US",
		service.SettingKeyResendReplyTo:   "support@example.com",
	})
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	// 1. Uses saved Resend key when resend_api_key is omitted/blank
	rec := doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":          "admin@example.com",
		"email_provider": "resend",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "Bearer re_saved_secret_key", gotAuth)
	require.Equal(t, "Sub2API US <noreply@mail.example.com>", gotBody["from"])
	require.Equal(t, []any{"admin@example.com"}, gotBody["to"])
	require.Equal(t, "support@example.com", gotBody["reply_to"])

	var okResp struct {
		Code int            `json:"code"`
		Data map[string]any `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &okResp))
	require.Equal(t, "resend", okResp.Data["provider"])
	require.Equal(t, "re_test_email_789", okResp.Data["email_id"])

	// 2. Explicit overrides take precedence over saved values
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":             "admin@example.com",
		"email_provider":    "resend",
		"resend_api_key":    "re_override_key",
		"resend_from_email": "onboarding@resend.dev",
		"resend_from_name":  "Sandbox",
		"resend_reply_to":   "reply@example.com",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "Bearer re_override_key", gotAuth)
	require.Equal(t, "Sandbox <onboarding@resend.dev>", gotBody["from"])
	require.Equal(t, "reply@example.com", gotBody["reply_to"])

	// 3. Rejects header injection in resend_from_name
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":            "admin@example.com",
		"email_provider":   "resend",
		"resend_from_name": "Evil\r\nBcc: x@example.com",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// 4. Rejects invalid email_provider
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":          "admin@example.com",
		"email_provider": "postmark",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusBadRequest, rec.Code)

	// 5. Surfaces Resend error cleanly without leaking API key
	status = http.StatusUnprocessableEntity
	respRaw = `{"statusCode":422,"name":"validation_error","message":"The sender address is not verified"}`
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":          "admin@example.com",
		"email_provider": "resend",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "not verified")
	require.NotContains(t, rec.Body.String(), "re_saved_secret_key")
}

func TestAdminTestSMTPConnection_SupportsResendProvider(t *testing.T) {
	status := http.StatusOK
	respRaw := `{"data":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "/domains", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(respRaw))
	}))
	defer srv.Close()

	h, _, emailSvc := newResendSettingTestHandler(t, map[string]string{
		service.SettingKeyEmailProvider: service.EmailProviderResend,
		service.SettingKeyResendAPIKey:  "re_conn_test_key",
	})
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	// Uses saved Resend key
	rec := doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/test-smtp", map[string]any{
		"email_provider": "resend",
	}, h.TestSMTPConnection)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), `"provider":"resend"`)

	// Sending-only key response succeeds
	status = http.StatusUnauthorized
	respRaw = `{"statusCode":401,"name":"restricted_api_key","message":"This API key is restricted to only send emails"}`
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/test-smtp", map[string]any{
		"email_provider": "resend",
	}, h.TestSMTPConnection)
	require.Equal(t, http.StatusOK, rec.Code)

	// Invalid key fails with 400
	respRaw = `{"statusCode":401,"name":"validation_error","message":"API key is invalid"}`
	rec = doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/test-smtp", map[string]any{
		"email_provider": "resend",
		"resend_api_key": "re_bad_key",
	}, h.TestSMTPConnection)
	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "API key is invalid")
}

func TestDiffSettings_ResendAuditNamesOnlyNoSecretValues(t *testing.T) {
	before := &service.SystemSettings{
		EmailProvider:          service.EmailProviderSMTP,
		ResendAPIKeyConfigured: false,
	}
	after := &service.SystemSettings{
		EmailProvider:          service.EmailProviderResend,
		ResendAPIKeyConfigured: true,
		ResendFromEmail:          "onboarding@resend.dev",
		ResendFromName:           "Sub2API",
		ResendReplyTo:            "support@example.com",
		ResendBroadcastFromEmail: "news@news.example.com",
		ResendBroadcastFromName:  "Sub2API News",
		ResendBroadcastReplyTo:   "news-reply@example.com",
	}
	secret := "re_audit_must_not_contain_me"
	changed := diffSettings(before, after, nil, nil, UpdateSettingsRequest{
		ResendAPIKey: secret,
	})
	require.Contains(t, changed, "email_provider")
	require.Contains(t, changed, "resend_api_key")
	require.Contains(t, changed, "resend_from_email")
	require.Contains(t, changed, "resend_from_name")
	require.Contains(t, changed, "resend_reply_to")
	require.Contains(t, changed, "resend_broadcast_from_email")
	require.Contains(t, changed, "resend_broadcast_from_name")
	require.Contains(t, changed, "resend_broadcast_reply_to")
	for _, entry := range changed {
		require.NotContains(t, entry, secret)
	}
}

func TestAdminSendTestEmail_BrandedHTMLAndSecurity(t *testing.T) {
	var capturedHTML string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(raw, &payload))
		capturedHTML, _ = payload["html"].(string)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"re_branded_1"}`))
	}))
	defer srv.Close()

	// 1. Valid https logo + frontend URL rendered cleanly; no legacy purple gradient.
	h, _, emailSvc := newResendSettingTestHandler(t, map[string]string{
		service.SettingKeySiteName:        "Sub2API US",
		service.SettingKeySiteSubtitle:    "API Gateway",
		service.SettingKeySiteLogo:        "https://cdn.example.com/logo.png",
		service.SettingKeyFrontendURL:     "https://gateway.example.com",
		service.SettingKeyEmailProvider:   service.EmailProviderResend,
		service.SettingKeyResendAPIKey:    "re_key_1",
		service.SettingKeyResendFromEmail: "noreply@mail.example.com",
	})
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	rec := doAdminJSONRequest(t, http.MethodPost, "/api/v1/admin/settings/send-test-email", map[string]any{
		"email":          "admin@example.com",
		"email_provider": "resend",
	}, h.SendTestEmail)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, capturedHTML, "Sub2API US")
	require.Contains(t, capturedHTML, "API Gateway")
	require.Contains(t, capturedHTML, "Resend")
	require.Contains(t, capturedHTML, `<img src="https://cdn.example.com/logo.png"`)
	require.Contains(t, capturedHTML, `href="https://gateway.example.com"`)
	require.NotContains(t, capturedHTML, "#667eea")
	require.NotContains(t, capturedHTML, "#764ba2")

	// 2. Escapes malicious site_name/provider and rejects data: logo + javascript: URL.
	unsafeHTML := buildTestEmailHTML(service.EmailBrandMeta{
		SiteName:     `<script>alert(1)</script>Brand`,
		SiteSubtitle: `<img src=x onerror=alert(1)>`,
		SiteLogo:     "data:image/png;base64,abc",
		SiteURL:      "javascript:alert(1)",
	}, `SMTP<svg/onload=alert(1)>`)
	require.NotContains(t, unsafeHTML, "<script>")
	require.NotContains(t, unsafeHTML, "<img")
	require.NotContains(t, unsafeHTML, "data:image")
	require.NotContains(t, unsafeHTML, "javascript:")
	require.NotContains(t, unsafeHTML, "<svg")
	require.Contains(t, unsafeHTML, "&lt;script&gt;alert(1)&lt;/script&gt;Brand")
	require.Contains(t, unsafeHTML, "SMTP&lt;svg/onload=alert(1)&gt;")
}
