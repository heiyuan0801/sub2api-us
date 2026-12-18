package admin

import (
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"net/http"
	"strings"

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

// PreviewDirectBatch previews eligible non-unsubscribed Sub2API users for a direct Resend Batch send.
// POST /api/v1/admin/email-broadcasts/direct/preview
func (h *EmailBroadcastHandler) PreviewDirectBatch(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.DirectBatchPreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	res, err := h.broadcastService.PreviewDirectBatch(c.Request.Context(), &req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, res)
}

// StartDirectBatch starts an asynchronous Resend Batch direct-send job (uses 0 Resend Contacts).
// POST /api/v1/admin/email-broadcasts/direct/send
func (h *EmailBroadcastHandler) StartDirectBatch(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	var req service.DirectBatchSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	job, err := h.broadcastService.StartDirectBatchJob(c.Request.Context(), &req)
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

// GetDirectBatchStatus returns the currently running or most recent direct batch job, or null if none.
// GET /api/v1/admin/email-broadcasts/direct/status
func (h *EmailBroadcastHandler) GetDirectBatchStatus(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	response.Success(c, h.broadcastService.GetLatestDirectBatchJob())
}

// ListDirectBatchJobs returns retained direct batch send jobs in newest-first order.
// GET /api/v1/admin/email-broadcasts/direct/jobs
func (h *EmailBroadcastHandler) ListDirectBatchJobs(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	response.Success(c, gin.H{
		"items": h.broadcastService.ListDirectBatchJobs(),
	})
}

// GetDirectBatchJob returns the live progress/result of a specific direct batch send job.
// GET /api/v1/admin/email-broadcasts/direct/jobs/:job_id
func (h *EmailBroadcastHandler) GetDirectBatchJob(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	job, err := h.broadcastService.GetDirectBatchJob(c.Param("job_id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}

// CancelDirectBatchJob cancels a running direct batch send job cleanly.
// POST /api/v1/admin/email-broadcasts/direct/jobs/:job_id/cancel
func (h *EmailBroadcastHandler) CancelDirectBatchJob(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		response.InternalError(c, "Email broadcast service unavailable")
		return
	}
	job, err := h.broadcastService.CancelDirectBatchJob(c.Param("job_id"))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, job)
}

// HandleMarketingUnsubscribe handles GET confirmation pages and RFC 8058 POST one-click marketing unsubscribes.
// GET|POST /api/v1/settings/marketing-unsubscribe?token=...
func (h *EmailBroadcastHandler) HandleMarketingUnsubscribe(c *gin.Context) {
	if h == nil || h.broadcastService == nil {
		c.Data(http.StatusServiceUnavailable, "text/html; charset=utf-8", []byte(renderMarketingUnsubscribeHTML(
			"Service Unavailable / 服务暂不可用",
			"Please try again later. / 请稍后重试。",
			"",
			"",
			false,
		)))
		return
	}

	wantsJSON := strings.Contains(strings.ToLower(c.GetHeader("Accept")), "application/json")
	token := strings.TrimSpace(c.Query("token"))
	if token == "" && c.Request != nil && c.Request.Method == http.MethodPost {
		token = strings.TrimSpace(c.PostForm("token"))
	}

	if c.Request != nil && c.Request.Method == http.MethodPost {
		reason := strings.TrimSpace(c.PostForm("reason"))
		if reason == "" {
			if strings.EqualFold(strings.TrimSpace(c.PostForm("List-Unsubscribe")), "One-Click") {
				reason = "rfc8058_one_click"
			} else {
				reason = "web_confirm"
			}
		}
		email, err := h.broadcastService.UnsubscribeMarketingEmail(c.Request.Context(), token, reason)
		if err != nil {
			if wantsJSON {
				response.ErrorFrom(c, err)
				return
			}
			c.Data(http.StatusBadRequest, "text/html; charset=utf-8", []byte(renderMarketingUnsubscribeHTML(
				"Invalid Unsubscribe Link / 退订链接无效",
				"This unsubscribe link is invalid or malformed. / 该退订链接无效或已损坏。",
				"",
				"",
				false,
			)))
			return
		}
		if wantsJSON {
			response.Success(c, gin.H{
				"unsubscribed": true,
				"email":        email,
			})
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderMarketingUnsubscribeHTML(
			"Unsubscribed Successfully / 已成功退订",
			"You will no longer receive promotional or announcement broadcasts at this address. Essential account and billing notifications are unaffected. / 该邮箱将不再收到活动与营销广播邮件，重要账号及账单通知不受影响。",
			email,
			"",
			false,
		)))
		return
	}

	// GET: verify token and render a confirmation button so email link scanners cannot accidentally opt users out.
	email, err := h.broadcastService.VerifyMarketingUnsubscribeToken(c.Request.Context(), token)
	if err != nil {
		if wantsJSON {
			response.ErrorFrom(c, err)
			return
		}
		c.Data(http.StatusBadRequest, "text/html; charset=utf-8", []byte(renderMarketingUnsubscribeHTML(
			"Invalid Unsubscribe Link / 退订链接无效",
			"This unsubscribe link is invalid or malformed. / 该退订链接无效或已损坏。",
			"",
			"",
			false,
		)))
		return
	}
	if wantsJSON {
		response.Success(c, gin.H{
			"valid": true,
			"email": email,
		})
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(renderMarketingUnsubscribeHTML(
		"Confirm Unsubscribe / 确认退订营销邮件",
		"Click the button below to stop receiving promotional and product update emails. Essential account and security notices are not affected. / 点击下方按钮后，我们将不再向此邮箱发送活动与产品更新广播邮件（重要账号安全与账单通知不受影响）。",
		email,
		token,
		true,
	)))
}

func renderMarketingUnsubscribeHTML(title, message, email, token string, showConfirmForm bool) string {
	emailBlock := ""
	if email != "" {
		emailBlock = fmt.Sprintf(`<div style="margin:16px 0;padding:12px 16px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:10px;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:14px;color:#0f172a;">%s</div>`, stdhtml.EscapeString(email))
	}
	formBlock := ""
	if showConfirmForm && token != "" {
		formBlock = fmt.Sprintf(
			`<form method="POST" action="/api/v1/settings/marketing-unsubscribe" style="margin-top:20px;"><input type="hidden" name="token" value="%s" /><input type="hidden" name="reason" value="web_confirm" /><button type="submit" style="display:inline-block;padding:12px 24px;border:none;border-radius:10px;background:#0f172a;color:#ffffff;font-size:15px;font-weight:600;cursor:pointer;">Confirm Unsubscribe / 确认退订</button></form>`,
			stdhtml.EscapeString(token),
		)
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>%s</title>
</head>
<body style="margin:0;padding:32px 16px;background:#f1f5f9;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#1e293b;">
  <div style="max-width:520px;margin:48px auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:16px;padding:32px;box-shadow:0 4px 20px rgba(15,23,42,0.06);">
    <h1 style="margin:0 0 12px;font-size:20px;line-height:1.4;color:#0f172a;">%s</h1>
    <p style="margin:0;font-size:14px;line-height:1.7;color:#475569;">%s</p>
    %s
    %s
  </div>
</body>
</html>`,
		stdhtml.EscapeString(title),
		stdhtml.EscapeString(title),
		stdhtml.EscapeString(message),
		emailBlock,
		formBlock,
	)
}
