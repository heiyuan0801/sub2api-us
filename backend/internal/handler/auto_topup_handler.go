package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// AutoTopUpHandler handles user-facing Stripe Auto Top-Up endpoints.
type AutoTopUpHandler struct {
	autoTopUpService *service.AutoTopUpService
}

// NewAutoTopUpHandler creates a new AutoTopUpHandler.
func NewAutoTopUpHandler(autoTopUpService *service.AutoTopUpService) *AutoTopUpHandler {
	return &AutoTopUpHandler{autoTopUpService: autoTopUpService}
}

// GetConfig returns the authenticated user's auto top-up configuration and card summary.
// GET /api/v1/payment/auto-topup
func (h *AutoTopUpHandler) GetConfig(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	status, err := h.autoTopUpService.GetConfig(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, status)
}

// CreateSetupIntent creates a Stripe SetupIntent for saving an off-session card.
// POST /api/v1/payment/auto-topup/setup-intent
func (h *AutoTopUpHandler) CreateSetupIntent(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	res, err := h.autoTopUpService.CreateSetupIntent(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, res)
}

// UpdateConfig saves auto top-up thresholds, monthly cap, toggle, and optional verified PaymentMethod.
// PUT /api/v1/payment/auto-topup
func (h *AutoTopUpHandler) UpdateConfig(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	var req service.UpdateAutoTopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	status, err := h.autoTopUpService.UpdateConfig(c.Request.Context(), subject.UserID, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, status)
}

// RemovePaymentMethod detaches the saved Stripe card and disables auto top-up.
// DELETE /api/v1/payment/auto-topup/payment-method
func (h *AutoTopUpHandler) RemovePaymentMethod(c *gin.Context) {
	subject, ok := requireAuth(c)
	if !ok {
		return
	}
	status, err := h.autoTopUpService.RemovePaymentMethod(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	response.Success(c, status)
}
