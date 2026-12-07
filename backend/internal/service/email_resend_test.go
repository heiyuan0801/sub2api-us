//go:build unit

package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type resendSettingRepoStub struct {
	values map[string]string
}

func (r *resendSettingRepoStub) Get(_ context.Context, key string) (*Setting, error) {
	val, ok := r.values[key]
	if !ok {
		return nil, ErrSettingNotFound
	}
	return &Setting{Key: key, Value: val}, nil
}

func (r *resendSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	val, ok := r.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return val, nil
}

func (r *resendSettingRepoStub) Set(_ context.Context, key, value string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	r.values[key] = value
	return nil
}

func (r *resendSettingRepoStub) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	out := make(map[string]string, len(keys))
	for _, key := range keys {
		if val, ok := r.values[key]; ok {
			out[key] = val
		}
	}
	return out, nil
}

func (r *resendSettingRepoStub) SetMultiple(_ context.Context, settings map[string]string) error {
	if r.values == nil {
		r.values = map[string]string{}
	}
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}

func (r *resendSettingRepoStub) GetAll(_ context.Context) (map[string]string, error) {
	out := make(map[string]string, len(r.values))
	for k, v := range r.values {
		out[k] = v
	}
	return out, nil
}

func (r *resendSettingRepoStub) Delete(_ context.Context, key string) error {
	delete(r.values, key)
	return nil
}

func TestEmailService_SendEmail_ResendSuccessAndHeaders(t *testing.T) {
	var (
		gotMethod         string
		gotPath           string
		gotAuth           string
		gotIdempotencyKey string
		gotBody           map[string]any
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotBody))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"re_msg_abc123"}`))
	}))
	defer srv.Close()

	repo := &resendSettingRepoStub{
		values: map[string]string{
			SettingKeyEmailProvider:   EmailProviderResend,
			SettingKeyResendAPIKey:    "re_unit_test_secret_token",
			SettingKeyResendFromEmail: "noreply@mail.example.com",
			SettingKeyResendFromName:  "Sub2API US",
			SettingKeyResendReplyTo:   "support@example.com",
		},
	}
	emailSvc := NewEmailService(repo, nil)
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	ctx := WithEmailIdempotencyKey(context.Background(), "notify:invoice:42")
	err := emailSvc.SendEmail(ctx, "alice@example.com", "Welcome\r\nBcc: evil@example.com", "<p>Hello!</p>")
	require.NoError(t, err)

	require.Equal(t, http.MethodPost, gotMethod)
	require.Equal(t, "/emails", gotPath)
	require.Equal(t, "Bearer re_unit_test_secret_token", gotAuth)
	require.Equal(t, "notify:invoice:42", gotIdempotencyKey)
	require.Equal(t, "Sub2API US <noreply@mail.example.com>", gotBody["from"])
	require.Equal(t, []any{"alice@example.com"}, gotBody["to"])
	require.Equal(t, "WelcomeBcc: evil@example.com", gotBody["subject"])
	require.Equal(t, "<p>Hello!</p>", gotBody["html"])
	require.Equal(t, "support@example.com", gotBody["reply_to"])
}

func TestEmailService_SendEmail_ResendSandboxFromFallbackAndLongIdempotencyKey(t *testing.T) {
	var (
		gotIdempotencyKey string
		gotBody           map[string]any
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotBody))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"re_sandbox_001"}`))
	}))
	defer srv.Close()

	repo := &resendSettingRepoStub{
		values: map[string]string{
			SettingKeyEmailProvider: EmailProviderResend,
			SettingKeyResendAPIKey:  "re_unit_test_sandbox",
			SettingKeySMTPFrom:      "onboarding@resend.dev",
		},
	}
	emailSvc := NewEmailService(repo, nil)
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	longKey := strings.Repeat("k", 300)
	err := emailSvc.SendEmail(WithEmailIdempotencyKey(context.Background(), longKey), "dev@example.com", "Test", "<p>Hi</p>")
	require.NoError(t, err)

	require.Equal(t, "onboarding@resend.dev", gotBody["from"])
	_, hasReplyTo := gotBody["reply_to"]
	require.False(t, hasReplyTo)
	require.True(t, strings.HasPrefix(gotIdempotencyKey, "sha256:"))
	require.LessOrEqual(t, len(gotIdempotencyKey), resendMaxIdempotencyLen)
}

