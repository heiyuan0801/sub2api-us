package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	videoRelayReconcileLeaderLockKey    = "video_relay:reconcile:leader"
	videoRelayReconcileLeaderLockTTL    = 2 * time.Minute
	videoRelayReconcileDefaultInterval  = 15 * time.Second
	videoRelayReconcileBatchLimit       = 32
	videoRelayReconcileInitialDelay     = 30 * time.Second
	videoRelayReconcileExpediteDelay    = 10 * time.Second
	videoRelayReconcileProvisionalGrace = 30 * time.Minute
	videoRelayReconcileMaxAge           = 24 * time.Hour
	videoRelayReconcileTaskTimeout      = 15 * time.Second
	videoRelayReconcileNotFoundLimit    = 3
)

// VideoRelayPendingIndexCache is an optional GatewayCache capability for tracking
// unsettled AI Video relay tasks so background reconciliation can settle jobs that
// clients never poll through final usage (or downloaded while usage was provisional).
type VideoRelayPendingIndexCache interface {
	IsGrokVideoBilled(ctx context.Context, key string) (bool, error)
	UpsertVideoRelayReconcileTask(ctx context.Context, key string, payload []byte, nextCheckAt time.Time, ttl time.Duration) error
	ListDueVideoRelayReconcileTasks(ctx context.Context, now time.Time, limit int64) ([]string, error)
	GetVideoRelayReconcileTask(ctx context.Context, key string) ([]byte, error)
	RemoveVideoRelayReconcileTask(ctx context.Context, key string) error
}

// VideoRelayReconcileTask captures the full create-time attribution needed to
// poll upstream status and settle an unpolled AI Video relay job identically
// to the live gateway handler.
type VideoRelayReconcileTask struct {
	TaskKey                string    `json:"task_key"`
	UserID                 int64     `json:"user_id"`
	APIKeyID               int64     `json:"api_key_id"`
	GroupID                int64     `json:"group_id,omitempty"`
	AccountID              int64     `json:"account_id"`
	SubscriptionID         int64     `json:"subscription_id,omitempty"`
	QuotaPlatform          string    `json:"quota_platform,omitempty"`
	InboundEndpoint        string    `json:"inbound_endpoint,omitempty"`
	UpstreamEndpoint       string    `json:"upstream_endpoint,omitempty"`
	Model                  string    `json:"model"`
	BillingModel           string    `json:"billing_model,omitempty"`
	UpstreamModel          string    `json:"upstream_model,omitempty"`
	OriginalModel          string    `json:"original_model,omitempty"`
	ChannelMappedModel     string    `json:"channel_mapped_model,omitempty"`
	VideoResolution        string    `json:"video_resolution,omitempty"`
	VideoDurationSeconds   int       `json:"video_duration_seconds,omitempty"`
	VideoHasReferenceVideo bool      `json:"video_has_reference_video,omitempty"`
	UserAgent              string    `json:"user_agent,omitempty"`
	IPAddress              string    `json:"ip_address,omitempty"`
	SessionID              string    `json:"session_id,omitempty"`
	PricingAt              time.Time `json:"pricing_at,omitempty"`
	CreatedAt              time.Time `json:"created_at"`
	FirstCompletedAt       time.Time `json:"first_completed_at,omitempty"`
	Attempts               int       `json:"attempts,omitempty"`
	NotFoundCount          int       `json:"not_found_count,omitempty"`
}

func (s *OpenAIGatewayService) videoRelayPendingIndexCache() (VideoRelayPendingIndexCache, bool) {
	if s == nil || s.cache == nil {
		return nil, false
	}
	idx, ok := s.cache.(VideoRelayPendingIndexCache)
	return idx, ok
}

// IsGrokVideoBillingClaimed reports whether the one-shot billing claim key is
// already set in cache. Returns (false, nil) when the optional check is unavailable.
func (s *OpenAIGatewayService) IsGrokVideoBillingClaimed(
	ctx context.Context,
	requestID string,
	userID, apiKeyID int64,
) (bool, error) {
	idx, ok := s.videoRelayPendingIndexCache()
	if !ok {
		return false, nil
	}
	key := grokVideoPendingBillingKey(requestID, userID, apiKeyID)
	if key == "" {
		return false, nil
	}
	return idx.IsGrokVideoBilled(ctx, key)
}

