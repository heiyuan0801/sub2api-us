package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var billingClientID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,128}$`)

func readBillingClientIDs(c *gin.Context) ([]string, error) {
	const maxSize = 16 << 10
	if c.Request.ContentLength > maxSize || c.Request.URL.RawQuery != "" {
		return nil, errors.New("invalid billing lookup")
	}
	decoder := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxSize))
	start, err := decoder.Token()
	if err != nil || start != json.Delim('{') {
		return nil, errors.New("expected object")
	}
	field, err := decoder.Token()
	if err != nil || field != "client_request_ids" {
		return nil, errors.New("unexpected field")
	}
	var raw []string
	if err := decoder.Decode(&raw); err != nil || len(raw) < 1 || len(raw) > 50 || decoder.More() {
		return nil, errors.New("invalid request ids")
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') {
		return nil, errors.New("invalid body")
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("invalid trailing data")
	}
	unique := make(map[string]bool, len(raw))
	ids := make([]string, 0, len(raw))
	for _, v := range raw {
		id := strings.TrimSpace(v)
		if !billingClientID.MatchString(id) {
			return nil, errors.New("invalid request id")
		}
		if !unique[id] {
			unique[id] = true
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (h *GatewayHandler) billingLookupBalance(c *gin.Context, key *service.APIKey) gin.H {
	ctx := c.Request.Context()
	subscriptionGroup := key.Group != nil && key.Group.IsSubscriptionType()
	if h.apiKeyService != nil {
		fresh, err := h.apiKeyService.GetByID(ctx, key.ID)
		if err != nil || fresh == nil || fresh.ID != key.ID || fresh.UserID != key.UserID {
			return nil
		}
		if key.Quota > 0 || key.HasRateLimits() {
			if fresh.Quota <= 0 && !fresh.HasRateLimits() {
				return nil
			}
		}
		key = fresh
	}
	if key.Quota > 0 || key.HasRateLimits() {
		b := gin.H{"scope": "key_quota", "remaining": nil, "quota": key.Quota, "quota_used": key.QuotaUsed}
		if key.Quota > 0 {
			b["remaining"] = max(0, key.Quota-key.QuotaUsed)
		}
		return b
	}
	if subscriptionGroup || (key.Group != nil && key.Group.IsSubscriptionType()) {
		return gin.H{"scope": "subscription", "remaining": nil, "quota": nil, "quota_used": nil}
	}
	if h.userService == nil {
		return nil
	}
	user, err := h.userService.GetByID(ctx, key.UserID)
	if err != nil || user == nil || user.ID != key.UserID {
		return nil
	}
	return gin.H{"scope": "user_balance", "remaining": user.Balance, "quota": nil, "quota_used": nil}
}

func (h *GatewayHandler) KeyBillingRequests(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	key, ok := middleware.GetAPIKeyFromContext(c)
	subject, authenticated := middleware.GetAuthSubjectFromContext(c)
	if !ok || key == nil || key.ID <= 0 || key.UserID <= 0 || !authenticated || subject.UserID != key.UserID {
		h.errorResponse(c, 401, "authentication_error", "Invalid API key")
		return
	}
	if h.cfg != nil && h.cfg.RunMode == config.RunModeSimple {
		h.errorResponse(c, 404, "not_found_error", "Billing information is not supported in simple mode")
		return
	}
	ids, err := readBillingClientIDs(c)
	if err != nil {
		h.errorResponse(c, 400, "invalid_request_error", "Expected 1 to 50 valid client_request_ids")
		return
	}
	if h.usageService == nil {
		h.errorResponse(c, 503, "api_error", "Billing lookup unavailable")
		return
	}
	rows, err := h.usageService.ListByAPIKeyAndRequestIDs(c.Request.Context(), subject.UserID, key.ID, ids)
	if err != nil {
		h.errorResponse(c, 503, "api_error", "Billing lookup unavailable")
		return
	}
	byID := make(map[string]*service.UsageLog, len(rows))
	for _, row := range rows {
		if row != nil && row.UserID == subject.UserID && row.APIKeyID == key.ID {
			byID[row.RequestID] = row
		}
	}
	items := make([]gin.H, 0, len(rows))
	pending := make([]string, 0)
	for _, id := range ids {
		row := byID["client:"+id]
		if row == nil {
			pending = append(pending, id)
			continue
		}
		kind := "balance"
		if row.BillingType == service.BillingTypeSubscription {
			kind = "subscription"
		}
		items = append(items, gin.H{
			"client_request_id": id, "request_id": row.RequestID, "model": row.Model,
			"input_tokens": row.InputTokens, "output_tokens": row.OutputTokens,
			"cache_read_tokens": row.CacheReadTokens, "cache_creation_tokens": row.CacheCreationTokens,
			"input_cost": row.InputCost, "output_cost": row.OutputCost,
			"cache_read_cost": row.CacheReadCost, "cache_creation_cost": row.CacheCreationCost,
			"total_cost": row.TotalCost, "actual_cost": row.ActualCost, "rate_multiplier": row.RateMultiplier,
			"billing_type": kind, "billing_mode": row.BillingMode, "created_at": row.CreatedAt.UTC(),
		})
	}
	c.JSON(200, gin.H{"currency": "USD", "items": items, "pending_client_request_ids": pending,
		"balance": h.billingLookupBalance(c, key), "server_time": time.Now().UTC()})
}
