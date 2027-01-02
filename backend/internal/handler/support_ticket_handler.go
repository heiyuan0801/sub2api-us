package handler

import (
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type SupportTicketHandler struct {
	tickets  service.SupportTicketRepository
	ai       *service.SupportTicketAIService
	settings *service.SettingService
}

func NewSupportTicketHandler(tickets service.SupportTicketRepository, ai *service.SupportTicketAIService, settings *service.SettingService) *SupportTicketHandler {
	return &SupportTicketHandler{tickets: tickets, ai: ai, settings: settings}
}

func (h *SupportTicketHandler) List(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ok := supportTicketActor(c, staff)
		if !ok {
			return
		}
		status := c.Query("status")
		switch status {
		case "", service.SupportTicketOpen, service.SupportTicketAnswered, service.SupportTicketClosed:
		default:
			response.BadRequest(c, "Unknown ticket status")
			return
		}
		page, pageSize := response.ParsePagination(c)
		pageSize = min(pageSize, 100)
		items, total, err := h.tickets.List(c.Request.Context(), actor, status, int64(page-1)*int64(pageSize), pageSize)
		if !response.ErrorFrom(c, err) {
			response.Paginated(c, items, total, page, pageSize)
		}
	}
}

func (h *SupportTicketHandler) Create(c *gin.Context) {
	actor, ok := supportTicketActor(c, false)
	if !ok {
		return
	}
	var input service.NewSupportTicket
	if !bindSupportTicketInput(c, &input, true) {
		return
	}
	input.Subject = strings.TrimSpace(input.Subject)
	input.RequestID = strings.TrimSpace(input.RequestID)
	switch {
	case !validTicketText(input.Subject, 1, 160):
		response.BadRequest(c, "Enter a subject of 1–160 characters")
	case !validTicketText(input.RequestID, 0, 128):
		response.BadRequest(c, "Request ID must be at most 128 characters")
	default:
		detail, err := h.tickets.Create(c.Request.Context(), actor.UserID, input)
		if !response.ErrorFrom(c, err) {
			if h.ai != nil && detail != nil {
				h.ai.TriggerAutoReply(detail.Ticket.ID, true)
			}
			response.Created(c, detail)
		}
	}
}

func (h *SupportTicketHandler) Detail(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, id, ok := supportTicketTarget(c, staff)
		if !ok {
			return
		}
		// Human browser reads (user JWT or admin JWT) mark the ticket as read;
		// scripted admin API key reads do not suppress email notifications.
		actor.RecordRead = !staff || c.GetString("auth_method") == service.AuditAuthMethodJWT
		detail, err := h.tickets.Get(c.Request.Context(), actor, id)
		if !response.ErrorFrom(c, err) {
			response.Success(c, detail)
		}
	}
}

func (h *SupportTicketHandler) Reply(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, id, ok := supportTicketTarget(c, staff)
		if !ok {
			return
		}
		var input service.NewSupportTicket
		if !bindSupportTicketInput(c, &input, false) {
			return
		}
		detail, err := h.tickets.Reply(c.Request.Context(), actor, id, input.NewSupportTicketMessage)
		if !response.ErrorFrom(c, err) {
			if !staff && h.ai != nil && detail != nil {
				h.ai.TriggerAutoReply(detail.Ticket.ID, false)
			}
			response.Success(c, detail)
		}
	}
}

func (h *SupportTicketHandler) Attachment(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, ticketID, ok := supportTicketTarget(c, staff)
		if !ok {
			return
		}
		attachmentID, err := strconv.ParseInt(c.Param("attachmentId"), 10, 64)
		if err != nil || attachmentID <= 0 {
			response.BadRequest(c, "Invalid ticket image ID")
			return
		}
		image, err := h.tickets.GetAttachment(c.Request.Context(), actor, ticketID, attachmentID)
		if response.ErrorFrom(c, err) {
			return
		}
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
		c.Header("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": image.FileName}))
		c.Header("Content-Length", strconv.Itoa(len(image.Data)))
		c.Data(http.StatusOK, image.ContentType, image.Data)
	}
}

func (h *SupportTicketHandler) Close(staff bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor, id, ok := supportTicketTarget(c, staff)
		if !ok {
			return
		}
		detail, err := h.tickets.Close(c.Request.Context(), actor, id)
		if !response.ErrorFrom(c, err) {
			response.Success(c, detail)
		}
	}
}

