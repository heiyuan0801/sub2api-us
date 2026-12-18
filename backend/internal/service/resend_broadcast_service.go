package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	stdhtml "html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	resend "github.com/resend/resend-go/v3"
)

const (
	// BroadcastAudienceAllActive selects all active users with valid emails.
	BroadcastAudienceAllActive = "all_active"
	// BroadcastAudiencePositiveBalance selects active users with balance > 0.
	BroadcastAudiencePositiveBalance = "positive_balance"
	// BroadcastAudienceGroup selects active users belonging to a specific group (allowed_groups or active subscriptions).
	BroadcastAudienceGroup = "group"
	// BroadcastAudienceRecentActive selects active users created/updated/active within N days.
	BroadcastAudienceRecentActive = "recent_active"

	// ResendFreeTierContactLimit is Resend's default free tier contact quota.
	ResendFreeTierContactLimit = 1000
	// DefaultBroadcastSyncLimit is the default per-sync safety cap.
	DefaultBroadcastSyncLimit = 1000
	// MaxBroadcastSyncLimit is the maximum per-sync safety cap.
	MaxBroadcastSyncLimit = 5000

	// ResendUnsubscribeURLToken is Resend's mandatory broadcast unsubscribe merge tag.
	ResendUnsubscribeURLToken = "{{{RESEND_UNSUBSCRIBE_URL}}}"

	broadcastDefaultRecentDays     = 30
	broadcastMinRecentDays         = 1
	broadcastMaxRecentDays         = 365
	broadcastMaxPreviewSamples     = 5
	broadcastMaxSyncErrors         = 10
	broadcastDefaultPaceInterval   = 550 * time.Millisecond
	broadcastDefaultMax429Retries  = 3
	broadcastMaxRetryWait          = 10 * time.Second
	broadcastListPageSize          = 100
	broadcastMaxResendListPages    = 50
	broadcastDBUserPageSize        = 500
	broadcastMaxSegmentNameLen     = 120
	broadcastMaxFirstNameRunes     = 64
	broadcastMaxAsyncSyncDuration  = 2 * time.Hour
	broadcastMaxRetainedSyncJobs   = 20
	broadcastComplianceFooterHTML  = `<hr style="border:none;border-top:1px solid #e5e7eb;margin:24px 0 12px;" /><p style="font-size:12px;color:#6b7280;text-align:center;margin:0;">You received this email because you have an account with us. <a href="{{{RESEND_UNSUBSCRIBE_URL}}}" style="color:#6b7280;text-decoration:underline;">Unsubscribe</a></p>`
	broadcastComplianceFooterPlain = "\n\nUnsubscribe: " + ResendUnsubscribeURLToken

	// SyncJobStatusRunning indicates an async contact sync job is executing in the background.
	SyncJobStatusRunning = "running"
	// SyncJobStatusCompleted indicates an async contact sync job finished cleanly.
	SyncJobStatusCompleted = "completed"
	// SyncJobStatusFailed indicates an async contact sync job terminated with an unrecoverable error.
	SyncJobStatusFailed = "failed"
	// SyncJobStatusCancelled indicates an async contact sync job was cancelled by an admin.
	SyncJobStatusCancelled = "cancelled"
)

var (
	// ErrResendFullAccessKeyRequired indicates the saved Resend API key is sending-only
	// and cannot access Segments, Contacts, or Broadcasts endpoints.
	ErrResendFullAccessKeyRequired = infraerrors.Forbidden(
		"RESEND_FULL_ACCESS_KEY_REQUIRED",
		"Resend Broadcasts, Segments, and Contacts require a Full Access API key. Update your Resend API key in Email Settings.",
	)
	// ErrResendBroadcastNotConfigured indicates Resend API key or broadcast sender is missing.
	ErrResendBroadcastNotConfigured = infraerrors.BadRequest(
		"RESEND_NOT_CONFIGURED",
		"Resend API key is not configured",
	)
	// ErrResendRateLimited indicates Resend rate limiting persisted across retries.
	ErrResendRateLimited = infraerrors.TooManyRequests(
		"RESEND_RATE_LIMITED",
		"Resend API rate limit exceeded; please retry shortly",
	)

	firstNameFallbackPattern = regexp.MustCompile(`(?i)\{\{\{\s*(?:contact\.)?FIRST_NAME\s*\|\s*([^}]+?)\s*\}\}\}`)
	firstNameBarePattern     = regexp.MustCompile(`(?i)\{\{\{\s*(?:contact\.)?FIRST_NAME\s*\}\}\}`)
	bodyCloseTagPattern      = regexp.MustCompile(`(?i)</body>`)
	bodyOpenTagPattern       = regexp.MustCompile(`(?i)<body\b[^>]*>`)
)

// BroadcastConfigStatus describes Resend Broadcasts readiness and resolved sender isolation settings.
type BroadcastConfigStatus struct {
	ResendConfigured            bool   `json:"resend_configured"`
	EmailProvider               string `json:"email_provider"`
	BroadcastFromEmail          string `json:"broadcast_from_email"`
	BroadcastFromName           string `json:"broadcast_from_name"`
	BroadcastReplyTo            string `json:"broadcast_reply_to"`
	UsingDedicatedBroadcastFrom bool   `json:"using_dedicated_broadcast_from"`
	TransactionalFromEmail      string `json:"transactional_from_email"`
	MarketingUnsubscribedCount  int64  `json:"marketing_unsubscribed_count"`
}

// BroadcastSegment represents a Resend Segment.
type BroadcastSegment struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// BroadcastSegmentList is a list of Resend Segments.
type BroadcastSegmentList struct {
	Items   []BroadcastSegment `json:"items"`
	HasMore bool               `json:"has_more"`
}

// DeleteSegmentResult represents segment deletion confirmation.
type DeleteSegmentResult struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// SyncContactsPreviewRequest configures a dry-run preview of matching Sub2API customers.
type SyncContactsPreviewRequest struct {
	AudienceFilter string `json:"audience_filter"`
	GroupID        int64  `json:"group_id"`
	Days           int    `json:"days"`
}

// SyncContactsPreviewResult summarizes customers matching the filter.
type SyncContactsPreviewResult struct {
	TotalMatched    int      `json:"total_matched"`
	SampleEmails    []string `json:"sample_emails"`
	FreeTierLimit   int      `json:"free_tier_limit"`
	ExceedsFreeTier bool     `json:"exceeds_free_tier"`
}

// SyncContactsRequest configures syncing matching Sub2API customers to a Resend Segment.
type SyncContactsRequest struct {
	SegmentID         string `json:"segment_id"`
	CreateSegmentName string `json:"create_segment_name"`
	AudienceFilter    string `json:"audience_filter"`
	GroupID           int64  `json:"group_id"`
	Days              int    `json:"days"`
	Limit             int    `json:"limit"`
}

// SyncContactsResult summarizes a contact sync run.
type SyncContactsResult struct {
	SegmentID             string   `json:"segment_id"`
	SegmentName           string   `json:"segment_name"`
	TotalMatched          int      `json:"total_matched"`
	Created               int      `json:"created"`
	LinkedExisting        int      `json:"linked_existing"`
	PreservedUnsubscribed int      `json:"preserved_unsubscribed"`
	SkippedInvalid        int      `json:"skipped_invalid"`
	Failed                int      `json:"failed"`
	Errors                []string `json:"errors"`
}

// SyncContactsJob tracks an asynchronous background contact sync run and live progress.
type SyncContactsJob struct {
	JobID                 string   `json:"job_id"`
	Status                string   `json:"status"`
	SegmentID             string   `json:"segment_id"`
	SegmentName           string   `json:"segment_name"`
	AudienceFilter        string   `json:"audience_filter"`
	TotalMatched          int      `json:"total_matched"`
	Processed             int      `json:"processed"`
	Created               int      `json:"created"`
	LinkedExisting        int      `json:"linked_existing"`
	PreservedUnsubscribed int      `json:"preserved_unsubscribed"`
	SkippedInvalid        int      `json:"skipped_invalid"`
	Failed                int      `json:"failed"`
	Errors                []string `json:"errors"`
	ErrorMessage          string   `json:"error_message,omitempty"`
	ErrorReason           string   `json:"error_reason,omitempty"`
	StartedAt             string   `json:"started_at"`
	FinishedAt            string   `json:"finished_at,omitempty"`
}

type syncContactsJobEntry struct {
	snapshot SyncContactsJob
	cancel   context.CancelFunc
}

