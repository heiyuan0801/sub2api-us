package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// SetOverflowRequest represents the user request to toggle Extra Usage wallet overflow.
type SetOverflowRequest struct {
	OverflowToBalance *bool `json:"overflow_to_balance" binding:"required"`
}

// SetAutoRenewRequest represents the user request to toggle subscription auto-renewal.
type SetAutoRenewRequest struct {
	AutoRenew *bool  `json:"auto_renew" binding:"required"`
	PlanID    *int64 `json:"plan_id,omitempty"`
}

// SubscriptionSummaryItem represents a subscription item in summary
type SubscriptionSummaryItem struct {
	ID                   int64   `json:"id"`
	GroupID              int64   `json:"group_id"`
	GroupName            string  `json:"group_name"`
	Status               string  `json:"status"`
	WindowHours          int     `json:"window_hours,omitempty"`
	WindowUsedUSD        float64 `json:"window_used_usd,omitempty"`
	WindowLimitUSD       float64 `json:"window_limit_usd,omitempty"`
	AllowBalanceOverflow bool    `json:"allow_balance_overflow,omitempty"`
	OverflowToBalance    bool    `json:"overflow_to_balance,omitempty"`
	DailyUsedUSD         float64 `json:"daily_used_usd,omitempty"`
	DailyLimitUSD        float64 `json:"daily_limit_usd,omitempty"`
	WeeklyUsedUSD        float64 `json:"weekly_used_usd,omitempty"`
	WeeklyLimitUSD       float64 `json:"weekly_limit_usd,omitempty"`
	MonthlyUsedUSD       float64 `json:"monthly_used_usd,omitempty"`
	MonthlyLimitUSD      float64 `json:"monthly_limit_usd,omitempty"`
	ExpiresAt            *string `json:"expires_at,omitempty"`
}

// SubscriptionProgressInfo represents subscription with progress info
type SubscriptionProgressInfo struct {
	Subscription *dto.UserSubscription         `json:"subscription"`
	Progress     *service.SubscriptionProgress `json:"progress"`
}

// SubscriptionHandler handles user subscription operations
type SubscriptionHandler struct {
	subscriptionService *service.SubscriptionService
	paymentService      *service.PaymentService
}

// NewSubscriptionHandler creates a new user subscription handler
func NewSubscriptionHandler(subscriptionService *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		subscriptionService: subscriptionService,
	}
}

// SetPaymentService injects the payment service used for auto-renewal and Waffo portal sessions.
func (h *SubscriptionHandler) SetPaymentService(paymentService *service.PaymentService) {
	if h != nil {
		h.paymentService = paymentService
	}
}

// List handles listing current user's subscriptions
// GET /api/v1/subscriptions
func (h *SubscriptionHandler) List(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	subscriptions, err := h.subscriptionService.ListUserSubscriptions(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.UserSubscription, 0, len(subscriptions))
	for i := range subscriptions {
		out = append(out, *dto.UserSubscriptionFromService(&subscriptions[i]).Localized(c.GetHeader("Accept-Language")))
	}
	response.Success(c, out)
}

