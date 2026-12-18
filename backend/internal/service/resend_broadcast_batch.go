package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	resend "github.com/resend/resend-go/v3"
)

const (
	// SettingKeyBroadcastUnsubscribeSecret stores the auto-generated HMAC secret for one-click marketing unsubscribes.
	SettingKeyBroadcastUnsubscribeSecret = "email_broadcast_unsubscribe_secret"

	// ResendMaxBatchSize is the maximum number of emails Resend accepts in a single POST /emails/batch call.
	ResendMaxBatchSize = 100
	// DefaultDirectBatchLimit is the default per-run recipient cap for direct batch sending.
	DefaultDirectBatchLimit = 5000
	// MaxDirectBatchLimit is the maximum per-run recipient cap for direct batch sending.
	MaxDirectBatchLimit = 50000

	directBatchMaxDuration     = 2 * time.Hour
	directBatchMaxRetainedJobs = 20
	directBatchMaxErrors       = 15
)

// MarketingUnsubscribeRepository stores email addresses that opted out of marketing batch sends.
type MarketingUnsubscribeRepository interface {
	ListUnsubscribedEmails(ctx context.Context) (map[string]struct{}, error)
	Unsubscribe(ctx context.Context, email, reason string) error
	Count(ctx context.Context) (int64, error)
}

// DirectBatchPreviewRequest previews how many active, non-unsubscribed Sub2API users match a filter.
type DirectBatchPreviewRequest struct {
	AudienceFilter string `json:"audience_filter"`
	GroupID        int64  `json:"group_id"`
	Days           int    `json:"days"`
	Limit          int    `json:"limit"`
}

// DirectBatchPreviewResult summarizes matching recipients for a direct Resend Batch send.
type DirectBatchPreviewResult struct {
	TotalMatched        int      `json:"total_matched"`
	EligibleRecipients  int      `json:"eligible_recipients"`
	SkippedUnsubscribed int      `json:"skipped_unsubscribed"`
	SkippedInvalid      int      `json:"skipped_invalid"`
	BatchCount          int      `json:"batch_count"`
	BatchSize           int      `json:"batch_size"`
	SampleEmails        []string `json:"sample_emails"`
	UnsubscribedTotal   int64    `json:"unsubscribed_total"`
}

// DirectBatchSendRequest configures a direct Resend Batch email campaign (no Resend Contacts required).
type DirectBatchSendRequest struct {
	Name           string `json:"name"`
	AudienceFilter string `json:"audience_filter"`
	GroupID        int64  `json:"group_id"`
	Days           int    `json:"days"`
	Limit          int    `json:"limit"`
	Subject        string `json:"subject"`
	PreviewText    string `json:"preview_text"`
	HTML           string `json:"html"`
	Text           string `json:"text"`
	FromEmail      string `json:"from_email"`
	FromName       string `json:"from_name"`
	ReplyTo        string `json:"reply_to"`
}

// DirectBatchJob tracks a live or completed background Resend Batch direct-send job.
type DirectBatchJob struct {
	JobID               string   `json:"job_id"`
	Status              string   `json:"status"`
	Name                string   `json:"name"`
	Subject             string   `json:"subject"`
	AudienceFilter      string   `json:"audience_filter"`
	TotalMatched        int      `json:"total_matched"`
	Processed           int      `json:"processed"`
	Sent                int      `json:"sent"`
	Failed              int      `json:"failed"`
	SkippedUnsubscribed int      `json:"skipped_unsubscribed"`
	SkippedInvalid      int      `json:"skipped_invalid"`
	BatchesTotal        int      `json:"batches_total"`
	BatchesCompleted    int      `json:"batches_completed"`
	Errors              []string `json:"errors"`
	ErrorMessage        string   `json:"error_message,omitempty"`
	ErrorReason         string   `json:"error_reason,omitempty"`
	StartedAt           string   `json:"started_at"`
	FinishedAt          string   `json:"finished_at,omitempty"`
}