// BroadcastItem represents a Resend Broadcast returned by list/get/create.
type BroadcastItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	SegmentID   string   `json:"segment_id"`
	From        string   `json:"from"`
	Subject     string   `json:"subject"`
	ReplyTo     []string `json:"reply_to"`
	PreviewText string   `json:"preview_text"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
	ScheduledAt string   `json:"scheduled_at"`
	SentAt      string   `json:"sent_at"`
	HTML        string   `json:"html"`
	Text        string   `json:"text"`
}

// BroadcastList is a list of Resend Broadcasts.
type BroadcastList struct {
	Items   []BroadcastItem `json:"items"`
	HasMore bool            `json:"has_more"`
}

// CreateBroadcastInput holds parameters for creating (and optionally sending/scheduling) a broadcast.
type CreateBroadcastInput struct {
	Name        string `json:"name"`
	SegmentID   string `json:"segment_id"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	HTML        string `json:"html"`
	Text        string `json:"text"`
	FromEmail   string `json:"from_email"`
	FromName    string `json:"from_name"`
	ReplyTo     string `json:"reply_to"`
	SendNow     bool   `json:"send_now"`
	ScheduledAt string `json:"scheduled_at"`
}

// SendBroadcastResult summarizes sending or scheduling an existing draft broadcast.
type SendBroadcastResult struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	ScheduledAt string `json:"scheduled_at"`
}

// DeleteBroadcastResult summarizes broadcast deletion.
type DeleteBroadcastResult struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// BroadcastTestSendInput holds parameters for sending a single preview email.
type BroadcastTestSendInput struct {
	ToEmail     string `json:"to_email"`
	Subject     string `json:"subject"`
	PreviewText string `json:"preview_text"`
	HTML        string `json:"html"`
	Text        string `json:"text"`
	FromEmail   string `json:"from_email"`
	FromName    string `json:"from_name"`
	ReplyTo     string `json:"reply_to"`
}

// BroadcastTestSendResult summarizes a preview email send.
type BroadcastTestSendResult struct {
	EmailID string `json:"email_id"`
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
}

// ResendBroadcastService manages Resend Segments, Contacts synchronization, and Broadcasts.
type ResendBroadcastService struct {
	settingRepo         SettingRepository
	userRepo            UserRepository
	userSubRepo         UserSubscriptionRepository
	unsubscribeRepo     MarketingUnsubscribeRepository
	httpClient          *http.Client
	baseURL             *url.URL
	sleepFn             func(ctx context.Context, d time.Duration) error
	minInterval         time.Duration
	maxRetries          int
	nowFn               func() time.Time
	syncMu              sync.RWMutex
	syncJobs            map[string]*syncContactsJobEntry
	syncJobOrder        []string
	activeSyncJobID     string
	latestSyncJobID     string
	batchMu             sync.RWMutex
	batchJobs           map[string]*directBatchJobEntry
	batchJobOrder       []string
	activeBatchJobID    string
	latestBatchJobID    string
	fallbackUnsubSecret string
}

// NewResendBroadcastService creates a ResendBroadcastService with safe production defaults.
func NewResendBroadcastService(
	settingRepo SettingRepository,
	userRepo UserRepository,
	userSubRepo UserSubscriptionRepository,
) *ResendBroadcastService {
	return &ResendBroadcastService{
		settingRepo: settingRepo,
		userRepo:    userRepo,
		userSubRepo: userSubRepo,
		httpClient:  &http.Client{Timeout: resendHTTPTimeout},
		sleepFn:     defaultContextSleep,
		minInterval: broadcastDefaultPaceInterval,
		maxRetries:  broadcastDefaultMax429Retries,
		nowFn:       time.Now,
	}
}

// SetResendHTTPClientAndBaseURL overrides the Resend HTTP client and base URL for unit/integration tests.
func (s *ResendBroadcastService) SetResendHTTPClientAndBaseURL(httpClient *http.Client, rawBaseURL string) error {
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
	s.httpClient = httpClient
	s.baseURL = parsed
	return nil
}

// SetRateControlForTesting overrides pacing delay, sleep hook, retry count, and clock in tests.
func (s *ResendBroadcastService) SetRateControlForTesting(
	minInterval time.Duration,
	maxRetries int,
	sleepFn func(ctx context.Context, d time.Duration) error,
	nowFn func() time.Time,
) {
	s.minInterval = minInterval
	if maxRetries >= 0 {
		s.maxRetries = maxRetries
	}
	if sleepFn != nil {
		s.sleepFn = sleepFn
	}
	if nowFn != nil {
		s.nowFn = nowFn
	}
}

func defaultContextSleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (s *ResendBroadcastService) sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	if s.sleepFn != nil {
		return s.sleepFn(ctx, d)
	}
	return defaultContextSleep(ctx, d)
}