func TestEmailService_SendEmailWithResendConfig_ErrorAndSecretRedaction(t *testing.T) {
	secret := "re_super_secret_should_never_leak"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"statusCode":422,"name":"validation_error","message":"The domain is not verified for key ` + secret + `"}`))
	}))
	defer srv.Close()

	emailSvc := NewEmailService(nil, nil)
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))

	emailID, err := emailSvc.SendEmailWithResendConfig(context.Background(), &ResendConfig{
		APIKey: secret,
		From:   "noreply@unverified.example.com",
	}, "user@example.com", "Subj", "<p>Body</p>", "")

	require.Empty(t, emailID)
	require.Error(t, err)
	require.Contains(t, err.Error(), "not verified")
	require.NotContains(t, err.Error(), secret)
	require.Contains(t, err.Error(), "[REDACTED]")
}

func TestFormatResendFromAddress(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		fromName string
		want     string
		wantErr  bool
	}{
		{
			name: "email only sandbox",
			from: "onboarding@resend.dev",
			want: "onboarding@resend.dev",
		},
		{
			name:     "display name and email",
			from:     "noreply@mail.example.com",
			fromName: "Sub2API",
			want:     "Sub2API <noreply@mail.example.com>",
		},
		{
			name:     "special chars in display name are quoted",
			from:     "noreply@mail.example.com",
			fromName: `Acme, "Cloud" Inc.`,
			want:     `"Acme, \"Cloud\" Inc." <noreply@mail.example.com>`,
		},
		{
			name:     "strips CRLF from display name",
			from:     "noreply@mail.example.com",
			fromName: "Sub2API\r\nBcc: attacker@example.com",
			want:     `"Sub2APIBcc: attacker@example.com" <noreply@mail.example.com>`,
		},
		{
			name:    "rejects CRLF in email",
			from:    "noreply@example.com\r\nBcc: x@y.com",
			wantErr: true,
		},
		{
			name:    "rejects empty email",
			from:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := formatResendFromAddress(tt.from, tt.fromName)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.NotContains(t, got, "\r")
			require.NotContains(t, got, "\n")
		})
	}
}

func TestEmailService_IsConfigured_SMTPAndResend(t *testing.T) {
	ctx := context.Background()

	t.Run("default provider uses SMTP", func(t *testing.T) {
		unconfigured := NewEmailService(&resendSettingRepoStub{values: map[string]string{}}, nil)
		require.False(t, unconfigured.IsConfigured(ctx))
		require.ErrorIs(t, unconfigured.CheckConfigured(ctx), ErrEmailNotConfigured)

		configured := NewEmailService(&resendSettingRepoStub{values: map[string]string{
			SettingKeySMTPHost: "smtp.example.com",
		}}, nil)
		require.True(t, configured.IsConfigured(ctx))
		require.NoError(t, configured.CheckConfigured(ctx))
	})

	t.Run("resend provider checks api key and from email with smtp_from fallback", func(t *testing.T) {
		missingKey := NewEmailService(&resendSettingRepoStub{values: map[string]string{
			SettingKeyEmailProvider:   EmailProviderResend,
			SettingKeyResendFromEmail: "onboarding@resend.dev",
		}}, nil)
		require.False(t, missingKey.IsConfigured(ctx))

		missingFrom := NewEmailService(&resendSettingRepoStub{values: map[string]string{
			SettingKeyEmailProvider: EmailProviderResend,
			SettingKeyResendAPIKey:  "re_unit_key",
		}}, nil)
		require.False(t, missingFrom.IsConfigured(ctx))

		withResendFrom := NewEmailService(&resendSettingRepoStub{values: map[string]string{
			SettingKeyEmailProvider:   EmailProviderResend,
			SettingKeyResendAPIKey:    "re_unit_key",
			SettingKeyResendFromEmail: "onboarding@resend.dev",
		}}, nil)
		require.True(t, withResendFrom.IsConfigured(ctx))

		withSMTPFromFallback := NewEmailService(&resendSettingRepoStub{values: map[string]string{
			SettingKeyEmailProvider: EmailProviderResend,
			SettingKeyResendAPIKey:  "re_unit_key",
			SettingKeySMTPFrom:      "noreply@example.com",
		}}, nil)
		require.True(t, withSMTPFromFallback.IsConfigured(ctx))
	})
}

func TestEmailService_TestResendConnectionWithConfig(t *testing.T) {
	ctx := context.Background()

	t.Run("full access key succeeds on 200 domains response", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodGet, r.Method)
			require.Equal(t, "/domains", r.URL.Path)
			require.Equal(t, "Bearer re_full_access", r.Header.Get("Authorization"))
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[]}`))
		}))
		defer srv.Close()

		svc := NewEmailService(nil, nil)
		require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))
		require.NoError(t, svc.TestResendConnectionWithConfig(ctx, &ResendConfig{
			APIKey: "re_full_access",
			From:   "noreply@example.com",
		}))
	})

	t.Run("sending-only key succeeds when Resend reports sending restriction", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"restricted_api_key","message":"This API key is restricted to only send emails"}`))
		}))
		defer srv.Close()

		svc := NewEmailService(nil, nil)
		require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))
		require.NoError(t, svc.TestResendConnectionWithConfig(ctx, &ResendConfig{
			APIKey: "re_send_only",
		}))
	})

	t.Run("invalid key fails clearly", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"statusCode":401,"name":"validation_error","message":"API key is invalid"}`))
		}))
		defer srv.Close()

		svc := NewEmailService(nil, nil)
		require.NoError(t, svc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))
		err := svc.TestResendConnectionWithConfig(ctx, &ResendConfig{
			APIKey: "re_invalid_key",
		})
		require.Error(t, err)
		require.Contains(t, err.Error(), "API key is invalid")
	})
}