type directBatchJobEntry struct {
	snapshot DirectBatchJob
	cancel   context.CancelFunc
}

type preparedDirectBatch struct {
	name                string
	filter              string
	subject             string
	fromHeader          string
	replyTo             string
	htmlTemplate        string
	textTemplate        string
	publicBaseURL       string
	unsubSecret         string
	apiKey              string
	recipients          []syncCandidate
	skippedUnsubscribed int
	skippedInvalid      int
}

// SetUnsubscribeRepository attaches the optional marketing unsubscribe store.
func (s *ResendBroadcastService) SetUnsubscribeRepository(repo MarketingUnsubscribeRepository) {
	if s == nil {
		return
	}
	s.unsubscribeRepo = repo
}

func (s *ResendBroadcastService) marketingUnsubscribeSecret(ctx context.Context) (string, error) {
	if s.settingRepo != nil {
		val, err := s.settingRepo.GetValue(ctx, SettingKeyBroadcastUnsubscribeSecret)
		if err == nil && strings.TrimSpace(val) != "" {
			return strings.TrimSpace(val), nil
		}
		if err != nil && !errors.Is(err, ErrSettingNotFound) {
			return "", fmt.Errorf("read marketing unsubscribe secret: %w", err)
		}
	}

	s.batchMu.Lock()
	if s.fallbackUnsubSecret != "" {
		secret := s.fallbackUnsubSecret
		s.batchMu.Unlock()
		return secret, nil
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		s.batchMu.Unlock()
		return "", fmt.Errorf("generate marketing unsubscribe secret: %w", err)
	}
	secret := hex.EncodeToString(raw[:])
	s.fallbackUnsubSecret = secret
	s.batchMu.Unlock()

	if s.settingRepo != nil {
		_ = s.settingRepo.Set(ctx, SettingKeyBroadcastUnsubscribeSecret, secret)
	}
	return secret, nil
}

func signMarketingUnsubscribeToken(secret, email string) string {
	normalized := strings.ToLower(strings.TrimSpace(email))
	encodedEmail := base64.RawURLEncoding.EncodeToString([]byte(normalized))
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte("marketing-unsub:" + normalized))
	sig := hex.EncodeToString(mac.Sum(nil))
	return encodedEmail + "." + sig
}

// VerifyMarketingUnsubscribeToken validates a signed marketing unsubscribe token and returns the lowercased email.
func (s *ResendBroadcastService) VerifyMarketingUnsubscribeToken(ctx context.Context, rawToken string) (string, error) {
	token := strings.TrimSpace(rawToken)
	dot := strings.IndexByte(token, '.')
	if dot <= 0 || dot >= len(token)-1 {
		return "", infraerrors.BadRequest("INVALID_UNSUBSCRIBE_TOKEN", "invalid unsubscribe token")
	}
	encodedEmail := token[:dot]
	sigHex := token[dot+1:]

	emailBytes, err := base64.RawURLEncoding.DecodeString(encodedEmail)
	if err != nil {
		return "", infraerrors.BadRequest("INVALID_UNSUBSCRIBE_TOKEN", "invalid unsubscribe token")
	}
	normalized := strings.ToLower(strings.TrimSpace(string(emailBytes)))
	if _, err := validateOptionalEmailAddress(normalized, "email"); err != nil || normalized == "" {
		return "", infraerrors.BadRequest("INVALID_UNSUBSCRIBE_TOKEN", "invalid unsubscribe token")
	}

	secret, err := s.marketingUnsubscribeSecret(ctx)
	if err != nil {
		return "", err
	}
	expected := signMarketingUnsubscribeToken(secret, normalized)
	expectedSig := expected[strings.IndexByte(expected, '.')+1:]
	if !hmac.Equal([]byte(sigHex), []byte(expectedSig)) {
		return "", infraerrors.BadRequest("INVALID_UNSUBSCRIBE_TOKEN", "invalid or expired unsubscribe token")
	}
	return normalized, nil
}