func (s *ResendBroadcastService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

type statusCapturingTransport struct {
	base       http.RoundTripper
	lastStatus *atomic.Int32
}

func (t *statusCapturingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if resp != nil && t.lastStatus != nil {
		t.lastStatus.Store(int32(resp.StatusCode))
	}
	return resp, err
}

type broadcastSenderSettings struct {
	APIKey                      string
	EmailProvider               string
	TransactionalFromEmail      string
	DedicatedBroadcastFrom      string
	BroadcastFromEmail          string
	BroadcastFromName           string
	BroadcastReplyTo            string
	UsingDedicatedBroadcastFrom bool
	PublicBaseURL               string
}

func (s *ResendBroadcastService) loadSettings(ctx context.Context) (*broadcastSenderSettings, error) {
	if s == nil || s.settingRepo == nil {
		return nil, ErrResendBroadcastNotConfigured
	}
	keys := []string{
		SettingKeyEmailProvider,
		SettingKeyResendAPIKey,
		SettingKeyResendFromEmail,
		SettingKeyResendFromName,
		SettingKeyResendReplyTo,
		SettingKeyResendBroadcastFromEmail,
		SettingKeyResendBroadcastFromName,
		SettingKeyResendBroadcastReplyTo,
		SettingKeySMTPFrom,
		SettingKeySMTPFromName,
		SettingKeySiteName,
		SettingKeyFrontendURL,
		SettingKeyAPIBaseURL,
	}
	values, err := s.settingRepo.GetMultiple(ctx, keys)
	if err != nil {
		return nil, fmt.Errorf("load resend broadcast settings: %w", err)
	}

	transactionalFrom := firstNonEmpty(values[SettingKeyResendFromEmail], values[SettingKeySMTPFrom])
	dedicatedBroadcastFrom := strings.TrimSpace(values[SettingKeyResendBroadcastFromEmail])
	broadcastFromEmail := firstNonEmpty(dedicatedBroadcastFrom, transactionalFrom)
	broadcastFromName := sanitizeDisplayName(firstNonEmpty(
		values[SettingKeyResendBroadcastFromName],
		values[SettingKeyResendFromName],
		values[SettingKeySiteName],
	))
	broadcastReplyTo := firstNonEmpty(
		values[SettingKeyResendBroadcastReplyTo],
		values[SettingKeyResendReplyTo],
	)
	publicBaseURL := strings.TrimRight(firstNonEmpty(values[SettingKeyFrontendURL], values[SettingKeyAPIBaseURL]), "/")

	return &broadcastSenderSettings{
		APIKey:                      strings.TrimSpace(values[SettingKeyResendAPIKey]),
		EmailProvider:               normalizeStoredEmailProvider(values[SettingKeyEmailProvider]),
		TransactionalFromEmail:      transactionalFrom,
		DedicatedBroadcastFrom:      dedicatedBroadcastFrom,
		BroadcastFromEmail:          broadcastFromEmail,
		BroadcastFromName:           broadcastFromName,
		BroadcastReplyTo:            broadcastReplyTo,
		UsingDedicatedBroadcastFrom: dedicatedBroadcastFrom != "" && !strings.EqualFold(dedicatedBroadcastFrom, transactionalFrom),
		PublicBaseURL:               publicBaseURL,
	}, nil
}

func (s *ResendBroadcastService) newClient(apiKey string) (*resend.Client, *atomic.Int32) {
	lastStatus := &atomic.Int32{}
	baseClient := s.httpClient
	if baseClient == nil {
		baseClient = &http.Client{Timeout: resendHTTPTimeout}
	}
	clientCopy := *baseClient
	clientCopy.Transport = &statusCapturingTransport{
		base:       baseClient.Transport,
		lastStatus: lastStatus,
	}
	client := resend.NewCustomClient(&clientCopy, strings.TrimSpace(apiKey))
	if s.baseURL != nil {
		baseCopy := *s.baseURL
		client.BaseURL = &baseCopy
	}
	return client, lastStatus
}

func (s *ResendBroadcastService) requireClient(ctx context.Context) (*resend.Client, *atomic.Int32, *broadcastSenderSettings, error) {
	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	apiKey, err := validateResendAPIKey(cfg.APIKey)
	if err != nil {
		return nil, nil, nil, err
	}
	if apiKey == "" {
		return nil, nil, nil, ErrResendBroadcastNotConfigured
	}
	client, lastStatus := s.newClient(apiKey)
	return client, lastStatus, cfg, nil
}

func redactBroadcastErrorText(raw, apiKey string) string {
	cleaned := raw
	if key := strings.TrimSpace(apiKey); key != "" {
		cleaned = strings.ReplaceAll(cleaned, key, "[REDACTED]")
	}
	return cleaned
}

func isResendFullAccessKeyError(statusCode int, errMsg string) bool {
	lower := strings.ToLower(errMsg)
	if strings.Contains(lower, resendSendingOnlyErrHint) ||
		strings.Contains(lower, "only send emails") ||
		strings.Contains(lower, "full access") ||
		strings.Contains(lower, "insufficient permission") ||
		strings.Contains(lower, "restricted api key") {
		return true
	}
	if statusCode == http.StatusForbidden {
		return true
	}
	return false
}

func mapResendBroadcastError(err error, statusCode int, apiKey string) error {
	if err == nil {
		return nil
	}
	var appErr *infraerrors.ApplicationError
	if errors.As(err, &appErr) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	var rateErr *resend.RateLimitError
	if errors.As(err, &rateErr) || errors.Is(err, resend.ErrRateLimit) {
		return ErrResendRateLimited
	}

	safeMsg := redactBroadcastErrorText(err.Error(), apiKey)
	if isResendFullAccessKeyError(statusCode, safeMsg) {
		return ErrResendFullAccessKeyRequired
	}

	cleanDisplay := strings.TrimSpace(strings.TrimPrefix(safeMsg, "[ERROR]:"))
	if cleanDisplay == "" {
		cleanDisplay = "Resend API request failed"
	}

	switch statusCode {
	case http.StatusUnauthorized:
		// Never forward upstream Resend 401 as HTTP 401 (which triggers Sub2API admin session logout).
		return infraerrors.BadRequest("RESEND_AUTH_FAILED", cleanDisplay)
	case http.StatusNotFound:
		return infraerrors.NotFound("RESEND_RESOURCE_NOT_FOUND", cleanDisplay)
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		return infraerrors.BadRequest("RESEND_VALIDATION_ERROR", cleanDisplay)
	case http.StatusTooManyRequests:
		return ErrResendRateLimited
	default:
		return infraerrors.ServiceUnavailable("RESEND_API_ERROR", cleanDisplay)
	}
}

func parseResendRetryAfter(rateErr *resend.RateLimitError, attempt int) time.Duration {
	if rateErr != nil {
		for _, candidate := range []string{rateErr.RetryAfter, rateErr.Reset} {
			raw := strings.TrimSpace(candidate)
			if raw == "" {
				continue
			}
			if secs, err := strconv.ParseFloat(raw, 64); err == nil && secs > 0 {
				d := time.Duration(secs * float64(time.Second))
				if d > broadcastMaxRetryWait {
					return broadcastMaxRetryWait
				}
				return d
			}
			if parsedTime, err := http.ParseTime(raw); err == nil {
				if wait := time.Until(parsedTime); wait > 0 {
					if wait > broadcastMaxRetryWait {
						return broadcastMaxRetryWait
					}
					return wait
				}
			}
		}
	}
	backoff := 500 * time.Millisecond * time.Duration(1<<attempt)
	if backoff > broadcastMaxRetryWait {
		return broadcastMaxRetryWait
	}
	return backoff
}

func callResendWithRetry[T any](
	ctx context.Context,
	s *ResendBroadcastService,
	lastStatus *atomic.Int32,
	apiKey string,
	fn func() (T, error),
) (T, error) {
	var zero T
	maxRetries := s.maxRetries
	if maxRetries < 0 {
		maxRetries = 0
	}
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if lastStatus != nil {
			lastStatus.Store(0)
		}
		res, err := fn()
		if err == nil {
			return res, nil
		}
		var rateErr *resend.RateLimitError
		if (errors.As(err, &rateErr) || errors.Is(err, resend.ErrRateLimit)) && attempt < maxRetries {
			wait := parseResendRetryAfter(rateErr, attempt)
			if sleepErr := s.sleep(ctx, wait); sleepErr != nil {
				return zero, sleepErr
			}
			continue
		}
		statusCode := 0
		if lastStatus != nil {
			statusCode = int(lastStatus.Load())
		}
		return zero, mapResendBroadcastError(err, statusCode, apiKey)
	}
	return zero, ErrResendRateLimited
}

func validateSafeResendResourceID(raw, field string) (string, error) {
	if strings.ContainsAny(raw, "\r\n") {
		return "", infraerrors.BadRequest("INVALID_RESOURCE_ID", fmt.Sprintf("%s must not contain line breaks", field))
	}
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", infraerrors.BadRequest("INVALID_RESOURCE_ID", fmt.Sprintf("%s is required", field))
	}
	if strings.ContainsAny(id, "/\\?# \t") || strings.Contains(id, "..") {
		return "", infraerrors.BadRequest("INVALID_RESOURCE_ID", fmt.Sprintf("%s contains invalid characters", field))
	}
	return id, nil
}

// GetConfig returns broadcast readiness and resolved broadcast sender isolation settings.
func (s *ResendBroadcastService) GetConfig(ctx context.Context) (*BroadcastConfigStatus, error) {
	cfg, err := s.loadSettings(ctx)
	if err != nil {
		return nil, err
	}
	var unsubscribedCount int64
	if s.unsubscribeRepo != nil {
		if cnt, cntErr := s.unsubscribeRepo.Count(ctx); cntErr == nil {
			unsubscribedCount = cnt
		}
	}
	return &BroadcastConfigStatus{
		ResendConfigured:            cfg.APIKey != "",
		EmailProvider:               cfg.EmailProvider,
		BroadcastFromEmail:          cfg.BroadcastFromEmail,
		BroadcastFromName:           cfg.BroadcastFromName,
		BroadcastReplyTo:            cfg.BroadcastReplyTo,
		UsingDedicatedBroadcastFrom: cfg.UsingDedicatedBroadcastFrom,
		TransactionalFromEmail:      cfg.TransactionalFromEmail,
		MarketingUnsubscribedCount:  unsubscribedCount,
	}, nil
}

// ListSegments lists Resend Segments.
func (s *ResendBroadcastService) ListSegments(ctx context.Context) (*BroadcastSegmentList, error) {
	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	limit := broadcastListPageSize
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.ListSegmentsResponse, error) {
		return client.Segments.ListWithOptions(ctx, &resend.ListOptions{Limit: &limit})
	})
	if err != nil {
		return nil, err
	}
	items := make([]BroadcastSegment, 0, len(resp.Data))
	for _, seg := range resp.Data {
		items = append(items, BroadcastSegment{
			ID:        seg.Id,
			Name:      seg.Name,
			CreatedAt: seg.CreatedAt,
		})
	}
	return &BroadcastSegmentList{
		Items:   items,
		HasMore: resp.HasMore,
	}, nil
}

// CreateSegment creates a new Resend Segment.
func (s *ResendBroadcastService) CreateSegment(ctx context.Context, rawName string) (*BroadcastSegment, error) {
	if strings.ContainsAny(rawName, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_SEGMENT_REQUEST", "segment name must not contain line breaks")
	}
	name := strings.TrimSpace(rawName)
	if name == "" {
		return nil, infraerrors.BadRequest("INVALID_SEGMENT_REQUEST", "segment name is required")
	}
	if len([]rune(name)) > broadcastMaxSegmentNameLen {
		return nil, infraerrors.BadRequest("INVALID_SEGMENT_REQUEST", "segment name is too long")
	}

	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.CreateSegmentResponse, error) {
		return client.Segments.CreateWithContext(ctx, &resend.CreateSegmentRequest{Name: name})
	})
	if err != nil {
		return nil, err
	}
	return &BroadcastSegment{
		ID:   resp.Id,
		Name: firstNonEmpty(resp.Name, name),
	}, nil
}

