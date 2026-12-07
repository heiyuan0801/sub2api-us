package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	resend "github.com/resend/resend-go/v3"
)

const (
	resendHTTPTimeout        = 20 * time.Second
	resendMaxIdempotencyLen  = 256
	resendSendingOnlyErrHint = "restricted to only send emails"
)

// ResendConfig holds configuration for sending emails via Resend HTTP API.
type ResendConfig struct {
	APIKey   string
	From     string
	FromName string
	ReplyTo  string
}

type emailIdempotencyContextKey struct{}

// WithEmailIdempotencyKey attaches an optional idempotency key to the context so
// providers that support idempotent sends (such as Resend) can deduplicate retries.
func WithEmailIdempotencyKey(ctx context.Context, key string) context.Context {
	cleaned := normalizeResendIdempotencyKey(key)
	if cleaned == "" {
		return ctx
	}
	return context.WithValue(ctx, emailIdempotencyContextKey{}, cleaned)
}

func emailIdempotencyKeyFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	val, _ := ctx.Value(emailIdempotencyContextKey{}).(string)
	return normalizeResendIdempotencyKey(val)
}

func normalizeResendIdempotencyKey(key string) string {
	cleaned := strings.TrimSpace(sanitizeEmailHeader(key))
	if cleaned == "" {
		return ""
	}
	if len(cleaned) <= resendMaxIdempotencyLen {
		return cleaned
	}
	sum := sha256.Sum256([]byte(cleaned))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// resendEmailSender abstracts the Resend SDK transport so unit tests can mock
// or route requests to httptest.Server without external network access.
type resendEmailSender interface {
	Send(ctx context.Context, config *ResendConfig, params *resend.SendEmailRequest, opts *resend.SendEmailOptions) (*resend.SendEmailResponse, error)
	CheckConnection(ctx context.Context, config *ResendConfig) error
}

type defaultResendEmailSender struct {
	httpClient *http.Client
	baseURL    *url.URL
}

func newDefaultResendEmailSender() *defaultResendEmailSender {
	return &defaultResendEmailSender{
		httpClient: &http.Client{Timeout: resendHTTPTimeout},
	}
}

func (s *defaultResendEmailSender) newClient(apiKey string) *resend.Client {
	httpClient := s.httpClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: resendHTTPTimeout}
	}
	client := resend.NewCustomClient(httpClient, strings.TrimSpace(apiKey))
	if s.baseURL != nil {
		baseCopy := *s.baseURL
		client.BaseURL = &baseCopy
	}
	return client
}

func (s *defaultResendEmailSender) Send(
	ctx context.Context,
	config *ResendConfig,
	params *resend.SendEmailRequest,
	opts *resend.SendEmailOptions,
) (*resend.SendEmailResponse, error) {
	if config == nil || strings.TrimSpace(config.APIKey) == "" {
		return nil, ErrEmailNotConfigured
	}
	if ctx == nil {
		ctx = context.Background()
	}
	client := s.newClient(config.APIKey)
	var (
		resp *resend.SendEmailResponse
		err  error
	)
	if opts != nil && strings.TrimSpace(opts.IdempotencyKey) != "" {
		resp, err = client.Emails.SendWithOptions(ctx, params, opts)
	} else {
		resp, err = client.Emails.SendWithContext(ctx, params)
	}
	if err != nil {
		return nil, redactResendError(err, config.APIKey)
	}
	return resp, nil
}

func (s *defaultResendEmailSender) CheckConnection(ctx context.Context, config *ResendConfig) error {
	if config == nil || strings.TrimSpace(config.APIKey) == "" {
		return ErrEmailNotConfigured
	}
	if ctx == nil {
		ctx = context.Background()
	}
	client := s.newClient(config.APIKey)
	if _, err := client.Domains.ListWithContext(ctx); err != nil {
		// Resend sending-only API keys legitimately return 401 with this message on GET /domains.
		if strings.Contains(strings.ToLower(err.Error()), resendSendingOnlyErrHint) {
			return nil
		}
		return redactResendError(err, config.APIKey)
	}
	return nil
}

func redactResendError(err error, apiKey string) error {
	if err == nil {
		return nil
	}
	key := strings.TrimSpace(apiKey)
	if key == "" || !strings.Contains(err.Error(), key) {
		return err
	}
	return errors.New(strings.ReplaceAll(err.Error(), key, "[REDACTED]"))
}

// NormalizeEmailProvider strictly validates an explicitly provided email provider value.
func NormalizeEmailProvider(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case EmailProviderSMTP:
		return EmailProviderSMTP, nil
	case EmailProviderResend:
		return EmailProviderResend, nil
	default:
		return "", infraerrors.BadRequest("INVALID_EMAIL_PROVIDER", "email_provider must be 'smtp' or 'resend'")
	}
}

func normalizeEmailProviderForSave(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return EmailProviderSMTP, nil
	}
	return NormalizeEmailProvider(raw)
}

func normalizeStoredEmailProvider(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), EmailProviderResend) {
		return EmailProviderResend
	}
	return EmailProviderSMTP
}