// UnsubscribeMarketingEmail verifies the token and records the opt-out in email_marketing_unsubscribes.
func (s *ResendBroadcastService) UnsubscribeMarketingEmail(ctx context.Context, rawToken, reason string) (string, error) {
	email, err := s.VerifyMarketingUnsubscribeToken(ctx, rawToken)
	if err != nil {
		return "", err
	}
	if s.unsubscribeRepo != nil {
		if err := s.unsubscribeRepo.Unsubscribe(ctx, email, reason); err != nil {
			return "", fmt.Errorf("save marketing unsubscribe: %w", err)
		}
	}
	return email, nil
}

func buildMarketingUnsubscribeURL(publicBaseURL, secret, email string) string {
	token := signMarketingUnsubscribeToken(secret, email)
	path := "/api/v1/settings/marketing-unsubscribe?token=" + url.QueryEscape(token)
	base := strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	if base == "" {
		return path
	}
	return base + path
}

func renderDirectBatchRecipientContent(template, firstName, unsubscribeURL string) string {
	rendered := strings.ReplaceAll(template, ResendUnsubscribeURLToken, unsubscribeURL)
	trimmedName := strings.TrimSpace(firstName)
	if trimmedName != "" {
		rendered = firstNameFallbackPattern.ReplaceAllString(rendered, trimmedName)
		rendered = firstNameBarePattern.ReplaceAllString(rendered, trimmedName)
	} else {
		rendered = firstNameFallbackPattern.ReplaceAllString(rendered, "$1")
		rendered = firstNameBarePattern.ReplaceAllString(rendered, "there")
	}
	return rendered
}

func clampDirectBatchLimit(limit int) int {
	if limit <= 0 {
		return DefaultDirectBatchLimit
	}
	if limit > MaxDirectBatchLimit {
		return MaxDirectBatchLimit
	}
	return limit
}

func (s *ResendBroadcastService) loadUnsubscribedSet(ctx context.Context) (map[string]struct{}, error) {
	if s.unsubscribeRepo == nil {
		return map[string]struct{}{}, nil
	}
	set, err := s.unsubscribeRepo.ListUnsubscribedEmails(ctx)
	if err != nil {
		return nil, fmt.Errorf("list marketing unsubscribes: %w", err)
	}
	if set == nil {
		return map[string]struct{}{}, nil
	}
	return set, nil
}

// PreviewDirectBatch estimates eligible non-unsubscribed recipients and batch count before launching a direct batch send.
func (s *ResendBroadcastService) PreviewDirectBatch(ctx context.Context, req *DirectBatchPreviewRequest) (*DirectBatchPreviewResult, error) {
	if req == nil {
		req = &DirectBatchPreviewRequest{}
	}
	filter, err := normalizeAudienceFilter(req.AudienceFilter)
	if err != nil {
		return nil, err
	}
	if filter == BroadcastAudienceGroup && req.GroupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "group_id must be greater than 0 when audience_filter is 'group'")
	}
	days := clampBroadcastRecentDays(req.Days)
	limit := clampDirectBatchLimit(req.Limit)

	users, err := s.collectMatchingUsers(ctx, filter, req.GroupID, days)
	if err != nil {
		return nil, err
	}
	unsubSet, err := s.loadUnsubscribedSet(ctx)
	if err != nil {
		return nil, err
	}

	candidates, _ := buildSyncCandidates(users)
	eligible := 0
	skippedUnsub := 0
	skippedInvalid := 0
	samples := make([]string, 0, broadcastMaxPreviewSamples)

	for _, cand := range candidates {
		if !cand.Valid {
			skippedInvalid++
			continue
		}
		if _, optedOut := unsubSet[cand.Email]; optedOut {
			skippedUnsub++
			continue
		}
		eligible++
		if len(samples) < broadcastMaxPreviewSamples {
			samples = append(samples, maskEmailForPreview(cand.Email))
		}
	}

	cappedEligible := eligible
	if cappedEligible > limit {
		cappedEligible = limit
	}
	batchCount := 0
	if cappedEligible > 0 {
		batchCount = (cappedEligible + ResendMaxBatchSize - 1) / ResendMaxBatchSize
	}

	return &DirectBatchPreviewResult{
		TotalMatched:        eligible,
		EligibleRecipients:  cappedEligible,
		SkippedUnsubscribed: skippedUnsub,
		SkippedInvalid:      skippedInvalid,
		BatchCount:          batchCount,
		BatchSize:           ResendMaxBatchSize,
		SampleEmails:        samples,
		UnsubscribedTotal:   int64(len(unsubSet)),
	}, nil
}