// DeleteSegment deletes a Resend Segment by ID.
func (s *ResendBroadcastService) DeleteSegment(ctx context.Context, rawID string) (*DeleteSegmentResult, error) {
	segmentID, err := validateSafeResendResourceID(rawID, "segment_id")
	if err != nil {
		return nil, err
	}
	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.RemoveSegmentResponse, error) {
		return client.Segments.RemoveWithContext(ctx, segmentID)
	})
	if err != nil {
		return nil, err
	}
	return &DeleteSegmentResult{
		ID:      firstNonEmpty(resp.Id, segmentID),
		Deleted: resp.Deleted,
	}, nil
}

func normalizeAudienceFilter(raw string) (string, error) {
	filter := strings.ToLower(strings.TrimSpace(raw))
	if filter == "" {
		return BroadcastAudienceAllActive, nil
	}
	switch filter {
	case BroadcastAudienceAllActive,
		BroadcastAudiencePositiveBalance,
		BroadcastAudienceGroup,
		BroadcastAudienceRecentActive:
		return filter, nil
	default:
		return "", infraerrors.BadRequest(
			"INVALID_SYNC_REQUEST",
			"audience_filter must be one of 'all_active', 'positive_balance', 'group', or 'recent_active'",
		)
	}
}

func clampBroadcastRecentDays(days int) int {
	if days <= 0 {
		return broadcastDefaultRecentDays
	}
	if days < broadcastMinRecentDays {
		return broadcastMinRecentDays
	}
	if days > broadcastMaxRecentDays {
		return broadcastMaxRecentDays
	}
	return days
}

func clampBroadcastSyncLimit(limit int) int {
	if limit <= 0 {
		return DefaultBroadcastSyncLimit
	}
	if limit > MaxBroadcastSyncLimit {
		return MaxBroadcastSyncLimit
	}
	return limit
}

type syncCandidate struct {
	Email     string
	FirstName string
	Valid     bool
}

func extractFirstNameFromUsername(username string) string {
	clean := sanitizeDisplayName(username)
	if clean == "" || strings.Contains(clean, "@") {
		return ""
	}
	fields := strings.Fields(clean)
	if len(fields) == 0 {
		return ""
	}
	first := fields[0]
	runes := []rune(first)
	if len(runes) > broadcastMaxFirstNameRunes {
		return string(runes[:broadcastMaxFirstNameRunes])
	}
	return first
}

func maskEmailForPreview(email string) string {
	parts := strings.Split(strings.TrimSpace(email), "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "***"
	}
	local := []rune(parts[0])
	switch {
	case len(local) <= 1:
		return string(local) + "***@" + parts[1]
	case len(local) == 2:
		return string(local[:1]) + "***@" + parts[1]
	default:
		return string(local[:2]) + "***@" + parts[1]
	}
}

func (s *ResendBroadcastService) collectMatchingUsers(
	ctx context.Context,
	filter string,
	groupID int64,
	days int,
) ([]User, error) {
	if s.userRepo == nil {
		return nil, infraerrors.InternalServer("USER_REPO_UNAVAILABLE", "user repository is unavailable")
	}

	now := s.now()
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)

	// For "group" filter, also load active subscriptions via userSubRepo if available,
	// in addition to user.AllowedGroups and user.Subscriptions populated by ListWithFilters.
	groupSubUserIDs := make(map[int64]struct{})
	if filter == BroadcastAudienceGroup && s.userSubRepo != nil {
		for page := 1; ; page++ {
			subs, pageRes, err := s.userSubRepo.ListByGroupID(ctx, groupID, pagination.PaginationParams{
				Page:      page,
				PageSize:  broadcastDBUserPageSize,
				SortBy:    "id",
				SortOrder: pagination.SortOrderAsc,
			})
			if err != nil {
				return nil, fmt.Errorf("list group subscriptions: %w", err)
			}
			for _, sub := range subs {
				if sub.Status == SubscriptionStatusActive && (sub.ExpiresAt.IsZero() || now.Before(sub.ExpiresAt)) {
					groupSubUserIDs[sub.UserID] = struct{}{}
				}
			}
			if len(subs) == 0 || pageRes == nil || page >= pageRes.Pages {
				break
			}
		}
	}

	includeSubs := filter == BroadcastAudienceGroup
	var matched []User
	seenUserIDs := make(map[int64]struct{})

	for page := 1; ; page++ {
		users, pageRes, err := s.userRepo.ListWithFilters(ctx, pagination.PaginationParams{
			Page:      page,
			PageSize:  broadcastDBUserPageSize,
			SortBy:    "id",
			SortOrder: pagination.SortOrderAsc,
		}, UserListFilters{
			Status:               StatusActive,
			IncludeSubscriptions: &includeSubs,
		})
		if err != nil {
			return nil, fmt.Errorf("list active users: %w", err)
		}
		for _, u := range users {
			if u.Status != "" && u.Status != StatusActive {
				continue
			}
			if u.DeletedAt != nil {
				continue
			}
			if u.ID > 0 {
				if _, dup := seenUserIDs[u.ID]; dup {
					continue
				}
				seenUserIDs[u.ID] = struct{}{}
			}
			if !userMatchesBroadcastFilter(&u, filter, groupID, cutoff, now, groupSubUserIDs) {
				continue
			}
			matched = append(matched, u)
		}
		if len(users) == 0 || pageRes == nil || page >= pageRes.Pages {
			break
		}
	}
	return matched, nil
}

func userMatchesBroadcastFilter(
	u *User,
	filter string,
	groupID int64,
	cutoff time.Time,
	now time.Time,
	groupSubUserIDs map[int64]struct{},
) bool {
	if u == nil {
		return false
	}
	switch filter {
	case BroadcastAudienceAllActive:
		return true
	case BroadcastAudiencePositiveBalance:
		return u.Balance > 0
	case BroadcastAudienceGroup:
		for _, gid := range u.AllowedGroups {
			if gid == groupID {
				return true
			}
		}
		for _, sub := range u.Subscriptions {
			if sub.GroupID == groupID && sub.Status == SubscriptionStatusActive && (sub.ExpiresAt.IsZero() || now.Before(sub.ExpiresAt)) {
				return true
			}
		}
		if _, ok := groupSubUserIDs[u.ID]; ok {
			return true
		}
		return false
	case BroadcastAudienceRecentActive:
		if !u.CreatedAt.IsZero() && !u.CreatedAt.Before(cutoff) {
			return true
		}
		if !u.UpdatedAt.IsZero() && !u.UpdatedAt.Before(cutoff) {
			return true
		}
		if u.LastActiveAt != nil && !u.LastActiveAt.Before(cutoff) {
			return true
		}
		if u.LastLoginAt != nil && !u.LastLoginAt.Before(cutoff) {
			return true
		}
		return false
	default:
		return false
	}
}

func buildSyncCandidates(users []User) ([]syncCandidate, int) {
	candidates := make([]syncCandidate, 0, len(users))
	seenEmails := make(map[string]struct{}, len(users))
	validCount := 0

	for _, u := range users {
		rawEmail := strings.TrimSpace(u.Email)
		if rawEmail == "" {
			candidates = append(candidates, syncCandidate{Valid: false})
			continue
		}
		validated, err := validateOptionalEmailAddress(rawEmail, "email")
		if err != nil || validated == "" {
			candidates = append(candidates, syncCandidate{Email: rawEmail, Valid: false})
			continue
		}
		lowerEmail := strings.ToLower(validated)
		if _, dup := seenEmails[lowerEmail]; dup {
			continue
		}
		seenEmails[lowerEmail] = struct{}{}
		validCount++
		candidates = append(candidates, syncCandidate{
			Email:     lowerEmail,
			FirstName: extractFirstNameFromUsername(u.Username),
			Valid:     true,
		})
	}
	return candidates, validCount
}

// PreviewSync estimates how many Sub2API customers match an audience filter before syncing.
func (s *ResendBroadcastService) PreviewSync(ctx context.Context, req *SyncContactsPreviewRequest) (*SyncContactsPreviewResult, error) {
	if req == nil {
		req = &SyncContactsPreviewRequest{}
	}
	filter, err := normalizeAudienceFilter(req.AudienceFilter)
	if err != nil {
		return nil, err
	}
	if filter == BroadcastAudienceGroup && req.GroupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_SYNC_REQUEST", "group_id must be greater than 0 when audience_filter is 'group'")
	}
	days := clampBroadcastRecentDays(req.Days)

	users, err := s.collectMatchingUsers(ctx, filter, req.GroupID, days)
	if err != nil {
		return nil, err
	}

	candidates, validCount := buildSyncCandidates(users)
	samples := make([]string, 0, broadcastMaxPreviewSamples)
	for _, c := range candidates {
		if !c.Valid {
			continue
		}
		samples = append(samples, maskEmailForPreview(c.Email))
		if len(samples) >= broadcastMaxPreviewSamples {
			break
		}
	}

	return &SyncContactsPreviewResult{
		TotalMatched:    validCount,
		SampleEmails:    samples,
		FreeTierLimit:   ResendFreeTierContactLimit,
		ExceedsFreeTier: validCount > ResendFreeTierContactLimit,
	}, nil
}