// EnqueueVideoRelayReconcileTask registers an accepted AI Video relay task for
// background reconciliation if the client never polls it to final usage.
func (s *OpenAIGatewayService) EnqueueVideoRelayReconcileTask(
	ctx context.Context,
	task VideoRelayReconcileTask,
	nextCheckAt time.Time,
) error {
	idx, ok := s.videoRelayPendingIndexCache()
	if !ok {
		return nil
	}
	task.TaskKey = VideoRelayTaskKey(task.TaskKey)
	key := grokVideoPendingBillingKey(task.TaskKey, task.UserID, task.APIKeyID)
	if key == "" || task.AccountID <= 0 {
		return nil
	}
	now := time.Now().UTC()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	if task.PricingAt.IsZero() {
		task.PricingAt = task.CreatedAt
	}
	if nextCheckAt.IsZero() {
		nextCheckAt = task.CreatedAt.Add(videoRelayReconcileInitialDelay)
	}
	payload, err := json.Marshal(task)
	if err != nil {
		return err
	}
	return idx.UpsertVideoRelayReconcileTask(ctx, key, payload, nextCheckAt, videoRelayReconcileMaxAge)
}

// ExpediteVideoRelayReconcileTask moves an existing pending reconciliation task
// forward (e.g. after /content was downloaded while usage was still provisional)
// so background settlement captures final usage promptly.
func (s *OpenAIGatewayService) ExpediteVideoRelayReconcileTask(
	ctx context.Context,
	requestID string,
	userID, apiKeyID int64,
	markCompleted bool,
) error {
	idx, ok := s.videoRelayPendingIndexCache()
	if !ok {
		return nil
	}
	key := grokVideoPendingBillingKey(VideoRelayTaskKey(requestID), userID, apiKeyID)
	if key == "" {
		return nil
	}
	raw, err := idx.GetVideoRelayReconcileTask(ctx, key)
	if err != nil || len(raw) == 0 {
		return err
	}
	var task VideoRelayReconcileTask
	if err := json.Unmarshal(raw, &task); err != nil {
		return nil
	}
	now := time.Now().UTC()
	if markCompleted && task.FirstCompletedAt.IsZero() {
		task.FirstCompletedAt = now
	}
	updated, err := json.Marshal(task)
	if err != nil {
		return err
	}
	ttl := remainingVideoRelayReconcileTTL(task.CreatedAt, now)
	return idx.UpsertVideoRelayReconcileTask(ctx, key, updated, now.Add(videoRelayReconcileExpediteDelay), ttl)
}

// RemoveVideoRelayReconcileTask clears a settled or terminally failed task from
// the background reconciliation index.
func (s *OpenAIGatewayService) RemoveVideoRelayReconcileTask(
	ctx context.Context,
	requestID string,
	userID, apiKeyID int64,
) error {
	idx, ok := s.videoRelayPendingIndexCache()
	if !ok {
		return nil
	}
	key := grokVideoPendingBillingKey(VideoRelayTaskKey(requestID), userID, apiKeyID)
	if key == "" {
		return nil
	}
	return idx.RemoveVideoRelayReconcileTask(ctx, key)
}

func remainingVideoRelayReconcileTTL(createdAt, now time.Time) time.Duration {
	if createdAt.IsZero() {
		return videoRelayReconcileMaxAge
	}
	rem := videoRelayReconcileMaxAge - now.Sub(createdAt)
	if rem < time.Minute {
		return time.Minute
	}
	return rem
}

// VideoRelayReconcilerService periodically polls unsettled AI Video relay tasks
// that clients did not poll to final usage (including tasks downloaded while
// upstream usage was still provisional) and executes one-shot billing.
type VideoRelayReconcilerService struct {
	gateway       *OpenAIGatewayService
	accountRepo   AccountRepository
	apiKeyRepo    APIKeyRepository
	apiKeyService APIKeyQuotaUpdater
	userRepo      UserRepository
	groupRepo     GroupRepository
	userSubRepo   UserSubscriptionRepository

	interval               time.Duration
	provisionalGraceWindow time.Duration
	maxTaskAge             time.Duration
	nowFn                  func() time.Time

	lockCache  LeaderLockCache
	db         *sql.DB
	instanceID string

	stopCh   chan struct{}
	stopOnce sync.Once
	wg       sync.WaitGroup
}

