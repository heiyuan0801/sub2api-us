package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	balanceBurnMicroUSDPerDollar = 1_000_000.0
	balanceBurnMinSampleBuckets  = 2
	balanceBurnMinSampleSpan     = 3 * time.Minute
	balanceBurnMinSpendUSD       = 0.05
	balanceBurnIdleTimeout       = 5 * time.Minute
	balanceBurnShortWindowMin    = 10.0
	balanceBurnLongWindowMin     = 60.0
	balanceBurnShortWeight       = 0.6
	balanceBurnLongWeight        = 0.4

	BalanceNotifyStatusIdle           = "idle"
	BalanceNotifyStatusWarmingUp      = "warming_up"
	BalanceNotifyStatusTracking       = "tracking"
	BalanceNotifyStatusCritical       = "critical"
	BalanceNotifyStatusBelowThreshold = "below_threshold"
	BalanceNotifyStatusExhausted      = "exhausted"
)

// BalanceBurnRateCache stores 1-minute micro-USD spend buckets, runway tier state,
// and low-balance reminder cooldowns in Redis (zero PG hot-path cost).
type BalanceBurnRateCache interface {
	RecordSpend(ctx context.Context, userID int64, microUSD int64, now time.Time) error
	GetSpendBuckets(ctx context.Context, userID int64) (buckets map[int64]int64, lastSpendAt time.Time, err error)
	GetRunwayState(ctx context.Context, userID int64) (RunwayTierState, error)
	SaveRunwayState(ctx context.Context, userID int64, state RunwayTierState) error
	TryAcquireLowCooldown(ctx context.Context, userID int64, ttl time.Duration) (bool, error)
	LowCooldownRemaining(ctx context.Context, userID int64) (time.Duration, error)
}

type BalanceNotifyTierView struct {
	TierMinutes int              `json:"tier_minutes"`
	Status      RunwayTierStatus `json:"status"`
	SentAt      *time.Time       `json:"sent_at,omitempty"`
}

// BalanceNotifyStatus is returned by GET /api/v1/user/balance-notify/status.
type BalanceNotifyStatus struct {
	Enabled                  bool                    `json:"enabled"`
	GlobalEnabled            bool                    `json:"global_enabled"`
	Balance                  float64                 `json:"balance"`
	TotalRecharged           float64                 `json:"total_recharged"`
	ThresholdType            string                  `json:"threshold_type"`
	CustomThreshold          *float64                `json:"custom_threshold"`
	SystemDefaultThreshold   float64                 `json:"system_default_threshold"`
	EffectiveThreshold       float64                 `json:"effective_threshold"`
	CooldownMinutes          int                     `json:"cooldown_minutes"`
	CooldownUntil            *time.Time              `json:"cooldown_until,omitempty"`
	CooldownRemainingSeconds int64                   `json:"cooldown_remaining_seconds"`
	RunwayEnabled            bool                    `json:"runway_enabled"`
	RunwayTiers              []int                   `json:"runway_tiers"`
	BurnRatePerHour          float64                 `json:"burn_rate_per_hour"`
	Spend10m                 float64                 `json:"spend_10m"`
	Spend60m                 float64                 `json:"spend_60m"`
	ActiveBuckets60m         int                     `json:"active_buckets_60m"`
	ETAMinutes               *float64                `json:"eta_minutes,omitempty"`
	Status                   string                  `json:"status"`
	ActiveTiers              []BalanceNotifyTierView `json:"active_tiers"`
	UpdatedAt                time.Time               `json:"updated_at"`
}

type burnRateMetrics struct {
	Spend10m         float64
	Spend60m         float64
	ActiveBuckets60m int
	RatePerMin       float64
	RatePerHour      float64
	ElapsedSpan      time.Duration
	Idle             bool
	WarmingUp        bool
	HasETA           bool
	ETAMinutes       float64
}

