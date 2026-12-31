//go:build unit

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildVerifyCodeEmailBody_EscapesSiteName(t *testing.T) {
	svc := &EmailService{}

	t.Run("escapes_script_injection", func(t *testing.T) {
		body := svc.buildVerifyCodeEmailBodyWithContext(context.Background(), "123456", `</h1><script>alert(1)</script><h1>`)

		assert.NotContains(t, body, "<script>")
		assert.Contains(t, body, "&lt;script&gt;")
	})

	t.Run("escapes_html_entities", func(t *testing.T) {
		body := svc.buildVerifyCodeEmailBodyWithContext(context.Background(), "123456", `A&B<C>"D`)

		assert.Contains(t, body, "A&amp;B&lt;C&gt;&#34;D")
	})

	t.Run("normal_site_name_unchanged", func(t *testing.T) {
		body := svc.buildVerifyCodeEmailBodyWithContext(context.Background(), "654321", "My Site")

		assert.Contains(t, body, "My Site")
		assert.Contains(t, body, "654321")
		assert.NotContains(t, body, "#667eea")
		assert.NotContains(t, body, "#764ba2")
	})

	t.Run("uses_https_logo_and_skips_data_uri", func(t *testing.T) {
		repo := newNotificationEmailMemorySettingRepo()
		_ = repo.Set(t.Context(), SettingKeySiteLogo, "https://cdn.example.com/logo.png")
		_ = repo.Set(t.Context(), SettingKeyFrontendURL, "https://app.example.com")
		branded := NewEmailService(repo, nil)
		body := branded.buildVerifyCodeEmailBodyWithContext(context.Background(), "123456", "Acme Cloud")
		assert.Contains(t, body, `<img src="https://cdn.example.com/logo.png"`)
		assert.Contains(t, body, `href="https://app.example.com"`)

		_ = repo.Set(t.Context(), SettingKeySiteLogo, "data:image/png;base64,iVBORw0KGgo=")
		_ = repo.Set(t.Context(), SettingKeyFrontendURL, "javascript:alert(1)")
		bodyFallback := branded.buildVerifyCodeEmailBodyWithContext(context.Background(), "123456", "Acme Cloud")
		assert.NotContains(t, bodyFallback, "<img")
		assert.NotContains(t, bodyFallback, "data:image")
		assert.NotContains(t, bodyFallback, "javascript:")
		assert.Contains(t, bodyFallback, ">A<")
	})
}

func TestBuildPasswordResetEmailBody_EscapesSiteName(t *testing.T) {
	svc := &EmailService{}

	t.Run("escapes_html_tags_in_site_name", func(t *testing.T) {
		body := svc.buildPasswordResetEmailBodyWithContext(context.Background(), "https://example.com/reset?token=abc", `</h1><img src=x onerror=alert(1)>`)

		assert.NotContains(t, body, "<img src=x")
		assert.True(t, strings.Contains(body, "&lt;img"))
	})

	t.Run("escapes_html_entities", func(t *testing.T) {
		body := svc.buildPasswordResetEmailBodyWithContext(context.Background(), "https://example.com/reset", `A&B<C>`)

		assert.Contains(t, body, "A&amp;B&lt;C&gt;")
	})

	t.Run("normal_site_name_and_url_unchanged", func(t *testing.T) {
		resetURL := "https://example.com/reset?token=xyz"
		body := svc.buildPasswordResetEmailBodyWithContext(context.Background(), resetURL, "Sub2API")

		assert.Contains(t, body, "Sub2API")
		assert.Contains(t, body, "Reset your password")
		assert.Contains(t, body, resetURL)
		assert.NotContains(t, body, "#667eea")
	})

	t.Run("escapes_ampersand_in_reset_url", func(t *testing.T) {
		resetURL := "https://example.com/reset?a=1&b=2"
		body := svc.buildPasswordResetEmailBodyWithContext(context.Background(), resetURL, "Site")

		assert.NotContains(t, body, `href="https://example.com/reset?a=1&b=2"`)
		assert.Contains(t, body, `href="https://example.com/reset?a=1&amp;b=2"`)
	})

	t.Run("rejects_unsafe_reset_url_scheme", func(t *testing.T) {
		body := svc.buildPasswordResetEmailBodyWithContext(context.Background(), "javascript:alert(1)", "Sub2API")
		assert.NotContains(t, body, "javascript:")
		assert.NotContains(t, body, "<a href")
	})
}