func NewVideoRelayReconcilerService(
	gateway *OpenAIGatewayService,
	accountRepo AccountRepository,
	apiKeyRepo APIKeyRepository,
	apiKeyService APIKeyQuotaUpdater,
	userRepo UserRepository,
	groupRepo GroupRepository,
	userSubRepo UserSubscriptionRepository,
	interval time.Duration,
) *VideoRelayReconcilerService {
	if interval <= 0 {
		interval = videoRelayReconcileDefaultInterval
	}
	return &VideoRelayReconcilerService{
		gateway:                gateway,
		accountRepo:            accountRepo,
		apiKeyRepo:             apiKeyRepo,
		apiKeyService:          apiKeyService,
		userRepo:               userRepo,
		groupRepo:              groupRepo,
		userSubRepo:            userSubRepo,
		interval:               interval,
		provisionalGraceWindow: videoRelayReconcileProvisionalGrace,
		maxTaskAge:             videoRelayReconcileMaxAge,
		nowFn:                  func() time.Time { return time.Now().UTC() },
		instanceID:             uuid.NewString(),
		stopCh:                 make(chan struct{}),
	}
}

func (s *VideoRelayReconcilerService) SetLeaderLock(lockCache LeaderLockCache, db *sql.DB) {
	if s == nil {
		return
	}
	s.lockCache = lockCache
	s.db = db
}

func (s *VideoRelayReconcilerService) Start() {
	if s == nil || s.gateway == nil || s.interval <= 0 {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				s.runCycle()
			case <-s.stopCh:
				return
			}
		}
	}()
}

func (s *VideoRelayReconcilerService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
	s.wg.Wait()
}

func (s *VideoRelayReconcilerService) now() time.Time {
	if s != nil && s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now().UTC()
}

func (s *VideoRelayReconcilerService) runCycle() {
	lockCtx, lockCancel := context.WithTimeout(context.Background(), 2*time.Second)
	release, ok := tryAcquireSingletonLeaderLock(
		lockCtx, s.lockCache, s.db,
		videoRelayReconcileLeaderLockKey, s.instanceID, videoRelayReconcileLeaderLockTTL,
	)
	lockCancel()
	if !ok {
		return
	}
	defer release()

	ctx, cancel := context.WithTimeout(context.Background(), videoRelayReconcileLeaderLockTTL-15*time.Second)
	defer cancel()
	if settled := s.ReconcileOnce(ctx); settled > 0 {
		slog.Info("video_relay_reconciler.cycle_settled", "count", settled)
	}
}

// ReconcileOnce processes up to one batch of due pending AI Video relay tasks
// and returns the number of tasks settled in this pass.
func (s *VideoRelayReconcilerService) ReconcileOnce(ctx context.Context) int {
	if s == nil || s.gateway == nil {
		return 0
	}
	idx, ok := s.gateway.videoRelayPendingIndexCache()
	if !ok {
		return 0
	}
	now := s.now()
	keys, err := idx.ListDueVideoRelayReconcileTasks(ctx, now, videoRelayReconcileBatchLimit)
	if err != nil {
		slog.Warn("video_relay_reconciler.list_due_failed", "error", err)
		return 0
	}
	settled := 0
	for _, key := range keys {
		if ctx.Err() != nil {
			break
		}
		if s.reconcileOne(ctx, idx, key) {
			settled++
		}
	}
	return settled
}

