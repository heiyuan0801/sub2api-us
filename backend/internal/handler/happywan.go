package handler

import (
	"context"
	"mime"
	"net/http"
	"strings"
	"time"

	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// HappyWanVideoSynthesis exposes Alibaba Bailian's asynchronous video generation
// endpoint (`POST /api/v1/services/aigc/video-generation/video-synthesis`) for Qwen
// and composite groups.
func (h *OpenAIGatewayHandler) HappyWanVideoSynthesis(c *gin.Context) {
	if c.GetHeader("Content-Type") != "" {
		mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
		if err != nil || mediaType != "application/json" {
			h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "HappyWan requires application/json")
			return
		}
	}
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key.Group == nil || (key.Group.Platform != service.PlatformQwen && key.Group.Platform != service.PlatformComposite) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "HappyWan requires a Qwen or composite group")
		return
	}
	setActualUpstreamEndpoint(c, EndpointHappyWanVideoSynthesis)
	h.handleGrokMedia(c, service.HappyWanEndpointCreate, "")
}

// HappyWanTask handles Alibaba Bailian asynchronous task status lookups
// (`GET /api/v1/tasks/:task_id`) and cancellation (`POST /api/v1/tasks/:task_id/cancel`).
func (h *OpenAIGatewayHandler) HappyWanTask(c *gin.Context) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	if !ok || key.Group == nil || (key.Group.Platform != service.PlatformQwen && key.Group.Platform != service.PlatformComposite) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "HappyWan requires a Qwen or composite group")
		return
	}
	endpoint := service.HappyWanEndpointStatus
	if c.Request.Method == http.MethodPost {
		endpoint = service.HappyWanEndpointCancel
	}
	setActualUpstreamEndpoint(c, EndpointHappyWanTasks)
	taskID := service.HappyWanTaskKey(c.Param("task_id"))
	h.handleGrokMedia(c, endpoint, taskID)
}

// prepareHappyWanCompletionBilling claims one-shot billing when a HappyWan task
// reports `output.task_status == "SUCCEEDED"`. HappyWan's status response includes
// exact billed duration (`usage.duration`, covering input+output video for edits/extends)
// and resolution (`usage.SR`), while omitting `model` — so resolution and duration prefer
// status usage and fall back to the create-time pending snapshot, while model comes from pending.
func prepareHappyWanCompletionBilling(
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
		reqLog.Warn("happywan.video_pending_billing_load_failed", zap.String("request_id", taskRequestID), zap.Error(loadErr))
	}
	if pending == nil && statusResult.VideoDurationSeconds <= 0 {
		reqLog.Error("happywan.video_billing_skipped_missing_pending",
			zap.String("request_id", taskRequestID),
			zap.String("reason", "no create-time snapshot and status has no usage.duration"),
		)
		return nil
	}
	claimed, err := h.gatewayService.ClaimGrokVideoBilling(ctx, taskRequestID, subject.UserID, apiKey.ID)
	if err != nil {
		reqLog.Warn("happywan.video_billing_claim_failed", zap.String("request_id", taskRequestID), zap.Error(err))
		return nil
	}
	if !claimed {
		reqLog.Debug("happywan.video_billing_already_claimed", zap.String("request_id", taskRequestID))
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
		// Prefer status-reported resolution (`usage.SR`) and duration (`usage.duration`);
		// fall back to create-time request snapshot only when omitted by upstream.
		if strings.TrimSpace(merged.VideoResolution) == "" {
			merged.VideoResolution = pending.VideoResolution
		}
		if merged.VideoDurationSeconds <= 0 {
			merged.VideoDurationSeconds = pending.VideoDurationSeconds
		}
	}
	if strings.TrimSpace(merged.Model) == "" {
		merged.Model = service.VideoPriceFamilyHappyWan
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