func computeUserBurnRate(buckets map[int64]int64, lastSpendAt, now time.Time, balance float64) burnRateMetrics {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	nowMin := now.Unix() / 60
	min10 := nowMin - 9
	min60 := nowMin - 59

	var micro10, micro60 int64
	var firstActiveMin int64
	activeBuckets := 0
	for m, micro := range buckets {
		if micro <= 0 || m > nowMin || m < min60 {
			continue
		}
		micro60 += micro
		activeBuckets++
		if firstActiveMin == 0 || m < firstActiveMin {
			firstActiveMin = m
		}
		if m >= min10 {
			micro10 += micro
		}
	}

	out := burnRateMetrics{
		Spend10m:         float64(micro10) / balanceBurnMicroUSDPerDollar,
		Spend60m:         float64(micro60) / balanceBurnMicroUSDPerDollar,
		ActiveBuckets60m: activeBuckets,
	}

	if lastSpendAt.IsZero() || now.Sub(lastSpendAt) > balanceBurnIdleTimeout || micro10 <= 0 {
		out.Idle = true
		return out
	}

	elapsed := time.Duration(0)
	if firstActiveMin > 0 {
		firstAt := time.Unix(firstActiveMin*60, 0)
		if now.After(firstAt) {
			elapsed = now.Sub(firstAt)
		}
	}
	out.ElapsedSpan = elapsed

	if activeBuckets < balanceBurnMinSampleBuckets || elapsed < balanceBurnMinSampleSpan || out.Spend60m < balanceBurnMinSpendUSD {
		out.WarmingUp = true
		return out
	}

	elapsedMin := elapsed.Minutes()
	denom10 := math.Max(3.0, math.Min(balanceBurnShortWindowMin, elapsedMin))
	denom60 := math.Max(3.0, math.Min(balanceBurnLongWindowMin, elapsedMin))
	rate10 := out.Spend10m / denom10
	rate60 := out.Spend60m / denom60
	ratePerMin := balanceBurnShortWeight*rate10 + balanceBurnLongWeight*rate60
	if ratePerMin <= 0 || math.IsNaN(ratePerMin) || math.IsInf(ratePerMin, 0) {
		out.Idle = true
		return out
	}

	out.RatePerMin = ratePerMin
	out.RatePerHour = ratePerMin * 60.0
	if balance > 0 {
		eta := balance / ratePerMin
		if !math.IsNaN(eta) && !math.IsInf(eta, 0) && eta >= 0 {
			out.HasETA = true
			out.ETAMinutes = eta
		}
	}
	return out
}

func resolveBalanceNotifyStatusLabel(balance, effectiveThreshold float64, metrics burnRateMetrics) string {
	if balance <= 0 {
		return BalanceNotifyStatusExhausted
	}
	if metrics.HasETA && metrics.ETAMinutes <= 10 {
		return BalanceNotifyStatusCritical
	}
	if effectiveThreshold > 0 && balance <= effectiveThreshold {
		return BalanceNotifyStatusBelowThreshold
	}
	if metrics.Idle {
		return BalanceNotifyStatusIdle
	}
	if metrics.WarmingUp {
		return BalanceNotifyStatusWarmingUp
	}
	return BalanceNotifyStatusTracking
}

func (s *BalanceNotifyService) acquireLowBalanceCooldown(ctx context.Context, userID int64) bool {
	ttl := time.Duration(DefaultBalanceLowCooldownMinutes) * time.Minute
	if s.burnRateCache != nil {
		if ok, err := s.burnRateCache.TryAcquireLowCooldown(ctx, userID, ttl); err == nil {
			return ok
		}
	}
	// In-memory fallback so single-node setups also get 30-min anti-spam protection.
	now := time.Now()
	s.lowCooldownMu.Lock()
	defer s.lowCooldownMu.Unlock()
	if s.lowCooldown == nil {
		s.lowCooldown = make(map[int64]time.Time)
	}
	if until, ok := s.lowCooldown[userID]; ok && now.Before(until) {
		return false
	}
	s.lowCooldown[userID] = now.Add(ttl)
	return true
}