func (s *ResendBroadcastService) listAllGlobalContacts(
	ctx context.Context,
	client *resend.Client,
	lastStatus *atomic.Int32,
	apiKey string,
) (map[string]resend.Contact, bool, error) {
	byEmail := make(map[string]resend.Contact)
	limit := broadcastListPageSize
	var after *string
	truncated := false

	for page := 0; page < broadcastMaxResendListPages; page++ {
		if page > 0 {
			if err := s.sleep(ctx, s.minInterval); err != nil {
				return nil, false, err
			}
		}
		opts := &resend.ListContactsOptions{
			Limit: &limit,
			After: after,
		}
		resp, err := callResendWithRetry(ctx, s, lastStatus, apiKey, func() (resend.ListContactsResponse, error) {
			return client.Contacts.ListWithContext(ctx, opts)
		})
		if err != nil {
			return nil, false, err
		}
		for _, contact := range resp.Data {
			key := strings.ToLower(strings.TrimSpace(contact.Email))
			if key != "" {
				byEmail[key] = contact
			}
		}
		if !resp.HasMore || len(resp.Data) == 0 {
			truncated = false
			break
		}
		lastID := strings.TrimSpace(resp.Data[len(resp.Data)-1].Id)
		if lastID == "" {
			truncated = true
			break
		}
		after = &lastID
		if page == broadcastMaxResendListPages-1 {
			truncated = true
		}
	}
	return byEmail, truncated, nil
}

func (s *ResendBroadcastService) listSegmentContactEmails(
	ctx context.Context,
	client *resend.Client,
	lastStatus *atomic.Int32,
	apiKey string,
	segmentID string,
) (map[string]bool, error) {
	inSegment := make(map[string]bool)
	limit := broadcastListPageSize
	var after *string

	for page := 0; page < broadcastMaxResendListPages; page++ {
		if err := s.sleep(ctx, s.minInterval); err != nil {
			return nil, err
		}
		opts := &resend.ListContactsOptions{
			SegmentId: segmentID,
			Limit:     &limit,
			After:     after,
		}
		resp, err := callResendWithRetry(ctx, s, lastStatus, apiKey, func() (resend.ListContactsResponse, error) {
			return client.Contacts.ListWithContext(ctx, opts)
		})
		if err != nil {
			return nil, err
		}
		for _, contact := range resp.Data {
			key := strings.ToLower(strings.TrimSpace(contact.Email))
			if key != "" {
				inSegment[key] = true
			}
		}
		if !resp.HasMore || len(resp.Data) == 0 {
			break
		}
		lastID := strings.TrimSpace(resp.Data[len(resp.Data)-1].Id)
		if lastID == "" {
			break
		}
		after = &lastID
	}
	return inSegment, nil
}

type preparedSyncContacts struct {
	client       *resend.Client
	lastStatus   *atomic.Int32
	apiKey       string
	filter       string
	segmentID    string
	segmentName  string
	isNewSegment bool
	candidates   []syncCandidate
}

func generateSyncJobID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("sync_%d", time.Now().UnixNano())
	}
	return "sync_" + hex.EncodeToString(buf[:])
}

func cloneSyncContactsJob(src SyncContactsJob) *SyncContactsJob {
	cp := src
	if src.Errors != nil {
		cp.Errors = append([]string(nil), src.Errors...)
	} else {
		cp.Errors = []string{}
	}
	return &cp
}

func (s *ResendBroadcastService) prepareSyncContacts(ctx context.Context, req *SyncContactsRequest) (*preparedSyncContacts, error) {
	if req == nil {
		return nil, infraerrors.BadRequest("INVALID_SYNC_REQUEST", "request body is required")
	}
	filter, err := normalizeAudienceFilter(req.AudienceFilter)
	if err != nil {
		return nil, err
	}
	if filter == BroadcastAudienceGroup && req.GroupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_SYNC_REQUEST", "group_id must be greater than 0 when audience_filter is 'group'")
	}
	days := clampBroadcastRecentDays(req.Days)
	limit := clampBroadcastSyncLimit(req.Limit)

	rawSegmentID := strings.TrimSpace(req.SegmentID)
	rawCreateName := strings.TrimSpace(req.CreateSegmentName)
	if rawSegmentID == "" && rawCreateName == "" {
		return nil, infraerrors.BadRequest("INVALID_SYNC_REQUEST", "either segment_id or create_segment_name is required")
	}

	var segmentID string
	if rawSegmentID != "" {
		validatedID, idErr := validateSafeResendResourceID(rawSegmentID, "segment_id")
		if idErr != nil {
			return nil, idErr
		}
		segmentID = validatedID
	}

	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}

	segmentName := ""
	isNewSegment := false
	if segmentID == "" {
		if strings.ContainsAny(req.CreateSegmentName, "\r\n") {
			return nil, infraerrors.BadRequest("INVALID_SEGMENT_REQUEST", "create_segment_name must not contain line breaks")
		}
		if len([]rune(rawCreateName)) > broadcastMaxSegmentNameLen {
			return nil, infraerrors.BadRequest("INVALID_SEGMENT_REQUEST", "create_segment_name is too long")
		}
		createdSeg, segErr := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.CreateSegmentResponse, error) {
			return client.Segments.CreateWithContext(ctx, &resend.CreateSegmentRequest{Name: rawCreateName})
		})
		if segErr != nil {
			return nil, segErr
		}
		segmentID = createdSeg.Id
		segmentName = firstNonEmpty(createdSeg.Name, rawCreateName)
		isNewSegment = true
	} else {
		seg, segErr := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.Segment, error) {
			return client.Segments.GetWithContext(ctx, segmentID)
		})
		if segErr != nil {
			return nil, segErr
		}
		segmentName = seg.Name
	}

	users, err := s.collectMatchingUsers(ctx, filter, req.GroupID, days)
	if err != nil {
		return nil, err
	}

	candidates, _ := buildSyncCandidates(users)
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	return &preparedSyncContacts{
		client:       client,
		lastStatus:   lastStatus,
		apiKey:       cfg.APIKey,
		filter:       filter,
		segmentID:    segmentID,
		segmentName:  segmentName,
		isNewSegment: isNewSegment,
		candidates:   candidates,
	}, nil
}