func (s *ResendBroadcastService) prepareDirectBatch(ctx context.Context, req *DirectBatchSendRequest) (*preparedDirectBatch, error) {
	if req == nil {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "request body is required")
	}
	filter, err := normalizeAudienceFilter(req.AudienceFilter)
	if err != nil {
		return nil, err
	}
	if filter == BroadcastAudienceGroup && req.GroupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "group_id must be greater than 0 when audience_filter is 'group'")
	}
	if strings.ContainsAny(req.Subject, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "subject must not contain line breaks")
	}
	subject := strings.TrimSpace(req.Subject)
	if subject == "" {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "subject is required")
	}
	if strings.ContainsAny(req.Name, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "name must not contain line breaks")
	}
	if strings.ContainsAny(req.PreviewText, "\r\n") {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "preview_text must not contain line breaks")
	}
	if strings.TrimSpace(req.HTML) == "" {
		return nil, infraerrors.BadRequest("INVALID_BATCH_REQUEST", "html content is required")
	}

	_, _, cfg, err := s.requireClient(ctx)
	if err != nil {
		return nil, err
	}
	fromHeader, replyTo, err := resolveBroadcastSenderOverride(cfg, req.FromEmail, req.FromName, req.ReplyTo)
	if err != nil {
		return nil, err
	}
	secret, err := s.marketingUnsubscribeSecret(ctx)
	if err != nil {
		return nil, err
	}

	days := clampBroadcastRecentDays(req.Days)
	limit := clampDirectBatchLimit(req.Limit)

	users, err := s.collectMatchingUsers(ctx, filter, req.GroupID, days)
	if err != nil {
		return nil, err
	}
	unsubSet, err := s.loadUnsubscribedSet(ctx)
	if err != nil {
		return nil, err
	}

	candidates, _ := buildSyncCandidates(users)
	recipients := make([]syncCandidate, 0, min(len(candidates), limit))
	skippedUnsub := 0
	skippedInvalid := 0
	for _, cand := range candidates {
		if !cand.Valid {
			skippedInvalid++
			continue
		}
		if _, optedOut := unsubSet[cand.Email]; optedOut {
			skippedUnsub++
			continue
		}
		if len(recipients) >= limit {
			break
		}
		recipients = append(recipients, cand)
	}

	previewText := sanitizeDisplayName(req.PreviewText)
	htmlTemplate := ensureBroadcastUnsubscribeHTML(injectBroadcastPreheaderHTML(req.HTML, previewText))
	textTemplate := ensureBroadcastUnsubscribeText(req.Text)

	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = subject
	}

	return &preparedDirectBatch{
		name:                name,
		filter:              filter,
		subject:             subject,
		fromHeader:          fromHeader,
		replyTo:             replyTo,
		htmlTemplate:        htmlTemplate,
		textTemplate:        textTemplate,
		publicBaseURL:       cfg.PublicBaseURL,
		unsubSecret:         secret,
		apiKey:              cfg.APIKey,
		recipients:          recipients,
		skippedUnsubscribed: skippedUnsub,
		skippedInvalid:      skippedInvalid,
	}, nil
}

