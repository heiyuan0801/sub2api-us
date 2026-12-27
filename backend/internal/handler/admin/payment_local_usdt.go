package admin

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func directOperator(c *gin.Context) bool {
	c.Header("Cache-Control", "private, no-store")
	role, ok := middleware.GetUserRoleFromContext(c)
	if !ok || role != service.RoleAdmin || c.GetString("auth_method") != "jwt" {
		response.Error(c, 403, "Admin session required")
		return false
	}
	return true
}

func (h *PaymentHandler) LocalUSDTReport(c *gin.Context) {
	if !directOperator(c) {
		return
	}
	result, err := h.paymentService.LocalUSDTReport(c.Request.Context())
	if err != nil {
		response.Error(c, 503, "USDT listener status unavailable")
		return
	}
	response.Success(c, result)
}

func (h *PaymentHandler) SaveLocalUSDT(c *gin.Context) {
	if !directOperator(c) {
		return
	}
	user, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || user.UserID <= 0 {
		response.Unauthorized(c, "Admin session required")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	var req service.LocalUSDTSettings
	if c.ShouldBindJSON(&req) != nil {
		response.BadRequest(c, "Invalid listener settings")
		return
	}
	if err := h.paymentService.SaveLocalUSDT(c.Request.Context(), user.UserID, req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"saved": true})
}