func (s *VideoRelayReconcilerService) reconcileOne(ctx context.Context, idx VideoRelayPendingIndexCache, key string) bool {
	// Skip upstream calls completely when live client polling already claimed billing.
	if billed, err := idx.IsGrokVideoBilled(ctx, key); err == nil && billed {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}

	raw, err := idx.GetVideoRelayReconcileTask(ctx, key)
	if err != nil {
		slog.Warn("video_relay_reconciler.load_task_failed", "key", key, "error", err)
		return false
	}
	if len(raw) == 0 {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}

	var task VideoRelayReconcileTask
	if err := json.Unmarshal(raw, &task); err != nil {
		slog.Warn("video_relay_reconciler.decode_task_failed", "key", key, "error", err)
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}
	task.TaskKey = VideoRelayTaskKey(task.TaskKey)
	now := s.now()
	maxAge := s.maxTaskAge
	if maxAge <= 0 {
		maxAge = videoRelayReconcileMaxAge
	}
	if !task.CreatedAt.IsZero() && now.Sub(task.CreatedAt) > maxAge {
		slog.Warn("video_relay_reconciler.task_expired",
			"task_key", task.TaskKey,
			"user_id", task.UserID,
			"api_key_id", task.APIKeyID,
			"model", task.Model,
		)
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}

	if s.accountRepo == nil || task.AccountID <= 0 {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}
	account, err := s.accountRepo.GetByID(ctx, task.AccountID)
	if err != nil {
		if errors.Is(err, ErrAccountNotFound) {
			slog.Warn("video_relay_reconciler.account_missing", "task_key", task.TaskKey, "account_id", task.AccountID)
			_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
			return false
		}
		s.reschedule(ctx, idx, key, &task, now, false)
		return false
	}

	pollCtx, pollCancel := context.WithTimeout(ctx, videoRelayReconcileTaskTimeout)
	statusResult, httpStatus, fetchErr := s.gateway.FetchVideoRelayStatus(pollCtx, account, task.TaskKey)
	pollCancel()
	if fetchErr != nil {
		if httpStatus == http.StatusNotFound {
			task.NotFoundCount++
			if task.NotFoundCount >= videoRelayReconcileNotFoundLimit &&
				(task.CreatedAt.IsZero() || now.Sub(task.CreatedAt) >= 5*time.Minute) {
				slog.Warn("video_relay_reconciler.upstream_task_not_found",
					"task_key", task.TaskKey,
					"account_id", task.AccountID,
					"not_found_count", task.NotFoundCount,
				)
				_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
				return false
			}
		} else {
			slog.Warn("video_relay_reconciler.status_fetch_failed",
				"task_key", task.TaskKey,
				"account_id", task.AccountID,
				"http_status", httpStatus,
				"error", fetchErr,
			)
		}
		s.reschedule(ctx, idx, key, &task, now, !task.FirstCompletedAt.IsZero())
		return false
	}
	task.NotFoundCount = 0

	if statusResult == nil {
		s.reschedule(ctx, idx, key, &task, now, !task.FirstCompletedAt.IsZero())
		return false
	}
	if statusResult.VideoTerminalFailed {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}

	billingModel := firstNonEmpty(statusResult.BillingModel, statusResult.Model, task.BillingModel, task.Model, task.OriginalModel)
	isCompleted := statusResult.VideoCompleted || statusResult.VideoCount > 0
	if !isCompleted {
		s.reschedule(ctx, idx, key, &task, now, false)
		return false
	}

	finalConfirmed := statusResult.VideoCount > 0 && IsVideoRelayFinalUsageConfirmed(
		billingModel,
		task.VideoHasReferenceVideo,
		statusResult.VideoUsageState,
		statusResult.VideoHasUsage,
		statusResult.VideoReferenceSeconds,
	)
	if !finalConfirmed {
		if task.FirstCompletedAt.IsZero() {
			task.FirstCompletedAt = now
		}
		grace := s.provisionalGraceWindow
		if grace <= 0 {
			grace = videoRelayReconcileProvisionalGrace
		}
		if now.Sub(task.FirstCompletedAt) < grace {
			s.reschedule(ctx, idx, key, &task, now, true)
			return false
		}
		slog.Warn("video_relay_reconciler.provisional_grace_elapsed_settling",
			"task_key", task.TaskKey,
			"model", billingModel,
			"usage_state", statusResult.VideoUsageState,
			"has_reference_video", task.VideoHasReferenceVideo,
			"reference_video_seconds", statusResult.VideoReferenceSeconds,
		)
	}

	return s.settleTask(ctx, idx, key, &task, account, statusResult, now)
}