// StartDirectBatchJob validates inputs, resolves matching non-unsubscribed recipients,
// and launches an asynchronous background job calling Resend POST /emails/batch in chunks of 100.
func (s *ResendBroadcastService) StartDirectBatchJob(ctx context.Context, req *DirectBatchSendRequest) (*DirectBatchJob, error) {
	s.batchMu.RLock()
	if s.activeBatchJobID != "" {
		if active, ok := s.batchJobs[s.activeBatchJobID]; ok && active.snapshot.Status == SyncJobStatusRunning {
			activeID := active.snapshot.JobID
			s.batchMu.RUnlock()
			return nil, infraerrors.Conflict(
				"DIRECT_BATCH_ALREADY_RUNNING",
				fmt.Sprintf("A direct batch email send (%s) is already running. Wait for it to finish or cancel it first.", activeID),
			)
		}
	}
	s.batchMu.RUnlock()

	prep, err := s.prepareDirectBatch(ctx, req)
	if err != nil {
		return nil, err
	}

	nowStr := s.now().UTC().Format(time.RFC3339)
	jobID := newDirectBatchJobID()
	batchesTotal := 0
	if len(prep.recipients) > 0 {
		batchesTotal = (len(prep.recipients) + ResendMaxBatchSize - 1) / ResendMaxBatchSize
	}

	initial := DirectBatchJob{
		JobID:               jobID,
		Status:              SyncJobStatusRunning,
		Name:                prep.name,
		Subject:             prep.subject,
		AudienceFilter:      prep.filter,
		TotalMatched:        len(prep.recipients),
		Processed:           0,
		Sent:                0,
		Failed:              0,
		SkippedUnsubscribed: prep.skippedUnsubscribed,
		SkippedInvalid:      prep.skippedInvalid,
		BatchesTotal:        batchesTotal,
		BatchesCompleted:    0,
		Errors:              []string{},
		StartedAt:           nowStr,
	}

	if len(prep.recipients) == 0 {
		initial.Status = SyncJobStatusCompleted
		initial.FinishedAt = nowStr
		s.batchMu.Lock()
		s.recordDirectBatchJobLocked(jobID, &directBatchJobEntry{snapshot: cloneDirectBatchJob(initial)})
		s.latestBatchJobID = jobID
		s.batchMu.Unlock()
		return &initial, nil
	}

	jobCtx, cancel := context.WithTimeout(context.Background(), directBatchMaxDuration)
	entry := &directBatchJobEntry{
		snapshot: cloneDirectBatchJob(initial),
		cancel:   cancel,
	}

	s.batchMu.Lock()
	if s.activeBatchJobID != "" {
		if active, ok := s.batchJobs[s.activeBatchJobID]; ok && active.snapshot.Status == SyncJobStatusRunning {
			activeID := active.snapshot.JobID
			s.batchMu.Unlock()
			cancel()
			return nil, infraerrors.Conflict(
				"DIRECT_BATCH_ALREADY_RUNNING",
				fmt.Sprintf("A direct batch email send (%s) is already running. Wait for it to finish or cancel it first.", activeID),
			)
		}
	}
	s.recordDirectBatchJobLocked(jobID, entry)
	s.activeBatchJobID = jobID
	s.latestBatchJobID = jobID
	s.batchMu.Unlock()

	go s.runDirectBatchJob(jobCtx, jobID, prep, cancel)

	out := cloneDirectBatchJob(initial)
	return &out, nil
}

func (s *ResendBroadcastService) recordDirectBatchJobLocked(jobID string, entry *directBatchJobEntry) {
	if s.batchJobs == nil {
		s.batchJobs = make(map[string]*directBatchJobEntry)
	}
	s.batchJobs[jobID] = entry
	s.batchJobOrder = append(s.batchJobOrder, jobID)
	for len(s.batchJobOrder) > directBatchMaxRetainedJobs {
		evictID := s.batchJobOrder[0]
		s.batchJobOrder = s.batchJobOrder[1:]
		if evictID != s.activeBatchJobID && evictID != s.latestBatchJobID {
			delete(s.batchJobs, evictID)
		}
	}
}

