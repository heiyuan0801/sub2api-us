package admin

import (
	"errors"
	"io"
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// EmailBroadcastHandler handles admin Resend Broadcasts, Segments, and Customer Sync endpoints.
type EmailBroadcastHandler struct {
	broadcastService *service.ResendBroadcastService
}

// NewEmailBroadcastHandler creates a new EmailBroadcastHandler.
func NewEmailBroadcastHandler(broadcastService *service.ResendBroadcastService) *EmailBroadcastHandler {
	return &EmailBroadcastHandler{
		broadcastService: broadcastService,
	}
}

type createBroadcastSegmentRequest struct {
	Name string `json:"name"`
}

type sendBroadcastRequest struct {
	ScheduledAt string `json:"scheduled_at"`
}

// GetConfig returns broadcast readiness and resolved broadcast sender settings.
// GET /api/v1/admin/email-broadcasts/config
func (h *EmailBroadcastHandler) GetConfig(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	cfg, err := h.broadcastService.GetConfig(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, cfg)
}

// ListSegments lists Resend Segments.
// GET /api/v1/admin/email-broadcasts/segments
func (h *EmailBroadcastHandler) ListSegments(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	list, err := h.broadcastService.ListSegments(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, list)
}

// CreateSegment creates a new Resend Segment.
// POST /api/v1/admin/email-broadcasts/segments
func (h *EmailBroadcastHandler) CreateSegment(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req createBroadcastSegmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	segment, err := h.broadcastService.CreateSegment(c.Request.Context(), req.Name)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, segment)
}

// DeleteSegment deletes a Resend Segment.
// DELETE /api/v1/admin/email-broadcasts/segments/:id
func (h *EmailBroadcastHandler) DeleteSegment(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	res, err := h.broadcastService.DeleteSegment(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// PreviewSync previews matching Sub2API customers for a sync filter.
// POST /api/v1/admin/email-broadcasts/sync/preview
func (h *EmailBroadcastHandler) PreviewSync(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.SyncContactsPreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.broadcastService.PreviewSync(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// SyncContacts starts an asynchronous background job to sync matching Sub2API customers
// to a Resend Segment and returns the initial job snapshot immediately.
// POST /api/v1/admin/email-broadcasts/sync
func (h *EmailBroadcastHandler) SyncContacts(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.SyncContactsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	job, err := h.broadcastService.StartSyncContactsJob(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if job.Status == service.SyncJobStatusRunning {
		response.Accepted(c, job)
		return
	}
	response.Success(c, job)
}

// GetSyncStatus returns the currently running or most recent contact sync job, or null if none.
// GET /api/v1/admin/email-broadcasts/sync/status
func (h *EmailBroadcastHandler) GetSyncStatus(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	response.Success(c, h.broadcastService.GetLatestSyncContactsJob())
}

// GetSyncJob returns the live progress/result of a specific contact sync job.
// GET /api/v1/admin/email-broadcasts/sync/jobs/:job_id
func (h *EmailBroadcastHandler) GetSyncJob(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	job, err := h.broadcastService.GetSyncContactsJob(c.Param("job_id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}

// CancelSyncJob cancels a running contact sync job cleanly.
// POST /api/v1/admin/email-broadcasts/sync/jobs/:job_id/cancel
func (h *EmailBroadcastHandler) CancelSyncJob(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	job, err := h.broadcastService.CancelSyncContactsJob(c.Param("job_id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}

// ListBroadcasts lists Resend Broadcasts.
// GET /api/v1/admin/email-broadcasts
func (h *EmailBroadcastHandler) ListBroadcasts(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	list, err := h.broadcastService.ListBroadcasts(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, list)
}

// GetBroadcast gets details for a single Resend Broadcast.
// GET /api/v1/admin/email-broadcasts/:id
func (h *EmailBroadcastHandler) GetBroadcast(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	item, err := h.broadcastService.GetBroadcast(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, item)
}

// CreateBroadcast creates a Resend Broadcast draft or immediately sends/schedules it.
// POST /api/v1/admin/email-broadcasts
func (h *EmailBroadcastHandler) CreateBroadcast(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.CreateBroadcastInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.broadcastService.CreateBroadcast(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, item)
}

// SendBroadcast sends or schedules an existing draft Resend Broadcast.
// POST /api/v1/admin/email-broadcasts/:id/send
func (h *EmailBroadcastHandler) SendBroadcast(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req sendBroadcastRequest
	if c.Request != nil && c.Request.ContentLength != 0 && c.Request.Body != nil && c.Request.Body != http.NoBody {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			response.BadRequest(c, "Invalid request: "+err.Error())
			return
		}
	}
	res, err := h.broadcastService.SendBroadcast(c.Request.Context(), c.Param("id"), req.ScheduledAt)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// DeleteBroadcast deletes a draft/scheduled Resend Broadcast.
// DELETE /api/v1/admin/email-broadcasts/:id
func (h *EmailBroadcastHandler) DeleteBroadcast(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	res, err := h.broadcastService.DeleteBroadcast(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// SendTestPreview sends a single preview email using broadcast sender settings and rendered merge tags.
// POST /api/v1/admin/email-broadcasts/test-send
func (h *EmailBroadcastHandler) SendTestPreview(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.BroadcastTestSendInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.broadcastService.SendTestPreview(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}