func TestEmailService_SendEmail_DefaultProviderUsesSMTP(t *testing.T) {
	srv, port := startFakeSMTPServer(t, false, false)
	repo := &resendSettingRepoStub{
		values: map[string]string{
			SettingKeySMTPHost:     "127.0.0.1",
			SettingKeySMTPPort:     strconv.Itoa(port),
			SettingKeySMTPUsername: "user",
			SettingKeySMTPPassword: "pass",
			SettingKeySMTPFrom:     "noreply@example.com",
			SettingKeySMTPFromName: "Test",
			SettingKeySMTPUseTLS:   "false",
		},
	}

	emailSvc := NewEmailService(repo, nil)
	require.NoError(t, emailSvc.SendEmail(context.Background(), "rcpt@example.com", "SMTP Subject", "<p>SMTP</p>"))
	require.True(t, srv.sawCommand("DATA"))
}

func TestSubscriptionExpiryService_RecognizesResendConfigured(t *testing.T) {
	settingRepo := &subscriptionExpirySettingRepoStub{
		values: map[string]string{
			SettingKeyEmailProvider:   EmailProviderResend,
			SettingKeyResendAPIKey:    "re_sub_expiry_key",
			SettingKeyResendFromEmail: "noreply@mail.example.com",
		},
	}
	emailService := NewEmailService(settingRepo, nil)
	svc := NewSubscriptionExpiryService(&subscriptionExpiryRepoStub{}, time.Minute)
	svc.SetSettingRepository(settingRepo)
	svc.SetNotificationEmailService(NewNotificationEmailService(settingRepo, emailService))

	require.True(t, svc.smtpConfigured(context.Background()))
}

