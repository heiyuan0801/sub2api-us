package handler

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// GDPRHandler serves GDPR privacy endpoints and user trial credit status.
type GDPRHandler struct {
	gdprService        *service.GDPRService
	trialCreditService *service.TrialCreditService
}

func NewGDPRHandler(
	gdprService *service.GDPRService,
	trialCreditService *service.TrialCreditService,
) *GDPRHandler {
	return &GDPRHandler{
		gdprService:        gdprService,
		trialCreditService: trialCreditService,
	}
}

// GetTrialCreditStatus returns the authenticated user's trial credit configuration and claim status.
// GET /api/v1/user/trial-credit-status
func (h *GDPRHandler) GetTrialCreditStatus(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h.trialCreditService == nil {
		response.Success(c, &service.TrialCreditStatus{
			OAuthProviders:  []string{},
			AllowedGroupIDs: []int64{},
			AllowedGroups:   []service.TrialCreditAllowedGroup{},
		})
		return
	}
	status, err := h.trialCreditService.GetUserTrialCreditStatus(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, status)
}

// ExportData returns a downloadable, secret-free JSON export of the authenticated user's account data.
// GET /api/v1/user/gdpr/export
func (h *GDPRHandler) ExportData(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h.gdprService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	data, err := h.gdprService.ExportUserData(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="account-data-export.json"`)
	c.JSON(http.StatusOK, data)
}

// DeleteAccount handles GDPR self-service account deletion.
// POST /api/v1/user/gdpr/delete-account
func (h *GDPRHandler) DeleteAccount(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	if h.gdprService == nil {
		response.ErrorFrom(c, service.ErrServiceUnavailable)
		return
	}
	var req service.GDPRDeleteAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	if err := h.gdprService.DeleteAccount(c.Request.Context(), subject.UserID, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}
