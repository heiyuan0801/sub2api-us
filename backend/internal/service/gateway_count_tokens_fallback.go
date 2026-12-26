package service

import (
	"bytes"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CountTokensRateLimitFallbackExtraKey is the accounts.extra key controlling
// per-account fallback behavior for Anthropic /v1/messages/count_tokens when
// upstream enforces strict rate limits (HTTP 429) or when local-only estimation
// is desired.
const (
	CountTokensRateLimitFallbackExtraKey      = "count_tokens_rate_limit_fallback"
	CountTokensRateLimitFallbackOff           = "off"
	CountTokensRateLimitFallbackLocalEstimate = "local_estimate"
	CountTokensRateLimitFallbackReturn404     = "return_404"
	CountTokensRateLimitFallbackLocalOnly     = "local_only"

	defaultCountTokensRateLimitHold    = 30 * time.Second
	minCountTokensRateLimitHold        = 15 * time.Second
	maxCountTokensRateLimitHold        = 60 * time.Second
	maxCountTokensRateLimitGuardStates = 1024
	countTokensFastScanThresholdBytes  = 256 << 10
)

// ValidateCountTokensRateLimitFallbackExtra validates and canonicalizes
// optional extra["count_tokens_rate_limit_fallback"].
func ValidateCountTokensRateLimitFallbackExtra(extra map[string]any) error {
	if extra == nil {
		return nil
	}
	raw, exists := extra[CountTokensRateLimitFallbackExtraKey]
	if !exists {
		return nil
	}
	if raw == nil {
		extra[CountTokensRateLimitFallbackExtraKey] = CountTokensRateLimitFallbackOff
		return nil
	}
	str, ok := raw.(string)
	if !ok {
		return infraerrors.BadRequest(
			"INVALID_COUNT_TOKENS_RATE_LIMIT_FALLBACK",
			"count_tokens_rate_limit_fallback must be one of: off, local_estimate, return_404, local_only",
		)
	}
	normalized := strings.TrimSpace(strings.ToLower(str))
	switch normalized {
	case "", CountTokensRateLimitFallbackOff:
		extra[CountTokensRateLimitFallbackExtraKey] = CountTokensRateLimitFallbackOff
		return nil
	case CountTokensRateLimitFallbackLocalEstimate,
		CountTokensRateLimitFallbackReturn404,
		CountTokensRateLimitFallbackLocalOnly:
		extra[CountTokensRateLimitFallbackExtraKey] = normalized
		return nil
	default:
		return infraerrors.BadRequest(
			"INVALID_COUNT_TOKENS_RATE_LIMIT_FALLBACK",
			"count_tokens_rate_limit_fallback must be one of: off, local_estimate, return_404, local_only",
		)
	}
}

// GetCountTokensRateLimitFallbackMode returns the active count_tokens fallback mode
// for Anthropic API-key accounts ("off" for all other account types).
func (a *Account) GetCountTokensRateLimitFallbackMode() string {
	if a == nil || a.Platform != PlatformAnthropic || a.Type != AccountTypeAPIKey {
		return CountTokensRateLimitFallbackOff
	}
	mode := strings.TrimSpace(strings.ToLower(a.GetExtraString(CountTokensRateLimitFallbackExtraKey)))
	switch mode {
	case CountTokensRateLimitFallbackLocalEstimate,
		CountTokensRateLimitFallbackReturn404,
		CountTokensRateLimitFallbackLocalOnly:
		return mode
	default:
		return CountTokensRateLimitFallbackOff
	}
}

// countTokensRateLimitGuard tracks short per-account in-memory cooldowns
// strictly for /v1/messages/count_tokens fallback modes so high-frequency token
// counting probes do not hammer rate-limited upstreams or poison /v1/messages.
type countTokensRateLimitGuard struct {
	mu       sync.Mutex
	cooldown map[int64]time.Time
	count    atomic.Int32
	now      func() time.Time
}

func (g *countTokensRateLimitGuard) currentTime() time.Time {
	if g != nil && g.now != nil {
		return g.now()
	}
	return time.Now()
}

func (g *countTokensRateLimitGuard) isCoolingDown(accountID int64) bool {
	if g == nil || accountID <= 0 || g.count.Load() == 0 {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.cooldown) == 0 {
		return false
	}
	until, ok := g.cooldown[accountID]
	if !ok {
		return false
	}
	if !g.currentTime().Before(until) {
		delete(g.cooldown, accountID)
		g.count.Store(int32(len(g.cooldown)))
		return false
	}
	return true
}

func (g *countTokensRateLimitGuard) noteRateLimited(accountID int64, headers http.Header) time.Duration {
	if g == nil || accountID <= 0 {
		return 0
	}
	now := g.currentTime()
	dur := parseCountTokensRetryAfter(headers, now)
	until := now.Add(dur)

	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cooldown == nil {
		g.cooldown = make(map[int64]time.Time)
	}
	if prev, exists := g.cooldown[accountID]; exists {
		if until.After(prev) {
			g.cooldown[accountID] = until
			return dur
		}
		if prev.After(now) {
			return prev.Sub(now)
		}
		g.cooldown[accountID] = until
		return dur
	}
	if len(g.cooldown) >= maxCountTokensRateLimitGuardStates {
		for id, exp := range g.cooldown {
			if !now.Before(exp) {
				delete(g.cooldown, id)
			}
		}
		if len(g.cooldown) >= maxCountTokensRateLimitGuardStates {
			var evictID int64
			var earliest time.Time
			first := true
			for id, exp := range g.cooldown {
				if first || exp.Before(earliest) {
					evictID = id
					earliest = exp
					first = false
				}
			}
			if !first {
				delete(g.cooldown, evictID)
			}
		}
	}
	g.cooldown[accountID] = until
	g.count.Store(int32(len(g.cooldown)))
	return dur
}

func (g *countTokensRateLimitGuard) clear(accountID int64) {
	if g == nil || accountID <= 0 || g.count.Load() == 0 {
		return
	}
	g.mu.Lock()
	if len(g.cooldown) > 0 {
		delete(g.cooldown, accountID)
		g.count.Store(int32(len(g.cooldown)))
	}
	g.mu.Unlock()
}

func parseCountTokensRetryAfter(headers http.Header, now time.Time) time.Duration {
	if headers == nil {
		return defaultCountTokensRateLimitHold
	}
	raw := strings.TrimSpace(headers.Get("Retry-After"))
	if raw == "" {
		return defaultCountTokensRateLimitHold
	}
	var dur time.Duration
	if secs, err := strconv.Atoi(raw); err == nil {
		if secs <= 0 {
			return defaultCountTokensRateLimitHold
		}
		if secs >= int(maxCountTokensRateLimitHold/time.Second) {
			return maxCountTokensRateLimitHold
		}
		dur = time.Duration(secs) * time.Second
	} else if errors.Is(err, strconv.ErrRange) {
		if strings.HasPrefix(raw, "-") {
			return defaultCountTokensRateLimitHold
		}
		return maxCountTokensRateLimitHold
	} else if retryAt, err := http.ParseTime(raw); err == nil {
		dur = retryAt.Sub(now)
		if dur <= 0 {
			return defaultCountTokensRateLimitHold
		}
	} else {
		return defaultCountTokensRateLimitHold
	}
	if dur < minCountTokensRateLimitHold {
		return minCountTokensRateLimitHold
	}
	if dur > maxCountTokensRateLimitHold {
		return maxCountTokensRateLimitHold
	}
	return dur
}

// isFinancialCountTokens429 detects 429 bodies that actually signal billing/credit
// exhaustion rather than token-counting rate limits; financial errors must NOT be
// masked by local estimation.
func isFinancialCountTokens429(respBody []byte) bool {
	lower := strings.ToLower(string(respBody))
	for _, needle := range []string{
		"insufficient_quota",
		"credit balance is too low",
		"out of credits",
		"billing_hard_limit",
		"balance is insufficient",
		"insufficient balance",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

// estimateAnthropicCountTokensSafe estimates input tokens locally while avoiding
// multi-megabyte JSON/base64 decode amplification.
func estimateAnthropicCountTokensSafe(body []byte) int {
	if len(body) <= countTokensFastScanThresholdBytes && !bytes.Contains(body, []byte(`"base64"`)) {
		if est, err := estimateAnthropicCountTokensLocally(body); err == nil && est > 0 {
			return est
		}
	}
	// Fast byte-ratio fallback for large or base64-bearing payloads (~4 bytes/token).
	est := len(body) / 4
	if est < 1 {
		est = 1
	}
	return est
}

func (s *GatewayService) writeCountTokensRateLimitFallback(
	c *gin.Context,
	account *Account,
	rawBody []byte,
	mode string,
	reason string,
	cooldown time.Duration,
) {
	accountID := int64(0)
	if account != nil {
		accountID = account.ID
	}
	switch mode {
	case CountTokensRateLimitFallbackReturn404:
		logger.L().Debug("count_tokens: fallback 404 on upstream rate limit",
			zap.Int64("account_id", accountID),
			zap.String("mode", mode),
			zap.String("reason", reason),
			zap.Duration("cooldown", cooldown),
		)
		s.countTokensError(c, http.StatusNotFound, "not_found_error", "count_tokens endpoint is temporarily rate limited by upstream")
	case CountTokensRateLimitFallbackLocalEstimate, CountTokensRateLimitFallbackLocalOnly:
		estimated := estimateAnthropicCountTokensSafe(rawBody)
		logger.L().Debug("count_tokens: local estimate fallback",
			zap.Int64("account_id", accountID),
			zap.String("mode", mode),
			zap.String("reason", reason),
			zap.Duration("cooldown", cooldown),
			zap.Int("estimated_input_tokens", estimated),
		)
		c.JSON(http.StatusOK, gin.H{"input_tokens": estimated})
	}
}