func TestNotificationEmailService_SendRoutesThroughResendWithIdempotencyKey(t *testing.T) {
	var (
		gotIdempotencyKey string
		gotBody           map[string]any
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		raw, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(raw, &gotBody))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"re_notif_1"}`))
	}))
	defer srv.Close()

	repo := &resendSettingRepoStub{
		values: map[string]string{
			SettingKeyEmailProvider:   EmailProviderResend,
			SettingKeyResendAPIKey:    "re_notif_key",
			SettingKeyResendFromEmail: "noreply@mail.example.com",
			SettingKeySiteName:        "Sub2API",
		},
	}
	emailSvc := NewEmailService(repo, nil)
	require.NoError(t, emailSvc.SetResendHTTPClientAndBaseURL(srv.Client(), srv.URL))
	notifSvc := NewNotificationEmailService(repo, emailSvc)

	err := notifSvc.Send(context.Background(), NotificationEmailSendInput{
		Event:          NotificationEmailEventSubscriptionExpiryReminder,
		Locale:         "en",
		RecipientEmail: "member@example.com",
		RecipientName:  "Member",
		SourceType:     "user_subscription",
		SourceID:       "99",
		ReminderKey:    "3d",
		Variables: map[string]string{
			"subscription_group": "Pro",
			"expiry_time":        "2026-12-10 00:00",
			"days_remaining":     "3",
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, gotIdempotencyKey)
	require.Equal(t, "noreply@mail.example.com", gotBody["from"])
	require.Equal(t, []any{"member@example.com"}, gotBody["to"])
}

func TestSettingService_ResendSettingsPersistenceAndPublicIsolation(t *testing.T) {
	repo := &resendSettingRepoStub{values: map[string]string{}}
	svc := NewSettingService(repo, &config.Config{Default: config.DefaultConfig{UserConcurrency: 5}})
	ctx := context.Background()

	// Update with Resend configuration (including dedicated broadcast sender settings)
	err := svc.UpdateSettings(ctx, &SystemSettings{
		EmailProvider:            EmailProviderResend,
		ResendAPIKey:             "re_secret_persist_123",
		ResendFromEmail:          "onboarding@resend.dev",
		ResendFromName:           "Sub2API Mail",
		ResendReplyTo:            "help@example.com",
		ResendBroadcastFromEmail: "news@news.example.com",
		ResendBroadcastFromName:  "Sub2API\x00 News",
		ResendBroadcastReplyTo:   "newsletter-reply@example.com",
	})
	require.NoError(t, err)

	all, err := svc.GetAllSettings(ctx)
	require.NoError(t, err)
	require.Equal(t, EmailProviderResend, all.EmailProvider)
	require.True(t, all.ResendAPIKeyConfigured)
	require.Equal(t, "re_secret_persist_123", all.ResendAPIKey)
	require.Equal(t, "onboarding@resend.dev", all.ResendFromEmail)
	require.Equal(t, "Sub2API Mail", all.ResendFromName)
	require.Equal(t, "help@example.com", all.ResendReplyTo)
	require.Equal(t, "news@news.example.com", all.ResendBroadcastFromEmail)
	require.Equal(t, "Sub2API News", all.ResendBroadcastFromName)
	require.Equal(t, "newsletter-reply@example.com", all.ResendBroadcastReplyTo)

	// Blank resend_api_key preserves stored secret
	err = svc.UpdateSettings(ctx, &SystemSettings{
		EmailProvider:   EmailProviderResend,
		ResendAPIKey:    "",
		ResendFromEmail: "noreply@mail.example.com",
	})
	require.NoError(t, err)
	require.Equal(t, "re_secret_persist_123", repo.values[SettingKeyResendAPIKey])

	// Explicit clear removes stored secret
	err = svc.UpdateSettings(ctx, &SystemSettings{
		EmailProvider:     EmailProviderResend,
		ClearResendAPIKey: true,
	})
	require.NoError(t, err)
	require.Equal(t, "", repo.values[SettingKeyResendAPIKey])
	all, err = svc.GetAllSettings(ctx)
	require.NoError(t, err)
	require.False(t, all.ResendAPIKeyConfigured)

	// Invalid email_provider and invalid emails are rejected
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{EmailProvider: "mailgun"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendFromEmail: "not-an-email"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendReplyTo: "bad@localhost"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendFromName: "Bad\r\nHeader"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendBroadcastFromEmail: "not-an-email"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendBroadcastReplyTo: "bad@localhost"}))
	require.Error(t, svc.UpdateSettings(ctx, &SystemSettings{ResendBroadcastFromName: "Bad\r\nBroadcast"}))

	// Public settings never leak resend_api_key or any resend fields
	repo.values[SettingKeyResendAPIKey] = "re_must_not_appear_in_public"
	repo.values[SettingKeyResendBroadcastFromEmail] = "news@news.example.com"
	repo.values[SettingKeyResendBroadcastFromName] = "Sub2API News"
	repo.values[SettingKeyResendBroadcastReplyTo] = "reply@news.example.com"
	pub, err := svc.GetPublicSettings(ctx)
	require.NoError(t, err)
	pubJSON, err := json.Marshal(pub)
	require.NoError(t, err)
	require.NotContains(t, string(pubJSON), "re_must_not_appear_in_public")
	require.NotContains(t, string(pubJSON), "news@news.example.com")
	require.NotContains(t, string(pubJSON), "resend")
}