func (s *ResendBroadcastService) executeSyncContactsCandidates(
	ctx context.Context,
	prep *preparedSyncContacts,
	onProgress func(res *SyncContactsResult, processed int),
) (*SyncContactsResult, error) {
	result := &SyncContactsResult{
		SegmentID:    prep.segmentID,
		SegmentName:  prep.segmentName,
		TotalMatched: len(prep.candidates),
		Errors:       []string{},
	}
	if len(prep.candidates) == 0 {
		if onProgress != nil {
			onProgress(result, 0)
		}
		return result, nil
	}

	// Preload global contacts so we never overwrite an existing contact's unsubscribed=true state.
	existingByEmail, contactsTruncated, err := s.listAllGlobalContacts(ctx, prep.client, prep.lastStatus, prep.apiKey)
	if err != nil {
		return result, err
	}

	inSegment := make(map[string]bool)
	if !prep.isNewSegment {
		inSegment, err = s.listSegmentContactEmails(ctx, prep.client, prep.lastStatus, prep.apiKey, prep.segmentID)
		if err != nil {
			return result, err
		}
	}

	appendSyncError := func(email string, opErr error) {
		result.Failed++
		if len(result.Errors) < broadcastMaxSyncErrors {
			safeErr := redactBroadcastErrorText(opErr.Error(), prep.apiKey)
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %s", maskEmailForPreview(email), safeErr))
		}
	}

	processed := 0
	reportProgress := func() {
		processed++
		if onProgress != nil {
			onProgress(result, processed)
		}
	}

	for _, c := range prep.candidates {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if !c.Valid {
			result.SkippedInvalid++
			reportProgress()
			continue
		}

		existing, found := existingByEmail[c.Email]
		if !found && contactsTruncated {
			if err := s.sleep(ctx, s.minInterval); err != nil {
				return result, err
			}
			fetched, getErr := callResendWithRetry(ctx, s, prep.lastStatus, prep.apiKey, func() (resend.Contact, error) {
				return prep.client.Contacts.GetWithContext(ctx, &resend.GetContactOptions{Id: c.Email})
			})
			if getErr == nil {
				existing = fetched
				found = true
				existingByEmail[c.Email] = fetched
			} else if errors.Is(getErr, ErrResendFullAccessKeyRequired) {
				return result, getErr
			} else if errors.Is(getErr, context.Canceled) || errors.Is(getErr, context.DeadlineExceeded) {
				return result, getErr
			} else if !infraerrors.IsNotFound(getErr) {
				appendSyncError(c.Email, getErr)
				reportProgress()
				continue
			}
		}

		if found {
			// CRITICAL: Never overwrite an existing contact's unsubscribed=true state back to false.
			if existing.Unsubscribed {
				result.PreservedUnsubscribed++
				reportProgress()
				continue
			}

			if !inSegment[c.Email] {
				if err := s.sleep(ctx, s.minInterval); err != nil {
					return result, err
				}
				addReq := &resend.AddContactSegmentRequest{
					SegmentId: prep.segmentID,
				}
				if strings.TrimSpace(existing.Id) != "" {
					addReq.ContactId = existing.Id
				} else {
					addReq.Email = c.Email
				}
				_, addErr := callResendWithRetry(ctx, s, prep.lastStatus, prep.apiKey, func() (resend.AddContactSegmentResponse, error) {
					return prep.client.Contacts.Segments.AddWithContext(ctx, addReq)
				})
				if addErr != nil {
					if errors.Is(addErr, ErrResendFullAccessKeyRequired) || errors.Is(addErr, context.Canceled) || errors.Is(addErr, context.DeadlineExceeded) {
						return result, addErr
					}
					appendSyncError(c.Email, addErr)
					reportProgress()
					continue
				}
				inSegment[c.Email] = true
			}
			result.LinkedExisting++
			reportProgress()
			continue
		}

		if err := s.sleep(ctx, s.minInterval); err != nil {
			return result, err
		}
		createReq := &resend.CreateContactRequest{
			Email:     c.Email,
			FirstName: c.FirstName,
			Segments:  []resend.ContactSegmentRef{{Id: prep.segmentID}},
		}
		createdResp, createErr := callResendWithRetry(ctx, s, prep.lastStatus, prep.apiKey, func() (resend.CreateContactResponse, error) {
			return prep.client.Contacts.CreateWithContext(ctx, createReq)
		})
		if createErr != nil {
			if errors.Is(createErr, ErrResendFullAccessKeyRequired) || errors.Is(createErr, context.Canceled) || errors.Is(createErr, context.DeadlineExceeded) {
				return result, createErr
			}
			appendSyncError(c.Email, createErr)
			reportProgress()
			continue
		}
		existingByEmail[c.Email] = resend.Contact{
			Id:           createdResp.Id,
			Email:        c.Email,
			FirstName:    c.FirstName,
			Unsubscribed: false,
		}
		inSegment[c.Email] = true
		result.Created++
		reportProgress()
	}

	return result, nil
}

// SyncContactsToSegment syncs matching Sub2API customers to a Resend Segment synchronously while strictly
// preserving existing contacts' unsubscribed=true state.
func (s *ResendBroadcastService) SyncContactsToSegment(ctx context.Context, req *SyncContactsRequest) (*SyncContactsResult, error) {
	prep, err := s.prepareSyncContacts(ctx, req)
	if err != nil {
		return nil, err
	}
	res, err := s.executeSyncContactsCandidates(ctx, prep, nil)
	if err != nil {
		if errors.Is(err, ErrResendFullAccessKeyRequired) {
			return nil, err
		}
		if res != nil && (errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)) {
			return res, err
		}
		return nil, err
	}
	return res, nil
}