func (h *SupportTicketHandler) GetEmailSettings(c *gin.Context) {
	if _, ok := supportTicketActor(c, true); !ok {
		return
	}
	if h.settings == nil {
		response.Error(c, http.StatusServiceUnavailable, "Settings service is unavailable")
		return
	}
	settings, err := h.settings.GetSupportTicketEmailSettings(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *SupportTicketHandler) UpdateEmailSettings(c *gin.Context) {
	if _, ok := supportTicketActor(c, true); !ok {
		return
	}
	if h.settings == nil {
		response.Error(c, http.StatusServiceUnavailable, "Settings service is unavailable")
		return
	}
	var input service.SupportTicketEmailSettings
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid ticket email settings payload")
		return
	}
	settings, err := h.settings.UpdateSupportTicketEmailSettings(c.Request.Context(), input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *SupportTicketHandler) GetAISettings(c *gin.Context) {
	if _, ok := supportTicketActor(c, true); !ok {
		return
	}
	if h.ai == nil {
		response.Error(c, http.StatusServiceUnavailable, "AI assistant service is unavailable")
		return
	}
	settings, err := h.ai.GetSettings(c.Request.Context())
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *SupportTicketHandler) UpdateAISettings(c *gin.Context) {
	if _, ok := supportTicketActor(c, true); !ok {
		return
	}
	if h.ai == nil {
		response.Error(c, http.StatusServiceUnavailable, "AI assistant service is unavailable")
		return
	}
	var input service.SupportTicketAISettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.BadRequest(c, "Invalid AI settings payload")
		return
	}
	settings, err := h.ai.UpdateSettings(c.Request.Context(), input)
	if !response.ErrorFrom(c, err) {
		response.Success(c, settings)
	}
}

func (h *SupportTicketHandler) TestAISettings(c *gin.Context) {
	if _, ok := supportTicketActor(c, true); !ok {
		return
	}
	if h.ai == nil {
		response.Error(c, http.StatusServiceUnavailable, "AI assistant service is unavailable")
		return
	}
	var override *service.SupportTicketAISettingsInput
	if c.Request.ContentLength > 0 {
		var input service.SupportTicketAISettingsInput
		if err := c.ShouldBindJSON(&input); err != nil {
			response.BadRequest(c, "Invalid AI settings test payload")
			return
		}
		override = &input
	}
	result, err := h.ai.TestConnection(c.Request.Context(), override)
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *SupportTicketHandler) AIReply(c *gin.Context) {
	_, id, ok := supportTicketTarget(c, true)
	if !ok {
		return
	}
	if h.ai == nil {
		response.Error(c, http.StatusServiceUnavailable, "AI assistant service is unavailable")
		return
	}
	var req struct {
		Mode string `json:"mode"`
	}
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid AI reply request")
			return
		}
	}
	mode := strings.TrimSpace(strings.ToLower(req.Mode))
	if mode == "" {
		mode = "draft"
	}
	if mode != "draft" && mode != "send" {
		response.BadRequest(c, "Mode must be draft or send")
		return
	}
	result, err := h.ai.GenerateReply(c.Request.Context(), id, mode == "send")
	if !response.ErrorFrom(c, err) {
		response.Success(c, result)
	}
}

func (h *SupportTicketHandler) RecallMessage(c *gin.Context) {
	_, ticketID, ok := supportTicketTarget(c, true)
	if !ok {
		return
	}
	messageID, err := strconv.ParseInt(c.Param("messageId"), 10, 64)
	if err != nil || messageID <= 0 {
		response.BadRequest(c, "Invalid ticket message ID")
		return
	}
	detail, err := h.tickets.RecallMessage(c.Request.Context(), ticketID, messageID)
	if !response.ErrorFrom(c, err) {
		response.Success(c, detail)
	}
}

func supportTicketActor(c *gin.Context, staff bool) (service.SupportTicketActor, bool) {
	c.Header("Cache-Control", "private, no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "Sign in to access support tickets")
		return service.SupportTicketActor{}, false
	}
	if staff {
		authMethod := c.GetString("auth_method")
		if authMethod != service.AuditAuthMethodJWT && authMethod != service.AuditAuthMethodAdminAPIKey {
			response.Forbidden(c, "Sign in as an administrator to access support tickets")
			return service.SupportTicketActor{}, false
		}
		if c.GetString(string(middleware.ContextKeyUserRole)) != service.RoleAdmin {
			response.Forbidden(c, "Sign in as an administrator to access support tickets")
			return service.SupportTicketActor{}, false
		}
	}
	return service.SupportTicketActor{UserID: subject.UserID, Staff: staff}, true
}

func supportTicketTarget(c *gin.Context, staff bool) (service.SupportTicketActor, int64, bool) {
	actor, ok := supportTicketActor(c, staff)
	if !ok {
		return actor, 0, false
	}
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.BadRequest(c, "Invalid ticket ID")
		return actor, 0, false
	}
	return actor, id, true
}

func validTicketText(value string, minimum, maximum int) bool {
	length := utf8.RuneCountInString(value)
	return length >= minimum && length <= maximum && utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}