func (s *BalanceNotifyService) recordBurnAndEvaluateRunway(ctx context.Context, user *User, oldBalance, newBalance float64) {
	if s == nil || s.burnRateCache == nil || user == nil || user.ID <= 0 {
		return
	}
	cost := oldBalance - newBalance
	if cost <= 0 || math.IsNaN(cost) || math.IsInf(cost, 0) {
		return
	}
	micro := int64(math.Round(cost * balanceBurnMicroUSDPerDollar))
	if micro <= 0 {
		return
	}
	now := time.Now().UTC()
	if err := s.burnRateCache.RecordSpend(ctx, user.ID, micro, now); err != nil {
		return
	}
	if !s.canNotifyBalance(user) {
		return
	}
	globalEnabled, _, rechargeURL := s.getBalanceNotifyConfig(ctx)
	if !globalEnabled {
		return
	}

	buckets, lastSpendAt, err := s.burnRateCache.GetSpendBuckets(ctx, user.ID)
	if err != nil {
		return
	}
	metrics := computeUserBurnRate(buckets, lastSpendAt, now, newBalance)
	prevState, err := s.burnRateCache.GetRunwayState(ctx, user.ID)
	if err != nil {
		return
	}

	eval := EvaluateRunwayTier(RunwayEvalInput{
		Now:        now,
		Balance:    newBalance,
		ETAMinutes: metrics.ETAMinutes,
		HasETA:     metrics.HasETA,
		Tiers:      DefaultBalanceRunwayTiers,
	}, prevState)
	if eval.ShouldNotify || eval.RechargeReset || eval.Rearmed || !prevState.HasLastBalance {
		_ = s.burnRateCache.SaveRunwayState(ctx, user.ID, eval.NextState)
	}
	if !eval.ShouldNotify {
		return
	}

	siteName := s.getSiteName(ctx)
	if s.emailService != nil {
		recipients := s.collectBalanceNotifyRecipients(user)
		if len(recipients) > 0 {
			subject := fmt.Sprintf("[%s] Balance Exhaustion Warning (~%dm left) / 余额预计 %d 分钟后耗尽", siteName, eval.TriggerTier, eval.TriggerTier)
			body := buildBalanceRunwayEmailBody(siteName, user, newBalance, metrics.RatePerHour, eval.TriggerTier, rechargeURL)
			s.sendEmails(ctx, recipients, subject, body, "user_id", user.ID, "tier_minutes", eval.TriggerTier)
		}
	}
	if webhookURL := strings.TrimSpace(user.BalanceNotifyWebhookURL); webhookURL != "" {
		s.dispatchBalanceRunwayWebhook(ctx, user, webhookURL, newBalance, metrics.RatePerHour, eval.TriggerTier)
	}
}

func buildBalanceRunwayEmailBody(siteName string, user *User, balance, burnPerHour float64, tierMinutes int, rechargeURL string) string {
	displayName := user.Username
	if displayName == "" {
		displayName = user.Email
	}
	var b strings.Builder
	_, _ = b.WriteString(`<div style="font-family:sans-serif;max-width:560px;margin:0 auto;padding:20px">`)
	fmt.Fprintf(&b, `<h3>[%s] Balance Exhaustion Countdown / 余额预计耗尽提醒</h3>`, html.EscapeString(siteName))
	fmt.Fprintf(&b, `<p>Hi %s,</p>`, html.EscapeString(displayName))
	fmt.Fprintf(&b, `<p>At your current burn rate (<strong>$%.2f/hr</strong>), your remaining balance of <strong>$%.4f</strong> is estimated to run out in approximately <strong>%d minutes</strong>.</p>`, burnPerHour, balance, tierMinutes)
	fmt.Fprintf(&b, `<p>按您当前的消耗速率（<strong>$%.2f/小时</strong>），剩余余额 <strong>$%.4f</strong> 预计将在约 <strong>%d 分钟</strong> 内耗尽，请及时充值以免影响 API 调用。</p>`, burnPerHour, balance, tierMinutes)
	if strings.TrimSpace(rechargeURL) != "" {
		fmt.Fprintf(&b, `<p><a href="%s">Top up now / 立即充值</a></p>`, html.EscapeString(rechargeURL))
	}
	_, _ = b.WriteString(`</div>`)
	return b.String()
}