func TestBuildNotifyVerifyEmailBody_BrandedAndSanitized(t *testing.T) {
	t.Run("escapes_site_name_and_code_and_rejects_unsafe_brand_urls", func(t *testing.T) {
		body := buildNotifyVerifyEmailBodyWithBrand(`<script>123</script>`, EmailBrandMeta{
			SiteName:     `</h1><img src=x onerror=alert(1)>Acme`,
			SiteSubtitle: `<b>Sub</b>`,
			SiteLogo:     "data:image/png;base64,abc",
			SiteURL:      "javascript:alert(1)",
		})
		assert.NotContains(t, body, "<script>")
		assert.NotContains(t, body, "<img")
		assert.NotContains(t, body, "data:image")
		assert.NotContains(t, body, "javascript:")
		assert.NotContains(t, body, "#667eea")
		assert.NotContains(t, body, "#764ba2")
		assert.NotContains(t, body, "linear-gradient")
		assert.Contains(t, body, "&lt;script&gt;123&lt;/script&gt;")
		assert.Contains(t, body, "&lt;img src=x onerror=alert(1)&gt;Acme")
		assert.Contains(t, body, "&lt;b&gt;Sub&lt;/b&gt;")
	})

	t.Run("renders_https_logo_and_frontend_url", func(t *testing.T) {
		body := buildNotifyVerifyEmailBodyWithBrand("654321", EmailBrandMeta{
			SiteName: "Sub2API US",
			SiteLogo: "https://cdn.example.com/logo.png",
			SiteURL:  "https://gateway.example.com",
		})
		assert.Contains(t, body, "Sub2API US")
		assert.Contains(t, body, "654321")
		assert.Contains(t, body, `<img src="https://cdn.example.com/logo.png"`)
		assert.Contains(t, body, `href="https://gateway.example.com"`)
	})

	t.Run("sendNotifyVerifyEmail_fallback_sanitizes_subject_and_renders_branded_body", func(t *testing.T) {
		repo := newNotificationEmailMemorySettingRepo()
		smtpServer := startNotificationEmailTestSMTPServer(t)
		assert.NoError(t, repo.SetMultiple(t.Context(), smtpServer.settings()))
		assert.NoError(t, repo.Set(t.Context(), SettingKeySiteName, "Acme\r\nBcc: evil@example.com"))
		assert.NoError(t, repo.Set(t.Context(), SettingKeySiteLogo, "data:image/png;base64,abc"))
		assert.NoError(t, repo.Set(t.Context(), SettingKeyFrontendURL, "https://acme.example.com"))

		emailSvc := NewEmailService(repo, nil)
		userSvc := &UserService{settingRepo: repo}
		err := userSvc.sendNotifyVerifyEmail(t.Context(), emailSvc, 1, "user@example.com", "987654", "en")
		assert.NoError(t, err)
		assert.Equal(t, int64(1), smtpServer.messageCount())

		rawMsg := smtpServer.lastMessage()
		headers, _, _ := strings.Cut(rawMsg, "\r\n\r\n")
		assert.NotContains(t, headers, "\r\nBcc:")
		body := smtpServer.lastMessageBody(t)
		assert.Contains(t, body, "987654")
		assert.Contains(t, body, `href="https://acme.example.com"`)
		assert.NotContains(t, body, "data:image")
		assert.NotContains(t, body, "#667eea")
	})
}