// GetActive handles getting current user's active subscriptions
// GET /api/v1/subscriptions/active
func (h *SubscriptionHandler) GetActive(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	subscriptions, err := h.subscriptionService.ListActiveUserSubscriptions(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	out := make([]dto.UserSubscription, 0, len(subscriptions))
	for i := range subscriptions {
		out = append(out, *dto.UserSubscriptionFromService(&subscriptions[i]).Localized(c.GetHeader("Accept-Language")))
	}
	response.Success(c, out)
}

// GetProgress handles getting subscription progress for current user
// GET /api/v1/subscriptions/progress
func (h *SubscriptionHandler) GetProgress(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	// Get all active subscriptions with progress
	subscriptions, err := h.subscriptionService.ListActiveUserSubscriptions(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	result := make([]SubscriptionProgressInfo, 0, len(subscriptions))
	for i := range subscriptions {
		sub := &subscriptions[i]
		progress, err := h.subscriptionService.GetSubscriptionProgress(c.Request.Context(), sub.ID)
		if err != nil {
			// Skip subscriptions with errors
			continue
		}
		if sub.Group != nil {
			progress.GroupName = sub.Group.I18n.LocalizeName(c.GetHeader("Accept-Language"), progress.GroupName)
		}
		result = append(result, SubscriptionProgressInfo{
			Subscription: dto.UserSubscriptionFromService(sub).Localized(c.GetHeader("Accept-Language")),
			Progress:     progress,
		})
	}

	response.Success(c, result)
}

// GetSummary handles getting a summary of current user's subscription status
// GET /api/v1/subscriptions/summary
func (h *SubscriptionHandler) GetSummary(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	// Get all active subscriptions
	subscriptions, err := h.subscriptionService.ListActiveUserSubscriptions(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	var totalUsed float64
	items := make([]SubscriptionSummaryItem, 0, len(subscriptions))

	for _, sub := range subscriptions {
		item := SubscriptionSummaryItem{
			ID:                sub.ID,
			GroupID:           sub.GroupID,
			Status:            sub.Status,
			WindowUsedUSD:     sub.WindowUsageUSD,
			OverflowToBalance: sub.OverflowToBalance,
			DailyUsedUSD:      sub.DailyUsageUSD,
			WeeklyUsedUSD:     sub.WeeklyUsageUSD,
			MonthlyUsedUSD:    sub.MonthlyUsageUSD,
		}

		// Add group info if preloaded
		if sub.Group != nil {
			item.GroupName = sub.Group.I18n.LocalizeName(c.GetHeader("Accept-Language"), sub.Group.Name)
			item.WindowHours = sub.Group.WindowHours
			item.AllowBalanceOverflow = sub.Group.AllowBalanceOverflow
			if sub.Group.WindowLimitUSD != nil {
				item.WindowLimitUSD = *sub.Group.WindowLimitUSD
			}
			if sub.Group.DailyLimitUSD != nil {
				item.DailyLimitUSD = *sub.Group.DailyLimitUSD
			}
			if sub.Group.WeeklyLimitUSD != nil {
				item.WeeklyLimitUSD = *sub.Group.WeeklyLimitUSD
			}
			if sub.Group.MonthlyLimitUSD != nil {
				item.MonthlyLimitUSD = *sub.Group.MonthlyLimitUSD
			}
		}

		// Format expiration time
		if !sub.ExpiresAt.IsZero() {
			formatted := sub.ExpiresAt.Format("2006-01-02T15:04:05Z07:00")
			item.ExpiresAt = &formatted
		}

		// Track total usage (use monthly as the most comprehensive)
		totalUsed += sub.MonthlyUsageUSD

		items = append(items, item)
	}

	summary := struct {
		ActiveCount   int                       `json:"active_count"`
		TotalUsedUSD  float64                   `json:"total_used_usd"`
		Subscriptions []SubscriptionSummaryItem `json:"subscriptions"`
	}{
		ActiveCount:   len(subscriptions),
		TotalUsedUSD:  totalUsed,
		Subscriptions: items,
	}

	response.Success(c, summary)
}

// SetOverflow handles toggling Extra Usage (wallet balance overflow) on the current user's subscription.
// PUT /api/v1/subscriptions/:id/overflow
func (h *SubscriptionHandler) SetOverflow(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}

	subscriptionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || subscriptionID <= 0 {
		response.BadRequest(c, "Invalid subscription ID")
		return
	}

	var req SetOverflowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	sub, err := h.subscriptionService.SetOverflowToBalance(c.Request.Context(), subject.UserID, subscriptionID, *req.OverflowToBalance)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, dto.UserSubscriptionFromService(sub).Localized(c.GetHeader("Accept-Language")))
}

// SetAutoRenew handles toggling wallet/saved-card auto-renewal on the current user's subscription.
// PUT /api/v1/subscriptions/:id/auto-renew
func (h *SubscriptionHandler) SetAutoRenew(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	if h.paymentService == nil {
		response.Error(c, 503, "Subscription auto-renewal service unavailable")
		return
	}

	subscriptionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || subscriptionID <= 0 {
		response.BadRequest(c, "Invalid subscription ID")
		return
	}

	var req SetAutoRenewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}

	sub, err := h.paymentService.SetSubscriptionAutoRenew(c.Request.Context(), subject.UserID, subscriptionID, *req.AutoRenew, req.PlanID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, dto.UserSubscriptionFromService(sub).Localized(c.GetHeader("Accept-Language")))
}

// CreateWaffoPortal mints a short-lived Waffo Pancake Customer Portal URL for a Waffo-managed subscription.
// POST /api/v1/subscriptions/:id/waffo-portal
func (h *SubscriptionHandler) CreateWaffoPortal(c *gin.Context) {
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not found in context")
		return
	}
	if h.paymentService == nil {
		response.Error(c, 503, "Waffo billing portal service unavailable")
		return
	}

	subscriptionID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || subscriptionID <= 0 {
		response.BadRequest(c, "Invalid subscription ID")
		return
	}

	portalURL, err := h.paymentService.CreateWaffoSubscriptionPortalURL(c.Request.Context(), subject.UserID, subscriptionID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}

	response.Success(c, gin.H{"portal_url": portalURL})
}