func (s *VideoRelayReconcilerService) settleTask(
	ctx context.Context,
	idx VideoRelayPendingIndexCache,
	key string,
	task *VideoRelayReconcileTask,
	account *Account,
	statusResult *OpenAIForwardResult,
	now time.Time,
) bool {
	apiKey, user, subscription, quotaUpdater, err := s.resolveBillingSubject(ctx, task)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			slog.Warn("video_relay_reconciler.user_missing", "task_key", task.TaskKey, "user_id", task.UserID)
			_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
			return false
		}
		slog.Warn("video_relay_reconciler.resolve_subject_failed", "task_key", task.TaskKey, "error", err)
		s.reschedule(ctx, idx, key, task, now, true)
		return false
	}

	pending, _ := s.gateway.LoadGrokVideoPendingBilling(ctx, task.TaskKey, task.UserID, task.APIKeyID)
	claimed, err := s.gateway.ClaimGrokVideoBilling(ctx, task.TaskKey, task.UserID, task.APIKeyID)
	if err != nil {
		slog.Warn("video_relay_reconciler.claim_failed", "task_key", task.TaskKey, "error", err)
		s.reschedule(ctx, idx, key, task, now, true)
		return false
	}
	if !claimed {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return false
	}

	merged := buildVideoRelayReconcileBillingResult(task, pending, statusResult, now)
	quotaPlatform := strings.TrimSpace(task.QuotaPlatform)
	if quotaPlatform == "" {
		quotaPlatform = PlatformVideo
	}
	pricingAt := task.PricingAt
	if pricingAt.IsZero() {
		pricingAt = task.CreatedAt
	}

	recordCtx, cancel := context.WithTimeout(ctx, videoRelayReconcileTaskTimeout)
	recordErr := s.gateway.RecordUsage(recordCtx, &OpenAIRecordUsageInput{
		Result:             merged,
		APIKey:             apiKey,
		User:               user,
		Account:            account,
		Subscription:       subscription,
		InboundEndpoint:    firstNonEmpty(task.InboundEndpoint, "/v1/videos"),
		UpstreamEndpoint:   firstNonEmpty(task.UpstreamEndpoint, "/v1/videos"),
		UserAgent:          task.UserAgent,
		IPAddress:          task.IPAddress,
		SessionID:          task.SessionID,
		RequestPayloadHash: HashUsageRequestPayload([]byte(task.TaskKey)),
		APIKeyService:      quotaUpdater,
		QuotaPlatform:      quotaPlatform,
		PricingAt:          pricingAt,
		ChannelUsageFields: ChannelUsageFields{
			OriginalModel:      firstNonEmpty(task.OriginalModel, merged.Model),
			ChannelMappedModel: firstNonEmpty(task.ChannelMappedModel, merged.BillingModel, merged.Model),
		},
	})
	cancel()
	if recordErr != nil {
		releaseCtx, releaseCancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		_ = s.gateway.ReleaseGrokVideoBilling(releaseCtx, task.TaskKey, task.UserID, task.APIKeyID)
		releaseCancel()
		slog.Warn("video_relay_reconciler.record_usage_failed",
			"task_key", task.TaskKey,
			"user_id", task.UserID,
			"error", recordErr,
		)
		s.reschedule(ctx, idx, key, task, now, true)
		return false
	}

	_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
	return true
}

func (s *VideoRelayReconcilerService) resolveBillingSubject(
	ctx context.Context,
	task *VideoRelayReconcileTask,
) (*APIKey, *User, *UserSubscription, APIKeyQuotaUpdater, error) {
	var apiKey *APIKey
	var quotaUpdater APIKeyQuotaUpdater
	if s.apiKeyRepo != nil && task.APIKeyID > 0 {
		loaded, err := s.apiKeyRepo.GetByID(ctx, task.APIKeyID)
		if err != nil && !errors.Is(err, ErrAPIKeyNotFound) {
			return nil, nil, nil, nil, err
		}
		if err == nil && loaded != nil {
			apiKey = loaded
			quotaUpdater = s.apiKeyService
		}
	}

	var user *User
	if apiKey != nil && apiKey.User != nil {
		user = apiKey.User
	} else if s.userRepo != nil && task.UserID > 0 {
		loadedUser, err := s.userRepo.GetByID(ctx, task.UserID)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		user = loadedUser
	}
	if user == nil {
		return nil, nil, nil, nil, ErrUserNotFound
	}

	if apiKey == nil {
		apiKey = &APIKey{
			ID:     task.APIKeyID,
			UserID: user.ID,
			User:   user,
		}
		if task.GroupID > 0 {
			gid := task.GroupID
			apiKey.GroupID = &gid
		}
	} else if apiKey.User == nil {
		apiKey.User = user
	}

	if apiKey.Group == nil {
		groupID := task.GroupID
		if groupID <= 0 && apiKey.GroupID != nil {
			groupID = *apiKey.GroupID
		}
		if groupID > 0 && s.groupRepo != nil {
			group, err := s.groupRepo.GetByID(ctx, groupID)
			if err != nil && !errors.Is(err, ErrGroupNotFound) {
				return nil, nil, nil, nil, err
			}
			if group != nil {
				gid := group.ID
				apiKey.GroupID = &gid
				apiKey.Group = group
			}
		}
	}

	var subscription *UserSubscription
	if task.SubscriptionID > 0 && s.userSubRepo != nil {
		sub, err := s.userSubRepo.GetByID(ctx, task.SubscriptionID)
		if err == nil {
			subscription = sub
		}
	}

	return apiKey, user, subscription, quotaUpdater, nil
}