// StartSyncContactsJob validates inputs, resolves/creates the target segment, and launches
// contact synchronization asynchronously in the background so reverse proxies (e.g. Cloudflare 100s timeout)
// never interrupt large sync runs.
func (s *ResendBroadcastService) StartSyncContactsJob(ctx context.Context, req *SyncContactsRequest) (*SyncContactsJob, error) {
	s.syncMu.RLock()
	activeID := s.activeSyncJobID
	var activeRunning bool
	if activeID != "" && s.syncJobs != nil {
		if entry, ok := s.syncJobs[activeID]; ok && entry.snapshot.Status == SyncJobStatusRunning {
			activeRunning = true
		}
	}
	s.syncMu.RUnlock()
	if activeRunning {
		return nil, infraerrors.Conflict(
			"SYNC_ALREADY_RUNNING",
			"A contact sync job is already running. Wait for it to finish or cancel it first.",
		).WithMetadata(map[string]string{"job_id": activeID})
	}

	prep, err := s.prepareSyncContacts(ctx, req)
	if err != nil {
		return nil, err
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	jobID := generateSyncJobID()
	initial := SyncContactsJob{
		JobID:          jobID,
		Status:         SyncJobStatusRunning,
		SegmentID:      prep.segmentID,
		SegmentName:    prep.segmentName,
		AudienceFilter: prep.filter,
		TotalMatched:   len(prep.candidates),
		Errors:         []string{},
		StartedAt:      nowStr,
	}

	s.syncMu.Lock()
	if s.activeSyncJobID != "" && s.syncJobs != nil {
		if existing, ok := s.syncJobs[s.activeSyncJobID]; ok && existing.snapshot.Status == SyncJobStatusRunning {
			conflictID := s.activeSyncJobID
			s.syncMu.Unlock()
			return nil, infraerrors.Conflict(
				"SYNC_ALREADY_RUNNING",
				"A contact sync job is already running. Wait for it to finish or cancel it first.",
			).WithMetadata(map[string]string{"job_id": conflictID})
		}
	}
	if s.syncJobs == nil {
		s.syncJobs = make(map[string]*syncContactsJobEntry)
	}
	if len(prep.candidates) == 0 {
		initial.Status = SyncJobStatusCompleted
		initial.FinishedAt = nowStr
		s.syncJobs[jobID] = &syncContactsJobEntry{snapshot: initial}
		s.recordSyncJobLocked(jobID)
		s.latestSyncJobID = jobID
		s.syncMu.Unlock()
		return cloneSyncContactsJob(initial), nil
	}

	jobCtx, cancel := context.WithTimeout(context.Background(), broadcastMaxAsyncSyncDuration)
	s.syncJobs[jobID] = &syncContactsJobEntry{
		snapshot: initial,
		cancel:   cancel,
	}
	s.recordSyncJobLocked(jobID)
	s.activeSyncJobID = jobID
	s.latestSyncJobID = jobID
	s.syncMu.Unlock()

	go s.runAsyncSyncJob(jobCtx, cancel, jobID, prep)
	return cloneSyncContactsJob(initial), nil
}

func (s *ResendBroadcastService) recordSyncJobLocked(jobID string) {
	s.syncJobOrder = append(s.syncJobOrder, jobID)
	for len(s.syncJobOrder) > broadcastMaxRetainedSyncJobs {
		oldest := s.syncJobOrder[0]
		if oldest == s.activeSyncJobID {
			break
		}
		s.syncJobOrder = s.syncJobOrder[1:]
		delete(s.syncJobs, oldest)
	}
}

func (s *ResendBroadcastService) runAsyncSyncJob(
	jobCtx context.Context,
	cancel context.CancelFunc,
	jobID string,
	prep *preparedSyncContacts,
) {
	defer cancel()

	res, err := s.executeSyncContactsCandidates(jobCtx, prep, func(partial *SyncContactsResult, processed int) {
		s.syncMu.Lock()
		if entry, ok := s.syncJobs[jobID]; ok {
			entry.snapshot.Processed = processed
			entry.snapshot.Created = partial.Created
			entry.snapshot.LinkedExisting = partial.LinkedExisting
			entry.snapshot.PreservedUnsubscribed = partial.PreservedUnsubscribed
			entry.snapshot.SkippedInvalid = partial.SkippedInvalid
			entry.snapshot.Failed = partial.Failed
			entry.snapshot.Errors = append([]string(nil), partial.Errors...)
		}
		s.syncMu.Unlock()
	})

	finishedAt := s.now().UTC().Format(time.RFC3339)

	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	entry, ok := s.syncJobs[jobID]
	if !ok {
		return
	}
	if res != nil {
		entry.snapshot.Created = res.Created
		entry.snapshot.LinkedExisting = res.LinkedExisting
		entry.snapshot.PreservedUnsubscribed = res.PreservedUnsubscribed
		entry.snapshot.SkippedInvalid = res.SkippedInvalid
		entry.snapshot.Failed = res.Failed
		entry.snapshot.Errors = append([]string(nil), res.Errors...)
	}
	entry.snapshot.FinishedAt = finishedAt
	entry.cancel = nil
	if s.activeSyncJobID == jobID {
		s.activeSyncJobID = ""
	}

	if err == nil {
		if entry.snapshot.Status == SyncJobStatusRunning {
			entry.snapshot.Status = SyncJobStatusCompleted
		}
		return
	}
	if errors.Is(err, context.Canceled) || entry.snapshot.Status == SyncJobStatusCancelled {
		entry.snapshot.Status = SyncJobStatusCancelled
		return
	}
	entry.snapshot.Status = SyncJobStatusFailed
	entry.snapshot.ErrorMessage = redactBroadcastErrorText(err.Error(), prep.apiKey)
	var appErr *infraerrors.ApplicationError
	if errors.As(err, &appErr) {
		entry.snapshot.ErrorReason = appErr.Reason
		entry.snapshot.ErrorMessage = appErr.Message
	}
}

// GetSyncContactsJob returns the snapshot of a specific background sync job by ID.
func (s *ResendBroadcastService) GetSyncContactsJob(rawJobID string) (*SyncContactsJob, error) {
	jobID, err := validateSafeResendResourceID(rawJobID, "job_id")
	if err != nil {
		return nil, err
	}
	s.syncMu.RLock()
	defer s.syncMu.RUnlock()
	if s.syncJobs == nil {
		return nil, infraerrors.NotFound("SYNC_JOB_NOT_FOUND", "sync job not found")
	}
	entry, ok := s.syncJobs[jobID]
	if !ok {
		return nil, infraerrors.NotFound("SYNC_JOB_NOT_FOUND", "sync job not found")
	}
	return cloneSyncContactsJob(entry.snapshot), nil
}

// GetLatestSyncContactsJob returns the currently running sync job if one exists,
// otherwise the most recent sync job, or nil when no job has run yet.
func (s *ResendBroadcastService) GetLatestSyncContactsJob() *SyncContactsJob {
	s.syncMu.RLock()
	defer s.syncMu.RUnlock()
	if s.syncJobs == nil {
		return nil
	}
	if s.activeSyncJobID != "" {
		if entry, ok := s.syncJobs[s.activeSyncJobID]; ok {
			return cloneSyncContactsJob(entry.snapshot)
		}
	}
	if s.latestSyncJobID != "" {
		if entry, ok := s.syncJobs[s.latestSyncJobID]; ok {
			return cloneSyncContactsJob(entry.snapshot)
		}
	}
	return nil
}

// CancelSyncContactsJob requests cancellation of a running background sync job.
func (s *ResendBroadcastService) CancelSyncContactsJob(rawJobID string) (*SyncContactsJob, error) {
	jobID, err := validateSafeResendResourceID(rawJobID, "job_id")
	if err != nil {
		return nil, err
	}
	s.syncMu.Lock()
	if s.syncJobs == nil {
		s.syncMu.Unlock()
		return nil, infraerrors.NotFound("SYNC_JOB_NOT_FOUND", "sync job not found")
	}
	entry, ok := s.syncJobs[jobID]
	if !ok {
		s.syncMu.Unlock()
		return nil, infraerrors.NotFound("SYNC_JOB_NOT_FOUND", "sync job not found")
	}
	var cancelFn context.CancelFunc
	if entry.snapshot.Status == SyncJobStatusRunning {
		entry.snapshot.Status = SyncJobStatusCancelled
		entry.snapshot.FinishedAt = s.now().UTC().Format(time.RFC3339)
		cancelFn = entry.cancel
		entry.cancel = nil
		if s.activeSyncJobID == jobID {
			s.activeSyncJobID = ""
		}
	}
	snap := cloneSyncContactsJob(entry.snapshot)
	s.syncMu.Unlock()

	if cancelFn != nil {
		cancelFn()
	}
	return snap, nil
}

func mapResendBroadcast(b resend.Broadcast) BroadcastItem {
	replyTo := b.ReplyTo
	if replyTo == nil {
		replyTo = []string{}
	}
	return BroadcastItem{
		ID:          b.Id,
		Name:        b.Name,
		SegmentID:   firstNonEmpty(b.SegmentId, b.AudienceId),
		From:        b.From,
		Subject:     b.Subject,
		ReplyTo:     replyTo,
		PreviewText: b.PreviewText,
		Status:      b.Status,
		CreatedAt:   b.CreatedAt,
		ScheduledAt: b.ScheduledAt,
		SentAt:      b.SentAt,
		HTML:        b.Html,
		Text:        b.Text,
	}
}

// ListBroadcasts lists Resend Broadcasts.
func (s *ResendBroadcastService) ListBroadcasts(ctx context.Context) (*BroadcastList, error) {
	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	limit := broadcastListPageSize
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.ListBroadcastsResponse, error) {
		return client.Broadcasts.ListWithOptions(ctx, &resend.ListOptions{Limit: &limit})
	})
	if err != nil {
		return nil, err
	}
	items := make([]BroadcastItem, 0, len(resp.Data))
	for _, b := range resp.Data {
		items = append(items, mapResendBroadcast(b))
	}
	return &BroadcastList{
		Items:   items,
		HasMore: resp.HasMore,
	}, nil
}

// GetBroadcast fetches a single Resend Broadcast by ID.
func (s *ResendBroadcastService) GetBroadcast(ctx context.Context, rawID string) (*BroadcastItem, error) {
	broadcastID, err := validateSafeResendResourceID(rawID, "broadcast_id")
	if err != nil {
		return nil, err
	}
	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	b, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.Broadcast, error) {
		return client.Broadcasts.GetWithContext(ctx, broadcastID)
	})
	if err != nil {
		return nil, err
	}
	item := mapResendBroadcast(b)
	return &item, nil
}

// ensureBroadcastUnsubscribeHTML ensures HTML contains Resend's mandatory unsubscribe merge tag.
func ensureBroadcastUnsubscribeHTML(htmlContent string) string {
	if strings.Contains(htmlContent, ResendUnsubscribeURLToken) {
		return htmlContent
	}
	if loc := bodyCloseTagPattern.FindStringIndex(htmlContent); loc != nil {
		return htmlContent[:loc[0]] + "\n" + broadcastComplianceFooterHTML + "\n" + htmlContent[loc[0]:]
	}
	return htmlContent + "\n" + broadcastComplianceFooterHTML
}

func ensureBroadcastUnsubscribeText(textContent string) string {
	if strings.TrimSpace(textContent) == "" {
		return ""
	}
	if strings.Contains(textContent, ResendUnsubscribeURLToken) {
		return textContent
	}
	return textContent + broadcastComplianceFooterPlain
}

func injectBroadcastPreheaderHTML(htmlContent, previewText string) string {
	trimmed := sanitizeDisplayName(previewText)
	if trimmed == "" {
		return htmlContent
	}
	preheader := fmt.Sprintf(
		`<div style="display:none;max-height:0;overflow:hidden;opacity:0;mso-hide:all;">%s</div>`,
		stdhtml.EscapeString(trimmed),
	)
	if loc := bodyOpenTagPattern.FindStringIndex(htmlContent); loc != nil {
		return htmlContent[:loc[1]] + "\n" + preheader + "\n" + htmlContent[loc[1]:]
	}
	return preheader + "\n" + htmlContent
}

func renderBroadcastTestPreviewContent(content string) string {
	rendered := strings.ReplaceAll(content, ResendUnsubscribeURLToken, "#unsubscribe-preview")
	rendered = firstNameFallbackPattern.ReplaceAllString(rendered, "$1")
	rendered = firstNameBarePattern.ReplaceAllString(rendered, "Preview User")
	return rendered
}