func (s *BalanceNotifyService) dispatchBalanceRunwayWebhook(ctx context.Context, user *User, webhookURL string, balance, burnPerHour float64, tierMinutes int) {
	payload := map[string]any{
		"event":              "balance.runway",
		"user_id":            user.ID,
		"balance":            balance,
		"burn_rate_per_hour": burnPerHour,
		"eta_minutes":        tierMinutes,
		"tier_minutes":       tierMinutes,
		"timestamp":          time.Now().UTC().Format(time.RFC3339),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := s.webhookClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		slog.Warn("balance runway webhook failed", "user_id", user.ID, "error", err)
		return
	}
	_ = resp.Body.Close()
}

// GetUserBalanceNotifyStatus returns live burn-rate, ETA countdown, cooldown, and tier status
// for GET /api/v1/user/balance-notify/status.
func (s *BalanceNotifyService) GetUserBalanceNotifyStatus(ctx context.Context, user *User) *BalanceNotifyStatus {
	now := time.Now().UTC()
	tiers := NormalizeRunwayTiers(DefaultBalanceRunwayTiers)
	out := &BalanceNotifyStatus{
		CooldownMinutes: DefaultBalanceLowCooldownMinutes,
		RunwayEnabled:   s != nil && s.burnRateCache != nil,
		RunwayTiers:     tiers,
		Status:          BalanceNotifyStatusIdle,
		UpdatedAt:       now,
	}
	if user == nil {
		return out
	}
	out.Enabled = user.BalanceNotifyEnabled
	out.Balance = user.Balance
	out.TotalRecharged = user.TotalRecharged
	out.ThresholdType = user.BalanceNotifyThresholdType
	if out.ThresholdType == "" {
		out.ThresholdType = thresholdTypeFixed
	}
	out.CustomThreshold = user.BalanceNotifyThreshold

	if s != nil && s.settingRepo != nil {
		globalEnabled, globalThreshold, _ := s.getBalanceNotifyConfig(ctx)
		out.GlobalEnabled = globalEnabled
		out.SystemDefaultThreshold = globalThreshold
		thr := globalThreshold
		if user.BalanceNotifyThreshold != nil {
			thr = *user.BalanceNotifyThreshold
		}
		if thr > 0 {
			out.EffectiveThreshold = resolveBalanceThreshold(thr, out.ThresholdType, user.TotalRecharged)
		}
	}

	var state RunwayTierState
	var metrics burnRateMetrics
	if s != nil && s.burnRateCache != nil {
		if buckets, lastSpendAt, err := s.burnRateCache.GetSpendBuckets(ctx, user.ID); err == nil {
			metrics = computeUserBurnRate(buckets, lastSpendAt, now, user.Balance)
		}
		if st, err := s.burnRateCache.GetRunwayState(ctx, user.ID); err == nil {
			state = st
		}
		if rem, err := s.burnRateCache.LowCooldownRemaining(ctx, user.ID); err == nil && rem > 0 {
			until := now.Add(rem)
			out.CooldownUntil = &until
			out.CooldownRemainingSeconds = int64(rem.Seconds())
		}
	}

	out.BurnRatePerHour = metrics.RatePerHour
	out.Spend10m = metrics.Spend10m
	out.Spend60m = metrics.Spend60m
	out.ActiveBuckets60m = metrics.ActiveBuckets60m
	if metrics.HasETA {
		eta := metrics.ETAMinutes
		out.ETAMinutes = &eta
	}
	out.Status = resolveBalanceNotifyStatusLabel(user.Balance, out.EffectiveThreshold, metrics)

	activeTiers := make([]BalanceNotifyTierView, 0, len(tiers))
	for _, tier := range tiers {
		view := BalanceNotifyTierView{TierMinutes: tier, Status: RunwayTierStatusPending}
		if ts, ok := state.TierSentAt[tier]; ok && !ts.IsZero() {
			view.Status = RunwayTierStatusSent
			tCopy := ts
			view.SentAt = &tCopy
		} else if state.LastTier > 0 && tier > state.LastTier {
			view.Status = RunwayTierStatusSuperseded
		}
		activeTiers = append(activeTiers, view)
	}
	out.ActiveTiers = activeTiers
	return out
}
