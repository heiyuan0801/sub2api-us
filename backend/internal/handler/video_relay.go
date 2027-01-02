package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// VideoRelayGeneration handles standard OpenAI-compatible async video creation
// (`POST /v1/videos`, `POST /v1/videos/generations`) for aggregated AI Video groups.
func (h *OpenAIGatewayHandler) VideoRelayGeneration(c *gin.Context) {
	setActualUpstreamEndpoint(c, EndpointVideos)
	h.handleGrokMedia(c, service.VideoRelayEndpointCreate, "")
}

// VideoRelayStatus handles standard OpenAI-compatible async video task polling
// (`GET /v1/videos/:request_id`) for aggregated AI Video groups.
func (h *OpenAIGatewayHandler) VideoRelayStatus(c *gin.Context) {
	setActualUpstreamEndpoint(c, EndpointVideos)
	taskID := service.VideoRelayTaskKey(c.Param("request_id"))
	h.handleGrokMedia(c, service.VideoRelayEndpointStatus, taskID)
}

// VideoRelayContent streams completed video artifacts (`GET /v1/videos/:request_id/content`)
// directly from the task's bound upstream account for aggregated AI Video groups.
func (h *OpenAIGatewayHandler) VideoRelayContent(c *gin.Context) {
	setActualUpstreamEndpoint(c, EndpointVideos)
	taskID := service.VideoRelayTaskKey(c.Param("request_id"))
	h.handleGrokMedia(c, service.VideoRelayEndpointContent, taskID)
}

// HasVideoRelayTaskBinding reports whether requestID belongs to a task created through
// the aggregated AI Video relay (used to disambiguate composite-group lookups between
// Grok video tasks and AI Video relay tasks).
func (h *OpenAIGatewayHandler) HasVideoRelayTaskBinding(c *gin.Context, requestID string) bool {
	if h == nil || h.gatewayService == nil || c == nil {
		return false
	}
	taskKey := service.VideoRelayTaskKey(requestID)
	if taskKey == "" {
		return false
	}
	apiKey, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil {
		return false
	}
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		return false
	}
	accountID, err := h.gatewayService.ResolveGrokMediaVideoRequestAccount(
		c.Request.Context(), apiKey.GroupID, taskKey, subject.UserID, apiKey.ID,
	)
	return err == nil && accountID > 0
}

// prepareVideoRelayCompletionBilling claims one-shot billing when a video relay task
// reaches completed status (or on direct /content download when polling was skipped).
// Resolution, duration, and measured reference video seconds prefer upstream status
// usage and fall back to the create-time snapshot when omitted.
func prepareVideoRelayCompletionBilling(
	ctx context.Context,
	h *OpenAIGatewayHandler,
	reqLog *zap.Logger,
	apiKey *service.APIKey,
	subject middleware.AuthSubject,
	taskRequestID string,
	statusResult *service.OpenAIForwardResult,
) *service.OpenAIForwardResult {
	if h == nil || h.gatewayService == nil || apiKey == nil || statusResult == nil {
		return nil
	}
	if statusResult.VideoCount <= 0 {
		return nil
	}
	taskRequestID = strings.TrimSpace(firstNonEmptyString(taskRequestID, statusResult.ResponseID))
	if taskRequestID == "" {
		return nil
	}
	pending, loadErr := h.gatewayService.LoadGrokVideoPendingBilling(ctx, taskRequestID, subject.UserID, apiKey.ID)
	if loadErr != nil {
		reqLog.Warn("video_relay.pending_billing_load_failed", zap.String("request_id", taskRequestID), zap.Error(loadErr))
	}
	if pending == nil && statusResult.VideoDurationSeconds <= 0 {
		spec, hasSpec := service.LookupVideoModelSpec(firstNonEmptyString(statusResult.BillingModel, statusResult.Model))
		if !hasSpec || !spec.IsPerRequest() {
			reqLog.Error("video_relay.billing_skipped_missing_pending",
				zap.String("request_id", taskRequestID),
				zap.String("reason", "no create-time snapshot and status has no usage seconds"),
			)
			return nil
		}
	}
	claimed, err := h.gatewayService.ClaimGrokVideoBilling(ctx, taskRequestID, subject.UserID, apiKey.ID)
	if err != nil {
		reqLog.Warn("video_relay.billing_claim_failed", zap.String("request_id", taskRequestID), zap.Error(err))
		return nil
	}
	if !claimed {
		reqLog.Debug("video_relay.billing_already_claimed", zap.String("request_id", taskRequestID))
		return nil
	}

	merged := *statusResult
	if pending != nil {
		if strings.TrimSpace(merged.Model) == "" {
			merged.Model = firstNonEmptyString(pending.Model, pending.BillingModel, pending.OriginalModel)
		}
		if strings.TrimSpace(merged.BillingModel) == "" {
			merged.BillingModel = firstNonEmptyString(pending.BillingModel, pending.Model, merged.Model)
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
	if strings.TrimSpace(merged.Model) == "" {
		merged.Model = "video"
	}
	if strings.TrimSpace(merged.BillingModel) == "" {
		merged.BillingModel = merged.Model
	}
	merged.RequestID = service.StableGrokVideoBillingRequestID(taskRequestID)
	merged.ResponseID = taskRequestID
	if merged.VideoCount <= 0 {
		merged.VideoCount = 1
	}
	merged.ImageCount = 0
	merged.VideoResolution = service.NormalizeVideoBillingResolutionForModel(merged.BillingModel, merged.VideoResolution)
	merged.VideoDurationSeconds = service.NormalizeVideoBillingDurationSecondsForModel(merged.BillingModel, merged.VideoDurationSeconds)
	if pending != nil {
		if e2e := service.GrokVideoE2EDuration(pending.CreatedAt, time.Now()); e2e > 0 {
			merged.Duration = e2e
		}
	}
	return &merged
}

// Keep unused import check satisfied if http status codes are added later.
var _ = http.StatusOK