func resolveBroadcastSenderOverride(
	cfg *broadcastSenderSettings,
	rawFromEmail, rawFromName, rawReplyTo string,
) (fromHeader string, replyTo string, err error) {
	fromEmail := cfg.BroadcastFromEmail
	if strings.TrimSpace(rawFromEmail) != "" || strings.ContainsAny(rawFromEmail, "\r\n") {
		validated, valErr := validateOptionalEmailAddress(rawFromEmail, "from_email")
		if valErr != nil {
			return "", "", valErr
		}
		fromEmail = validated
	}
	if strings.TrimSpace(fromEmail) == "" {
		return "", "", infraerrors.BadRequest("RESEND_NOT_CONFIGURED", "broadcast sender email is not configured")
	}

	fromName := cfg.BroadcastFromName
	if rawFromName != "" {
		validated, valErr := validateOptionalEmailDisplayName(rawFromName, "from_name")
		if valErr != nil {
			return "", "", valErr
		}
		if validated != "" {
			fromName = validated
		}
	}

	replyTo = cfg.BroadcastReplyTo
	if strings.TrimSpace(rawReplyTo) != "" || strings.ContainsAny(rawReplyTo, "\r\n") {
		validated, valErr := validateOptionalEmailAddress(rawReplyTo, "reply_to")
		if valErr != nil {
			return "", "", valErr
		}
		replyTo = validated
	}

	fromHeader, err = formatResendFromAddress(fromEmail, fromName)
	if err != nil {
		return "", "", infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", err.Error())
	}
	return fromHeader, replyTo, nil
}

// CreateBroadcast creates a Resend Broadcast draft, or immediately sends/schedules it when SendNow is true.
func (s *ResendBroadcastService) CreateBroadcast(ctx context.Context, req *CreateBroadcastInput) (*BroadcastItem, error) {
	if req == nil {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "request body is required")
	}
	segmentID, err := validateSafeResendResourceID(req.SegmentID, "segment_id")
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(req.Subject, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "subject must not contain line breaks")
	}
	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "subject is required")
	}
	if strings.ContainsAny(req.Name, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "name must not contain line breaks")
	}
	name := strings.TrimSpace(req.Name)
	if strings.ContainsAny(req.PreviewText, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "preview_text must not contain line breaks")
	}
	previewText := sanitizeDisplayName(req.PreviewText)
	if strings.TrimSpace(req.HTML) == "" {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "html content is required")
	}
	if strings.ContainsAny(req.ScheduledAt, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "scheduled_at must not contain line breaks")
	}
	scheduledAt := strings.TrimSpace(req.ScheduledAt)
	if scheduledAt != "" && !req.SendNow {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "scheduled_at requires send_now to be true")
	}

	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	fromHeader, replyTo, err := resolveBroadcastSenderOverride(cfg, req.FromEmail, req.FromName, req.ReplyTo)
	if err != nil {
		return nil, err
	}

	finalHTML := ensureBroadcastUnsubscribeHTML(injectBroadcastPreheaderHTML(req.HTML, previewText))
	finalText := ensureBroadcastUnsubscribeText(req.Text)

	var replyToSlice []string
	if replyTo != "" {
		replyToSlice = []string{replyTo}
	}

	createParams := &resend.CreateBroadcastRequest{
		SegmentId:   segmentID,
		From:        fromHeader,
		Subject:     subject,
		ReplyTo:     replyToSlice,
		Html:        finalHTML,
		Text:        finalText,
		Name:        name,
		Send:        req.SendNow,
		ScheduledAt: scheduledAt,
	}

	created, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.CreateBroadcastResponse, error) {
		return client.Broadcasts.CreateWithContext(ctx, createParams)
	})
	if err != nil {
		return nil, err
	}

	if created.Id != "" {
		fetched, getErr := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.Broadcast, error) {
			return client.Broadcasts.GetWithContext(ctx, created.Id)
		})
		if getErr == nil {
			item := mapResendBroadcast(fetched)
			if item.PreviewText == "" && previewText != "" {
				item.PreviewText = previewText
			}
			return &item, nil
		}
	}

	status := "draft"
	if req.SendNow {
		if scheduledAt != "" {
			status = "scheduled"
		} else {
			status = "queued"
		}
	}
	if replyToSlice == nil {
		replyToSlice = []string{}
	}
	return &BroadcastItem{
		ID:          created.Id,
		Name:        name,
		SegmentID:   segmentID,
		From:        fromHeader,
		Subject:     subject,
		ReplyTo:     replyToSlice,
		PreviewText: previewText,
		Status:      status,
		ScheduledAt: scheduledAt,
		HTML:        finalHTML,
		Text:        finalText,
	}, nil
}

// SendBroadcast dispatches or schedules an existing draft Resend Broadcast.
func (s *ResendBroadcastService) SendBroadcast(ctx context.Context, rawID, rawScheduledAt string) (*SendBroadcastResult, error) {
	broadcastID, err := validateSafeResendResourceID(rawID, "broadcast_id")
	if err != nil {
		return nil, err
	}
	if strings.ContainsAny(rawScheduledAt, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "scheduled_at must not contain line breaks")
	}
	scheduledAt := strings.TrimSpace(rawScheduledAt)

	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.SendBroadcastResponse, error) {
		return client.Broadcasts.SendWithContext(ctx, &resend.SendBroadcastRequest{
			BroadcastId: broadcastID,
			ScheduledAt: scheduledAt,
		})
	})
	if err != nil {
		return nil, err
	}

	status := "queued"
	if scheduledAt != "" {
		status = "scheduled"
	}
	return &SendBroadcastResult{
		ID:          firstNonEmpty(resp.Id, broadcastID),
		Status:      status,
		ScheduledAt: scheduledAt,
	}, nil
}

// DeleteBroadcast removes a draft or scheduled Resend Broadcast.
func (s *ResendBroadcastService) DeleteBroadcast(ctx context.Context, rawID string) (*DeleteBroadcastResult, error) {
	broadcastID, err := validateSafeResendResourceID(rawID, "broadcast_id")
	if err != nil {
		return nil, err
	}
	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (resend.RemoveBroadcastResponse, error) {
		return client.Broadcasts.RemoveWithContext(ctx, broadcastID)
	})
	if err != nil {
		return nil, err
	}
	return &DeleteBroadcastResult{
		ID:      firstNonEmpty(resp.Id, broadcastID),
		Deleted: resp.Deleted,
	}, nil
}

// SendTestPreview sends a single preview email via Resend Emails API with rendered broadcast merge tags.
func (s *ResendBroadcastService) SendTestPreview(ctx context.Context, req *BroadcastTestSendInput) (*BroadcastTestSendResult, error) {
	if req == nil {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "request body is required")
	}
	toEmail, err := validateOptionalEmailAddress(req.ToEmail, "to_email")
	if err != nil {
		return nil, err
	}
	if toEmail == "" {
		return nil, infraerrors.BadRequest("INVALID_EMAIL_ADDRESS", "to_email is required")
	}
	if strings.ContainsAny(req.Subject, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "subject must not contain line breaks")
	}
	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "subject is required")
	}
	if strings.ContainsAny(req.PreviewText, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "preview_text must not contain line breaks")
	}
	previewText := sanitizeDisplayName(req.PreviewText)
	if strings.TrimSpace(req.HTML) == "" {
		return nil, infraerrors.BadRequest("INVALID_BROADCAST_REQUEST", "html content is required")
	}

	client, lastStatus, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	fromHeader, replyTo, err := resolveBroadcastSenderOverride(cfg, req.FromEmail, req.FromName, req.ReplyTo)
	if err != nil {
		return nil, err
	}

	testSubject := subject
	if !strings.HasPrefix(strings.ToLower(testSubject), "[test]") {
		testSubject = "[Test] " + testSubject
	}

	preparedHTML := ensureBroadcastUnsubscribeHTML(injectBroadcastPreheaderHTML(req.HTML, previewText))
	preparedText := ensureBroadcastUnsubscribeText(req.Text)

	previewHTML := renderBroadcastTestPreviewContent(preparedHTML)
	previewPlain := renderBroadcastTestPreviewContent(preparedText)

	sendParams := &resend.SendEmailRequest{
		From:    fromHeader,
		To:      []string{toEmail},
		Subject: testSubject,
		Html:    previewHTML,
		Text:    previewPlain,
		ReplyTo: replyTo,
	}

	resp, err := callResendWithRetry(ctx, s, lastStatus, cfg.APIKey, func() (*resend.SendEmailResponse, error) {
		return client.Emails.SendWithContext(ctx, sendParams)
	})
	if err != nil {
		return nil, err
	}

	emailID := ""
	if resp != nil {
		emailID = strings.TrimSpace(resp.Id)
	}
	return &BroadcastTestSendResult{
		EmailID: emailID,
		From:    fromHeader,
		To:      toEmail,
		Subject: testSubject,
	}, nil
}