func validateResendAPIKey(raw string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", infraerrors.BadRequest("INVALID_RESEND_API_KEY", "resend_api_key must not contain line breaks")
	}
	return strings.TrimSpace(raw), nil
}

// ValidateOptionalEmailAddress validates an optional email address setting field.
func ValidateOptionalEmailAddress(raw, field string) (string, error) {
	return validateOptionalEmailAddress(raw, field)
}

func validateOptionalEmailAddress(raw, field string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", fmt.Sprintf("%s must not contain line breaks", field))
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.ContainsAny(trimmed, " \t<>") {
		return "", infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", fmt.Sprintf("%s must be a valid email address", field))
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr == nil || !strings.EqualFold(addr.Address, trimmed) {
		return "", infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", fmt.Sprintf("%s must be a valid email address", field))
	}
	parts := strings.Split(addr.Address, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" || !strings.Contains(parts[1], ".") || strings.HasPrefix(parts[1], ".") || strings.HasSuffix(parts[1], ".") {
		return "", infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", fmt.Sprintf("%s must be a valid email address", field))
	}
	return trimmed, nil
}

// ValidateOptionalEmailDisplayName validates an optional sender display name field.
func ValidateOptionalEmailDisplayName(raw, field string) (string, error) {
	return validateOptionalEmailDisplayName(raw, field)
}

func validateOptionalEmailDisplayName(raw, field string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", infraerrors.BadRequest("INVALID_EMAIL_DISPLAY_NAME", fmt.Sprintf("%s must not contain line breaks", field))
	}
	return sanitizeDisplayName(raw), nil
}

func sanitizeDisplayName(name string) string {
	clean := sanitizeEmailHeader(name)
	clean = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, clean)
	return strings.TrimSpace(clean)
}

func formatResendFromAddress(fromEmail, fromName string) (string, error) {
	if strings.ContainsAny(fromEmail, "\r\n") {
		return "", errors.New("invalid resend from address: contains a line break")
	}
	cleanedEmail := strings.TrimSpace(fromEmail)
	if cleanedEmail == "" {
		return "", ErrEmailNotConfigured
	}
	parsedFrom, err := mail.ParseAddress(cleanedEmail)
	if err != nil || parsedFrom == nil || strings.TrimSpace(parsedFrom.Address) == "" {
		if err == nil {
			err = errors.New("address is empty")
		}
		return "", fmt.Errorf("invalid resend from address: %w", err)
	}

	displayName := sanitizeDisplayName(fromName)
	if displayName == "" {
		displayName = sanitizeDisplayName(parsedFrom.Name)
	}
	if displayName == "" {
		return parsedFrom.Address, nil
	}
	if strings.ContainsAny(displayName, "<>\"\\,;:@()[]") {
		escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(displayName)
		return fmt.Sprintf(`"%s" <%s>`, escaped, parsedFrom.Address), nil
	}
	return fmt.Sprintf("%s <%s>", displayName, parsedFrom.Address), nil
}

func buildResendEmailRequest(config *ResendConfig, to, subject, body string) (*resend.SendEmailRequest, error) {
	if config == nil {
		return nil, ErrEmailNotConfigured
	}
	apiKey, err := validateResendAPIKey(config.APIKey)
	if err != nil {
		return nil, err
	}
	if apiKey == "" {
		return nil, ErrEmailNotConfigured
	}

	fromHeader, err := formatResendFromAddress(config.From, config.FromName)
	if err != nil {
		return nil, err
	}

	recipientAddress, err := parseSMTPAddress(to, "recipient")
	if err != nil {
		return nil, err
	}

	replyTo, err := validateOptionalEmailAddress(config.ReplyTo, "resend_reply_to")
	if err != nil {
		return nil, err
	}

	return &resend.SendEmailRequest{
		From:    fromHeader,
		To:      []string{recipientAddress.Address},
		Subject: sanitizeEmailHeader(subject),
		Html:    body,
		ReplyTo: replyTo,
	}, nil
}

// GetEmailProvider returns the active email provider ("smtp" or "resend").
// Defaults to "smtp" when unset or unknown for backward compatibility.
func (s *EmailService) GetEmailProvider(ctx context.Context) (string, error) {
	if s == nil || s.settingRepo == nil {
		return EmailProviderSMTP, nil
	}
	settings, err := s.settingRepo.GetMultiple(ctx, []string{SettingKeyEmailProvider})
	if err != nil {
		return EmailProviderSMTP, fmt.Errorf("get email provider: %w", err)
	}
	return normalizeStoredEmailProvider(settings[SettingKeyEmailProvider]), nil
}