func (s *ResendBroadcastService) runDirectBatchJob(
	ctx context.Context,
	jobID string,
	prep *preparedDirectBatch,
	cancel context.CancelFunc,
) {
	defer cancel()

	client, lastStatus := s.newClient(prep.apiKey)
	total := len(prep.recipients)
	sent := 0
	failed := 0
	processed := 0
	batchesCompleted := 0
	errMsgs := make([]string, 0, directBatchMaxErrors)

	var fatalErr error
	var fatalReason string

	for offset := 0; offset < total; offset += ResendMaxBatchSize {
		if ctx.Err() != nil {
			break
		}
		if offset > 0 {
			if err := s.sleep(ctx, s.minInterval); err != nil {
				break
			}
		}

		end := offset + ResendMaxBatchSize
		if end > total {
			end = total
		}
		chunk := prep.recipients[offset:end]
		batchReqs := make([]*resend.SendEmailRequest, 0, len(chunk))
		for _, recipient := range chunk {
			unsubURL := buildMarketingUnsubscribeURL(prep.publicBaseURL, prep.unsubSecret, recipient.Email)
			renderedHTML := renderDirectBatchRecipientContent(prep.htmlTemplate, recipient.FirstName, unsubURL)
			renderedText := ""
			if prep.textTemplate != "" {
				renderedText = renderDirectBatchRecipientContent(prep.textTemplate, recipient.FirstName, unsubURL)
			}
			headers := map[string]string{
				"List-Unsubscribe":      "<" + unsubURL + ">",
				"List-Unsubscribe-Post": "List-Unsubscribe=One-Click",
			}
			batchReqs = append(batchReqs, &resend.SendEmailRequest{
				From:    prep.fromHeader,
				To:      []string{recipient.Email},
				ReplyTo: prep.replyTo,
				Subject: prep.subject,
				Html:    renderedHTML,
				Text:    renderedText,
				Headers: headers,
			})
		}

		_, err := callResendWithRetry(ctx, s, lastStatus, prep.apiKey, func() (*resend.BatchEmailResponse, error) {
			return client.Batch.SendWithContext(ctx, batchReqs)
		})

		processed += len(chunk)
		batchesCompleted++
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				break
			}
			failed += len(chunk)
			if len(errMsgs) < directBatchMaxErrors {
				errMsgs = append(errMsgs, fmt.Sprintf("Batch %d (%d recipients): %s", batchesCompleted, len(chunk), redactBroadcastErrorText(err.Error(), prep.apiKey)))
			}
			// Abort immediately on invalid API key / unauthorized sender errors instead of hammering remaining batches.
			var appErr *infraerrors.ApplicationError
			if errors.As(err, &appErr) && (appErr.Code == 401 || appErr.Code == 403) {
				fatalErr = err
				fatalReason = appErr.Reason
				break
			}
		} else {
			sent += len(chunk)
		}

		s.batchMu.Lock()
		if entry, ok := s.batchJobs[jobID]; ok && entry.snapshot.Status == SyncJobStatusRunning {
			entry.snapshot.Processed = processed
			entry.snapshot.Sent = sent
			entry.snapshot.Failed = failed
			entry.snapshot.BatchesCompleted = batchesCompleted
			entry.snapshot.Errors = append([]string(nil), errMsgs...)
		}
		s.batchMu.Unlock()
	}

	finishedAt := s.now().UTC().Format(time.RFC3339)

	s.batchMu.Lock()
	defer s.batchMu.Unlock()
	if s.activeBatchJobID == jobID {
		s.activeBatchJobID = ""
	}
	entry, ok := s.batchJobs[jobID]
	if !ok {
		return
	}
	entry.snapshot.Processed = processed
	entry.snapshot.Sent = sent
	entry.snapshot.Failed = failed
	entry.snapshot.BatchesCompleted = batchesCompleted
	entry.snapshot.Errors = append([]string(nil), errMsgs...)
	entry.snapshot.FinishedAt = finishedAt
	entry.cancel = nil

	if entry.snapshot.Status == SyncJobStatusCancelled || errors.Is(ctx.Err(), context.Canceled) {
		entry.snapshot.Status = SyncJobStatusCancelled
		return
	}
	if fatalErr != nil {
		entry.snapshot.Status = SyncJobStatusFailed
		entry.snapshot.ErrorMessage = redactBroadcastErrorText(fatalErr.Error(), prep.apiKey)
		entry.snapshot.ErrorReason = fatalReason
		return
	}
	if ctx.Err() != nil {
		entry.snapshot.Status = SyncJobStatusFailed
		entry.snapshot.ErrorMessage = redactBroadcastErrorText(ctx.Err().Error(), prep.apiKey)
		return
	}
	entry.snapshot.Status = SyncJobStatusCompleted
}

