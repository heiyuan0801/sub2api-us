package handler

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type mobileBillingParams struct {
	page int
	size int
	days int
}

func parseMobileBillingParams(raw string) (mobileBillingParams, bool) {
	p := mobileBillingParams{page: 1, size: 20, days: 30}
	query, err := url.ParseQuery(raw)
	if err != nil {
		return p, false
	}
	for key, values := range query {
		if len(values) != 1 {
			return p, false
		}
		value, err := strconv.Atoi(values[0])
		if err != nil || value < 1 || strconv.Itoa(value) != values[0] {
			return p, false
		}
		switch {
		case key == "page" && value <= 1000:
			p.page = value
		case key == "page_size" && value <= 50:
			p.size = value
		case key == "days" && value <= 90:
			p.days = value
		default:
			return p, false
		}
	}
	return p, true
}

func mobileBillingItem(row *service.UsageLog) gin.H {
	var clientID *string
	if id, ok := strings.CutPrefix(row.RequestID, "client:"); ok && billingClientID.MatchString(id) {
		clientID = &id
	}
	kind := "balance"
	if row.BillingType == service.BillingTypeSubscription {
		kind = "subscription"
	}
	return gin.H{
		"id": row.ID, "client_request_id": clientID, "model": row.Model,
		"input_tokens": row.InputTokens, "output_tokens": row.OutputTokens,
		"cache_read_tokens": row.CacheReadTokens, "cache_creation_tokens": row.CacheCreationTokens,
		"total_cost": row.TotalCost, "actual_cost": row.ActualCost, "rate_multiplier": row.RateMultiplier,
		"cache_read_cost": row.CacheReadCost, "cache_creation_cost": row.CacheCreationCost,
		"billing_type": kind, "billing_mode": row.BillingMode, "created_at": row.CreatedAt.UTC(),
	}
}

func (h *MobileAuthHandler) BillingRecords(c *gin.Context) {
	session, profile, ok := h.authenticateAccess(c, "billing:read")
	if !ok {
		return
	}
	if h.cfg != nil && h.cfg.RunMode == config.RunModeSimple {
		mobileAPIError(c, http.StatusNotFound, "NOT_FOUND", "Billing records unavailable in simple mode")
		return
	}
	params, valid := parseMobileBillingParams(c.Request.URL.RawQuery)
	if !valid {
		mobileAPIError(c, http.StatusBadRequest, "INVALID_REQUEST", "Invalid billing query")
		return
	}
	if h.usage == nil {
		mobileAPIError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Billing service unavailable")
		return
	}
	now := time.Now().UTC()
	ctx := c.Request.Context()
	since := now.AddDate(0, 0, -params.days)
	rows, more, err := h.usage.ListMobileBillingRecords(ctx, session.UserID, since, params.page, params.size)
	if err != nil {
		mobileAPIError(c, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Billing records temporarily unavailable")
		return
	}
	items := make([]gin.H, 0, len(rows))
	for _, row := range rows {
		items = append(items, mobileBillingItem(row))
	}
	summary := gin.H{
		"balance": profile.Balance, "today_actual_cost": nil, "today_requests": nil,
		"updated_at": now.Format(time.RFC3339),
	}
	statsCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if stats, err := h.usage.GetUserDashboardStats(statsCtx, session.UserID); err == nil && stats != nil {
		summary["today_actual_cost"] = stats.TodayActualCost
		summary["today_requests"] = stats.TodayRequests
	}
	c.JSON(http.StatusOK, gin.H{
		"currency": profile.Currency, "summary": summary, "items": items,
		"page": params.page, "page_size": params.size, "has_more": more && params.page < 1000,
	})
}