// GetSavedResendConfig loads saved Resend settings from storage without requiring
// every field to be populated. Useful for merging partial form overrides during test sends.
func (s *EmailService) GetSavedResendConfig(ctx context.Context) (*ResendConfig, error) {
	if s == nil || s.settingRepo == nil {
		return nil, ErrEmailNotConfigured
	}
	keys := []string{
		SettingKeyResendAPIKey,
		SettingKeyResendFromEmail,
		SettingKeyResendFromName,
		SettingKeyResendReplyTo,
		SettingKeySMTPFrom,
		SettingKeySMTPFromName,
	}

	settings, err := s.settingRepo.GetMultiple(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("get resend settings: %w", err)
	}

	resendFrom := strings.TrimSpace(settings[SettingKeyResendFromEmail])
	fromEmail := firstNonEmpty(resendFrom, settings[SettingKeySMTPFrom])
	fromName := strings.TrimSpace(settings[SettingKeyResendFromName])
	if fromName == "" && resendFrom == "" {
		fromName = strings.TrimSpace(settings[SettingKeySMTPFromName])
	}

	return &ResendConfig{
		APIKey:   strings.TrimSpace(settings[SettingKeyResendAPIKey]),
		From:     fromEmail,
		FromName: fromName,
		ReplyTo:  strings.TrimSpace(settings[SettingKeyResendReplyTo]),
	}, nil
}

// GetResendConfig loads Resend configuration from persisted settings.
// Falls back to smtp_from when resend_from_email is blank.
func (s *EmailService) GetResendConfig(ctx context.Context) (*ResendConfig, error) {
	cfg, err := s.GetSavedResendConfig(ctx)
	if err != nil {
		return nil, err
	}
	if cfg == nil || cfg.APIKey == "" || cfg.From == "" {
		return nil, ErrEmailNotConfigured
	}
	return cfg, nil
}

// CheckConfigured checks whether the currently selected email provider is properly configured.
func (s *EmailService) CheckConfigured(ctx context.Context) error {
	provider, err := s.GetEmailProvider(ctx)
	if err != nil {
		return err
	}
	if provider == EmailProviderResend {
		_, err = s.GetResendConfig(ctx)
		return err
	}
	_, err = s.GetSMTPConfig(ctx)
	return err
}

// IsConfigured reports whether the active email provider (SMTP or Resend) is configured.
func (s *EmailService) IsConfigured(ctx context.Context) bool {
	return s.CheckConfigured(ctx) == nil
}

func (s *EmailService) getResendSender() resendEmailSender {
	if s != nil && s.resendSender != nil {
		return s.resendSender
	}
	return newDefaultResendEmailSender()
}

// SetResendHTTPClientAndBaseURL overrides the Resend HTTP client and API base URL.
// Intended for unit/integration tests pointing the official SDK at an httptest.Server.
func (s *EmailService) SetResendHTTPClientAndBaseURL(httpClient *http.Client, rawBaseURL string) error {
	var parsed *url.URL
	if trimmed := strings.TrimSpace(rawBaseURL); trimmed != "" {
		if !strings.HasSuffix(trimmed, "/") {
			trimmed += "/"
		}
		u, err := url.Parse(trimmed)
		if err != nil {
			return fmt.Errorf("parse resend base url: %w", err)
		}
		parsed = u
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: resendHTTPTimeout}
	}
	s.resendSender = &defaultResendEmailSender{
		httpClient: httpClient,
		baseURL:    parsed,
	}
	return nil
}

// SendEmailWithResendConfig sends an HTML email using explicit Resend configuration
// and returns the Resend email ID on success.
func (s *EmailService) SendEmailWithResendConfig(
	ctx context.Context,
	config *ResendConfig,
	to, subject, body, idempotencyKey string,
) (string, error) {
	req, err := buildResendEmailRequest(config, to, subject, body)
	if err != nil {
		return "", err
	}

	var opts *resend.SendEmailOptions
	if normalizedKey := normalizeResendIdempotencyKey(idempotencyKey); normalizedKey != "" {
		opts = &resend.SendEmailOptions{IdempotencyKey: normalizedKey}
	}

	resp, err := s.getResendSender().Send(ctx, config, req, opts)
	if err != nil {
		return "", fmt.Errorf("resend send email: %w", err)
	}
	if resp == nil {
		return "", nil
	}
	return strings.TrimSpace(resp.Id), nil
}

// TestResendConnectionWithConfig validates the Resend API key (and optional addresses)
// by performing a lightweight read-only Resend API check.
func (s *EmailService) TestResendConnectionWithConfig(ctx context.Context, config *ResendConfig) error {
	if config == nil {
		return ErrEmailNotConfigured
	}
	apiKey, err := validateResendAPIKey(config.APIKey)
	if err != nil {
		return err
	}
	if apiKey == "" {
		return ErrEmailNotConfigured
	}
	if strings.TrimSpace(config.From) != "" {
		if _, err := formatResendFromAddress(config.From, config.FromName); err != nil {
			return err
		}
	}
	if _, err := validateOptionalEmailDisplayName(config.FromName, "resend_from_name"); err != nil {
		return err
	}
	if _, err := validateOptionalEmailAddress(config.ReplyTo, "resend_reply_to"); err != nil {
		return err
	}
	if err := s.getResendSender().CheckConnection(ctx, config); err != nil {
		return fmt.Errorf("resend connection failed: %w", err)
	}
	return nil
}