// GetDirectBatchJob returns a snapshot of a specific direct batch send job.
func (s *ResendBroadcastService) GetDirectBatchJob(rawJobID string) (*DirectBatchJob, error) {
	jobID := strings.TrimSpace(rawJobID)
	if jobID == "" {
		return nil, infraerrors.BadRequest("INVALID_JOB_ID", "job_id is required")
	}
	s.batchMu.RLock()
	defer s.batchMu.RUnlock()
	entry, ok := s.batchJobs[jobID]
	if !ok {
		return nil, infraerrors.NotFound("DIRECT_BATCH_JOB_NOT_FOUND", "direct batch job not found")
	}
	out := cloneDirectBatchJob(entry.snapshot)
	return &out, nil
}

// GetLatestDirectBatchJob returns the currently running or most recent direct batch job, or nil.
func (s *ResendBroadcastService) GetLatestDirectBatchJob() *DirectBatchJob {
	s.batchMu.RLock()
	defer s.batchMu.RUnlock()
	id := s.activeBatchJobID
	if id == "" {
		id = s.latestBatchJobID
	}
	if id == "" {
		return nil
	}
	entry, ok := s.batchJobs[id]
	if !ok {
		return nil
	}
	out := cloneDirectBatchJob(entry.snapshot)
	return &out
}

// ListDirectBatchJobs returns retained direct batch send jobs in newest-first order.
func (s *ResendBroadcastService) ListDirectBatchJobs() []DirectBatchJob {
	s.batchMu.RLock()
	defer s.batchMu.RUnlock()
	items := make([]DirectBatchJob, 0, len(s.batchJobOrder))
	for i := len(s.batchJobOrder) - 1; i >= 0; i-- {
		if entry, ok := s.batchJobs[s.batchJobOrder[i]]; ok {
			items = append(items, cloneDirectBatchJob(entry.snapshot))
		}
	}
	return items
}

// CancelDirectBatchJob cancels a running direct batch send job cleanly.
func (s *ResendBroadcastService) CancelDirectBatchJob(rawJobID string) (*DirectBatchJob, error) {
	jobID := strings.TrimSpace(rawJobID)
	if jobID == "" {
		return nil, infraerrors.BadRequest("INVALID_JOB_ID", "job_id is required")
	}
	s.batchMu.Lock()
	entry, ok := s.batchJobs[jobID]
	if !ok {
		s.batchMu.Unlock()
		return nil, infraerrors.NotFound("DIRECT_BATCH_JOB_NOT_FOUND", "direct batch job not found")
	}
	cancel := entry.cancel
	if entry.snapshot.Status == SyncJobStatusRunning {
		entry.snapshot.Status = SyncJobStatusCancelled
		entry.snapshot.FinishedAt = s.now().UTC().Format(time.RFC3339)
		if s.activeBatchJobID == jobID {
			s.activeBatchJobID = ""
		}
	}
	out := cloneDirectBatchJob(entry.snapshot)
	s.batchMu.Unlock()

	if cancel != nil {
		cancel()
	}
	return &out, nil
}

func newDirectBatchJobID() string {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("batch_%d", time.Now().UnixNano())
	}
	return "batch_" + hex.EncodeToString(raw[:])
}

func cloneDirectBatchJob(src DirectBatchJob) DirectBatchJob {
	dst := src
	if src.Errors != nil {
		dst.Errors = append([]string(nil), src.Errors...)
	} else {
		dst.Errors = []string{}
	}
	return dst
}