func buildVideoRelayReconcileBillingResult(
	task *VideoRelayReconcileTask,
	pending *GrokVideoPendingBilling,
	statusResult *OpenAIForwardResult,
	now time.Time,
) *OpenAIForwardResult {
	merged := *statusResult
	if pending != nil {
		if strings.TrimSpace(merged.Model) == "" {
			merged.Model = firstNonEmpty(pending.Model, pending.BillingModel, pending.OriginalModel)
		}
		if strings.TrimSpace(merged.BillingModel) == "" {
			merged.BillingModel = firstNonEmpty(pending.BillingModel, pending.Model, merged.Model)
		}
		if strings.TrimSpace(merged.UpstreamModel) == "" {
			merged.UpstreamModel = pending.UpstreamModel
		}
		if strings.TrimSpace(merged.VideoResolution) == "" {
			merged.VideoResolution = pending.VideoResolution
		}
		if merged.VideoDurationSeconds <= 0 {
			merged.VideoDurationSeconds = pending.VideoDurationSeconds
		}
		if merged.VideoReferenceSeconds <= 0 {
			merged.VideoReferenceSeconds = pending.VideoReferenceSeconds
		}
		if !merged.VideoHasReferenceVideo {
			merged.VideoHasReferenceVideo = pending.VideoHasReferenceVideo
		}
	}
	if task != nil {
		if strings.TrimSpace(merged.Model) == "" {
			merged.Model = firstNonEmpty(task.Model, task.BillingModel, task.OriginalModel)
		}
		if strings.TrimSpace(merged.BillingModel) == "" {
			merged.BillingModel = firstNonEmpty(task.BillingModel, task.Model, merged.Model)
		}
		if strings.TrimSpace(merged.UpstreamModel) == "" {
			merged.UpstreamModel = task.UpstreamModel
		}
		if strings.TrimSpace(merged.VideoResolution) == "" {
			merged.VideoResolution = task.VideoResolution
		}
		if merged.VideoDurationSeconds <= 0 {
			merged.VideoDurationSeconds = task.VideoDurationSeconds
		}
		if !merged.VideoHasReferenceVideo {
			merged.VideoHasReferenceVideo = task.VideoHasReferenceVideo
		}
	}
	if strings.TrimSpace(merged.Model) == "" {
		merged.Model = "video"
	}
	if strings.TrimSpace(merged.BillingModel) == "" {
		merged.BillingModel = merged.Model
	}
	merged.RequestID = StableGrokVideoBillingRequestID(task.TaskKey)
	merged.ResponseID = task.TaskKey
	merged.VideoCount = 1
	merged.ImageCount = 0
	merged.VideoResolution = NormalizeVideoBillingResolutionForModel(merged.BillingModel, merged.VideoResolution)
	merged.VideoDurationSeconds = NormalizeVideoBillingDurationSecondsForModel(merged.BillingModel, merged.VideoDurationSeconds)
	if task != nil && !task.CreatedAt.IsZero() && now.After(task.CreatedAt) {
		merged.Duration = now.Sub(task.CreatedAt)
	}
	return &merged
}

func (s *VideoRelayReconcilerService) reschedule(
	ctx context.Context,
	idx VideoRelayPendingIndexCache,
	key string,
	task *VideoRelayReconcileTask,
	now time.Time,
	provisional bool,
) {
	// Avoid re-indexing if a concurrent live request settled while we polled upstream.
	if billed, err := idx.IsGrokVideoBilled(ctx, key); err == nil && billed {
		_ = idx.RemoveVideoRelayReconcileTask(ctx, key)
		return
	}
	task.Attempts++
	delay := nextVideoRelayReconcileDelay(task.Attempts, provisional)
	payload, err := json.Marshal(task)
	if err != nil {
		return
	}
	ttl := remainingVideoRelayReconcileTTL(task.CreatedAt, now)
	_ = idx.UpsertVideoRelayReconcileTask(ctx, key, payload, now.Add(delay), ttl)
}

func nextVideoRelayReconcileDelay(attempts int, provisional bool) time.Duration {
	if provisional {
		switch {
		case attempts <= 2:
			return 15 * time.Second
		case attempts <= 4:
			return 30 * time.Second
		default:
			return time.Minute
		}
	}
	switch {
	case attempts <= 2:
		return 30 * time.Second
	case attempts <= 4:
		return time.Minute
	case attempts <= 6:
		return 2 * time.Minute
	default:
		return 5 * time.Minute
	}
}
