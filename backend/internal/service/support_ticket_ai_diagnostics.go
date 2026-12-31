package service

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// SupportTicketDiagnostics holds sanitized, user-scoped diagnostic facts gathered
// before the AI triages or drafts a reply. Never includes secrets, API keys,
// upstream base URLs, internal IPs, or another user's records.
type SupportTicketDiagnostics struct {
	UserAccount      *TicketDiagAccount        `json:"user_account,omitempty"`
	MatchedRequestID string                    `json:"matched_request_id,omitempty"`
	MatchedError     *TicketDiagErrorLog       `json:"matched_error,omitempty"`
	MatchedUsage     *TicketDiagUsageLog       `json:"matched_usage,omitempty"`
	RecentErrors     []TicketDiagErrorLog      `json:"recent_errors,omitempty"`
	RecentUsage      []TicketDiagUsageLog      `json:"recent_usage,omitempty"`
	RecentOrders     []TicketDiagPaymentOrder  `json:"recent_orders,omitempty"`
	ChannelIssues    []TicketDiagChannelHealth `json:"channel_issues,omitempty"`
	CheckedScopes    []string                  `json:"checked_scopes,omitempty"`
}

type TicketDiagAccount struct {
	Status          string  `json:"status"`
	BalanceUSD      float64 `json:"balance_usd"`
	Concurrency     int     `json:"concurrency"`
	ActiveAPIKeys   int     `json:"active_api_keys"`
	DisabledAPIKeys int     `json:"disabled_api_keys"`
	TotalAPIKeys    int     `json:"total_api_keys"`
}

type TicketDiagErrorLog struct {
	CreatedAt           time.Time `json:"created_at"`
	RequestID           string    `json:"request_id,omitempty"`
	Model               string    `json:"model,omitempty"`
	Platform            string    `json:"platform,omitempty"`
	StatusCode          int       `json:"status_code"`
	UpstreamStatusCode  int       `json:"upstream_status_code,omitempty"`
	ErrorPhase          string    `json:"error_phase,omitempty"`
	ErrorType           string    `json:"error_type,omitempty"`
	IsBusinessLimited   bool      `json:"is_business_limited,omitempty"`
	ErrorMessage        string    `json:"error_message,omitempty"`
	UpstreamErrorDetail string    `json:"upstream_error_message,omitempty"`
}

type TicketDiagUsageLog struct {
	CreatedAt       time.Time `json:"created_at"`
	RequestID       string    `json:"request_id,omitempty"`
	Model           string    `json:"model"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	CacheReadTokens int       `json:"cache_read_tokens"`
	DurationMs      int       `json:"duration_ms,omitempty"`
	FirstTokenMs    *int      `json:"first_token_ms,omitempty"`
	ActualCostUSD   float64   `json:"actual_cost_usd"`
}

type TicketDiagPaymentOrder struct {
	CreatedAt    time.Time `json:"created_at"`
	Status       string    `json:"status"`
	OrderType    string    `json:"order_type"`
	PaymentType  string    `json:"payment_type"`
	AmountUSD    float64   `json:"amount_usd"`
	PayAmountUSD float64   `json:"pay_amount_usd"`
	FailedReason string    `json:"failed_reason,omitempty"`
}

type TicketDiagChannelHealth struct {
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	Status    string `json:"status"`
	LatencyMs int    `json:"latency_ms,omitempty"`
	CheckedAt string `json:"checked_at,omitempty"`
}

var (
	diagRequestIDPattern = regexp.MustCompile(`(?i)\b(?:(?:client|local):[a-z0-9_.-]{8,64}|req_[a-z0-9_-]{8,64}|chatcmpl-[a-z0-9_-]{8,64}|msg_[a-z0-9_-]{8,64}|[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})\b`)
	diagURLSanitizer     = regexp.MustCompile(`https?://[^\s"'<>]+`)
	diagSecretSanitizer  = regexp.MustCompile(`\b(?:sk|adm|pk|rk)[-_][A-Za-z0-9_-]{10,}\b`)
	diagIPv4Sanitizer    = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
)

func sanitizeDiagText(raw string, maxRunes int) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = diagSecretSanitizer.ReplaceAllString(s, "[redacted-key]")
	s = diagURLSanitizer.ReplaceAllString(s, "[redacted-url]")
	s = diagIPv4Sanitizer.ReplaceAllString(s, "[redacted-ip]")
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if maxRunes > 0 && len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "..."
	}
	return s
}

func (u TicketDiagUsageLog) ttftLabel() string {
	if u.FirstTokenMs == nil {
		return "—"
	}
	return fmt.Sprintf("%dms", *u.FirstTokenMs)
}

// Preserve the exact billing key, including any special durable-event prefix.
// Look up context aliases only for unprefixed IDs. Never change a billing key.
func diagnosticRequestIDs(id string) (client, local string) {
	if strings.HasPrefix(id, "client:") {
		return strings.TrimPrefix(id, "client:"), ""
	}
	if strings.HasPrefix(id, "local:") {
		return "", strings.TrimPrefix(id, "local:")
	}
	if strings.Contains(id, ":") {
		return "", ""
	}
	return id, id
}

func extractCandidateRequestID(detail *SupportTicketDetail) string {
	if detail == nil {
		return ""
	}
	if rid := strings.TrimSpace(detail.Ticket.RequestID); rid != "" {
		return rid
	}
	// Scan latest user messages first for an embedded request ID.
	for i := len(detail.Messages) - 1; i >= 0; i-- {
		if detail.Messages[i].Role != SupportTicketRoleUser {
			continue
		}
		if match := diagRequestIDPattern.FindString(detail.Messages[i].Body); match != "" {
			return match
		}
	}
	if match := diagRequestIDPattern.FindString(detail.Ticket.Subject); match != "" {
		return match
	}
	return ""
}

// collectTicketDiagnostics pulls strictly user-scoped read-only operational facts
// based on requested diagnostic scopes (empty scopes = collect all).
func (s *SupportTicketAIService) collectTicketDiagnostics(
	ctx context.Context,
	detail *SupportTicketDetail,
	scopes map[string]bool,
) *SupportTicketDiagnostics {
	diag := &SupportTicketDiagnostics{}
	if s == nil || s.db == nil || detail == nil || detail.Ticket.UserID <= 0 {
		return diag
	}
	userID := detail.Ticket.UserID
	want := func(scope string) bool {
		if len(scopes) == 0 {
			return true
		}
		return scopes[scope]
	}

	// Always load account summary (balance, status, key counts) — cheap and high signal.
	if acct := s.queryDiagAccount(ctx, userID); acct != nil {
		diag.UserAccount = acct
		diag.CheckedScopes = append(diag.CheckedScopes, "account")
	}

	// Exact request_id lookup (strictly scoped to userID so no cross-tenant snooping).
	if rid := extractCandidateRequestID(detail); rid != "" {
		diag.MatchedRequestID = rid
		if e := s.queryDiagErrorByRequestID(ctx, userID, rid); e != nil {
			diag.MatchedError = e
		}
		if u := s.queryDiagUsageByRequestID(ctx, userID, rid); u != nil {
			diag.MatchedUsage = u
		}
		diag.CheckedScopes = append(diag.CheckedScopes, "request_id")
	}

	if want("error_logs") {
		if errs := s.queryDiagRecentErrors(ctx, userID); len(errs) > 0 {
			diag.RecentErrors = errs
		}
		diag.CheckedScopes = append(diag.CheckedScopes, "error_logs")
	}

	if want("usage_logs") {
		if logs := s.queryDiagRecentUsage(ctx, userID); len(logs) > 0 {
			diag.RecentUsage = logs
		}
		diag.CheckedScopes = append(diag.CheckedScopes, "usage_logs")
	}

	if want("payments") {
		if orders := s.queryDiagRecentOrders(ctx, userID); len(orders) > 0 {
			diag.RecentOrders = orders
		}
		diag.CheckedScopes = append(diag.CheckedScopes, "payments")
	}

	if want("channel_status") {
		var model string
		if diag.MatchedError != nil {
			model = diag.MatchedError.Model
		} else if diag.MatchedUsage != nil {
			model = diag.MatchedUsage.Model
		}
		if issues := s.queryDiagChannelIssues(ctx, model); len(issues) > 0 {
			diag.ChannelIssues = issues
		}
		diag.CheckedScopes = append(diag.CheckedScopes, "channel_status")
	}

	return diag
}

func (s *SupportTicketAIService) queryDiagAccount(ctx context.Context, userID int64) *TicketDiagAccount {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	var out TicketDiagAccount
	err := s.db.QueryRowContext(qCtx, `
		SELECT COALESCE(status, ''), COALESCE(balance, 0), COALESCE(concurrency, 0)
		FROM users
		WHERE id = $1 AND deleted_at IS NULL`,
		userID,
	).Scan(&out.Status, &out.BalanceUSD, &out.Concurrency)
	if err != nil {
		return nil
	}

	_ = s.db.QueryRowContext(qCtx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'active'),
			COUNT(*) FILTER (WHERE status <> 'active'),
			COUNT(*)
		FROM api_keys
		WHERE user_id = $1 AND deleted_at IS NULL`,
		userID,
	).Scan(&out.ActiveAPIKeys, &out.DisabledAPIKeys, &out.TotalAPIKeys)

	return &out
}

func (s *SupportTicketAIService) queryDiagErrorByRequestID(ctx context.Context, userID int64, requestID string) *TicketDiagErrorLog {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	client, local := diagnosticRequestIDs(requestID)
	var e TicketDiagErrorLog
	var reqID, model, platform, phase, errType, errMsg, upMsg sql.NullString
	var statusCode, upStatus sql.NullInt64
	var bizLimited sql.NullBool
	err := s.db.QueryRowContext(qCtx, `
		SELECT created_at, request_id, COALESCE(NULLIF(requested_model, ''), model), platform,
		       status_code, upstream_status_code, error_phase, error_type,
		       is_business_limited, error_message, upstream_error_message
		FROM ops_error_logs
		WHERE user_id = $1
          AND (request_id = $2 OR client_request_id = NULLIF($3, '') OR request_id = NULLIF($4, ''))
          AND NOT (status_code BETWEEN 200 AND 299 AND COALESCE(error_message, '') LIKE 'Recovered %')
        ORDER BY (client_request_id = $3) DESC NULLS LAST, created_at DESC, id DESC
		LIMIT 1`,
		userID, requestID, client, local,
	).Scan(&e.CreatedAt, &reqID, &model, &platform, &statusCode, &upStatus, &phase, &errType, &bizLimited, &errMsg, &upMsg)
	if err != nil {
		return nil
	}
	e.RequestID = reqID.String
	e.Model = model.String
	e.Platform = platform.String
	e.StatusCode = int(statusCode.Int64)
	e.UpstreamStatusCode = int(upStatus.Int64)
	e.ErrorPhase = phase.String
	e.ErrorType = errType.String
	e.IsBusinessLimited = bizLimited.Bool
	e.ErrorMessage = sanitizeDiagText(errMsg.String, 220)
	e.UpstreamErrorDetail = sanitizeDiagText(upMsg.String, 220)
	return &e
}

func (s *SupportTicketAIService) queryDiagUsageByRequestID(ctx context.Context, userID int64, requestID string) *TicketDiagUsageLog {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	client, local := diagnosticRequestIDs(requestID)
	var u TicketDiagUsageLog
	var reqID sql.NullString
	var durMs, ftMs sql.NullInt64
	err := s.db.QueryRowContext(qCtx, `
		SELECT created_at, request_id, COALESCE(NULLIF(requested_model, ''), model), input_tokens, output_tokens, cache_read_tokens,
		       duration_ms, first_token_ms, actual_cost
		FROM usage_logs
		WHERE user_id = $1 AND request_id IN ($2, 'client:' || NULLIF($3, ''), 'local:' || NULLIF($4, ''))
        ORDER BY (request_id = $2) DESC, created_at DESC, id DESC
		LIMIT 1`,
		userID, requestID, client, local,
	).Scan(&u.CreatedAt, &reqID, &u.Model, &u.InputTokens, &u.OutputTokens, &u.CacheReadTokens, &durMs, &ftMs, &u.ActualCostUSD)
	if err != nil {
		return nil
	}
	u.RequestID = reqID.String
	u.DurationMs = int(durMs.Int64)
	if ftMs.Valid {
		ms := int(ftMs.Int64)
		u.FirstTokenMs = &ms
	}
	return &u
}

func (s *SupportTicketAIService) queryDiagRecentErrors(ctx context.Context, userID int64) []TicketDiagErrorLog {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(qCtx, `
		SELECT created_at, request_id, COALESCE(NULLIF(requested_model, ''), model), platform,
		       status_code, upstream_status_code, error_phase, error_type,
		       is_business_limited, error_message, upstream_error_message
		FROM ops_error_logs
		WHERE user_id = $1 AND created_at >= NOW() - INTERVAL '72 hours'
          AND NOT (status_code BETWEEN 200 AND 299 AND COALESCE(error_message, '') LIKE 'Recovered %')
		ORDER BY created_at DESC
		LIMIT 8`,
		userID,
	)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	out := make([]TicketDiagErrorLog, 0, 8)
	for rows.Next() {
		var e TicketDiagErrorLog
		var reqID, model, platform, phase, errType, errMsg, upMsg sql.NullString
		var statusCode, upStatus sql.NullInt64
		var bizLimited sql.NullBool
		if err := rows.Scan(&e.CreatedAt, &reqID, &model, &platform, &statusCode, &upStatus, &phase, &errType, &bizLimited, &errMsg, &upMsg); err != nil {
			continue
		}
		e.RequestID = reqID.String
		e.Model = model.String
		e.Platform = platform.String
		e.StatusCode = int(statusCode.Int64)
		e.UpstreamStatusCode = int(upStatus.Int64)
		e.ErrorPhase = phase.String
		e.ErrorType = errType.String
		e.IsBusinessLimited = bizLimited.Bool
		e.ErrorMessage = sanitizeDiagText(errMsg.String, 180)
		e.UpstreamErrorDetail = sanitizeDiagText(upMsg.String, 180)
		out = append(out, e)
	}
	return out
}

func (s *SupportTicketAIService) queryDiagRecentUsage(ctx context.Context, userID int64) []TicketDiagUsageLog {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(qCtx, `
		SELECT created_at, request_id, COALESCE(NULLIF(requested_model, ''), model), input_tokens, output_tokens, cache_read_tokens,
		       duration_ms, first_token_ms, actual_cost
		FROM usage_logs
		WHERE user_id = $1 AND created_at >= NOW() - INTERVAL '72 hours'
		ORDER BY created_at DESC
		LIMIT 6`,
		userID,
	)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	out := make([]TicketDiagUsageLog, 0, 6)
	for rows.Next() {
		var u TicketDiagUsageLog
		var reqID sql.NullString
		var durMs, ftMs sql.NullInt64
		if err := rows.Scan(&u.CreatedAt, &reqID, &u.Model, &u.InputTokens, &u.OutputTokens, &u.CacheReadTokens, &durMs, &ftMs, &u.ActualCostUSD); err != nil {
			continue
		}
		u.RequestID = reqID.String
		u.DurationMs = int(durMs.Int64)
		if ftMs.Valid {
			ms := int(ftMs.Int64)
			u.FirstTokenMs = &ms
		}
		out = append(out, u)
	}
	return out
}

func (s *SupportTicketAIService) queryDiagRecentOrders(ctx context.Context, userID int64) []TicketDiagPaymentOrder {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(qCtx, `
		SELECT created_at, status, order_type, payment_type, amount, pay_amount, COALESCE(failed_reason, '')
		FROM payment_orders
		WHERE user_id = $1 AND created_at >= NOW() - INTERVAL '30 days'
		ORDER BY created_at DESC
		LIMIT 5`,
		userID,
	)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	out := make([]TicketDiagPaymentOrder, 0, 5)
	for rows.Next() {
		var o TicketDiagPaymentOrder
		var failedReason string
		if err := rows.Scan(&o.CreatedAt, &o.Status, &o.OrderType, &o.PaymentType, &o.AmountUSD, &o.PayAmountUSD, &failedReason); err != nil {
			continue
		}
		o.FailedReason = sanitizeDiagText(failedReason, 160)
		out = append(out, o)
	}
	return out
}

func (s *SupportTicketAIService) queryDiagChannelIssues(ctx context.Context, model string) []TicketDiagChannelHealth {
	qCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	// Never treat dormant V1 histories as evidence for the V2 traffic dashboard.
	if s.settings == nil {
		return nil
	}
	settings, err := s.settings.GetMultiple(qCtx, []string{SettingKeyChannelMonitorEnabled, SettingKeyChannelMonitorMode})
	if err != nil || isFalseSettingValue(settings[SettingKeyChannelMonitorEnabled]) || normalizeChannelMonitorMode(settings[SettingKeyChannelMonitorMode]) != ChannelMonitorModeV1 {
		return nil
	}

	// Select the latest check before filtering failures so recovery clears the alert.
	// Ignore removed models, old samples and pure quota monitors.
	rows, err := s.db.QueryContext(qCtx, `
		SELECT m.provider, configured.model, h.status, COALESCE(h.latency_ms,0), h.checked_at
		FROM channel_monitors m
		CROSS JOIN LATERAL (
		  SELECT m.primary_model AS model
		  UNION SELECT jsonb_array_elements_text(
		    CASE WHEN jsonb_typeof(m.extra_models) = 'array' THEN m.extra_models ELSE '[]'::jsonb END
		  )
		) configured
		JOIN LATERAL (
		  SELECT status, latency_ms, checked_at FROM channel_monitor_histories
		  WHERE monitor_id = m.id AND model = configured.model
		  ORDER BY checked_at DESC, id DESC LIMIT 1
		) h ON TRUE
		WHERE m.enabled AND m.check_mode <> 'quota' AND h.status IN ('degraded','error','failed')
		  AND ($1 = '' OR configured.model = $1)
		  AND h.checked_at > NOW() - (2 * (m.interval_seconds + m.jitter_seconds) + $2::int) * INTERVAL '1 second'
		  AND h.checked_at <= NOW()
		ORDER BY h.checked_at DESC, m.id, configured.model LIMIT 6`,
		model, int((monitorRequestTimeout + monitorPingTimeout + monitorRunOneBuffer).Seconds()))
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()

	out := make([]TicketDiagChannelHealth, 0, 6)
	for rows.Next() {
		var ch TicketDiagChannelHealth
		var checkedAt time.Time
		if err := rows.Scan(&ch.Provider, &ch.Model, &ch.Status, &ch.LatencyMs, &checkedAt); err != nil {
			continue
		}
		ch.CheckedAt = checkedAt.UTC().Format("2006-01-02 15:04 UTC")
		out = append(out, ch)
	}
	return out
}

// FormatSummary renders the collected diagnostic facts into a concise, sanitized
// plain-text block suitable for both SystemOne `state` and OpenAI prompts.
func (d *SupportTicketDiagnostics) FormatSummary() string {
	if d == nil {
		return "No diagnostic records available."
	}
	var b strings.Builder
	if d.UserAccount != nil {
		fmt.Fprintf(&b, "Account: status=%s, balance=$%.4f, concurrency=%d, api_keys=%d active / %d disabled\n",
			d.UserAccount.Status, d.UserAccount.BalanceUSD, d.UserAccount.Concurrency,
			d.UserAccount.ActiveAPIKeys, d.UserAccount.DisabledAPIKeys)
	}
	if d.MatchedRequestID != "" {
		fmt.Fprintf(&b, "Request ID lookup (%s):\n", d.MatchedRequestID)
		if d.MatchedError != nil {
			fmt.Fprintf(&b, "  - ErrorLog: time=%s model=%s status=%d recorded_upstream_status=%d phase=%s type=%s biz_limited=%v msg=%q upstream_msg=%q\n",
				d.MatchedError.CreatedAt.UTC().Format("2006-01-02 15:04:05Z"),
				d.MatchedError.Model, d.MatchedError.StatusCode, d.MatchedError.UpstreamStatusCode,
				d.MatchedError.ErrorPhase, d.MatchedError.ErrorType, d.MatchedError.IsBusinessLimited,
				d.MatchedError.ErrorMessage, d.MatchedError.UpstreamErrorDetail)
		}
		if d.MatchedUsage != nil {
			fmt.Fprintf(&b, "  - UsageLog: time=%s model=%s in=%d out=%d cache_read=%d ttft=%s dur=%dms cost=$%.6f\n",
				d.MatchedUsage.CreatedAt.UTC().Format("2006-01-02 15:04:05Z"),
				d.MatchedUsage.Model, d.MatchedUsage.InputTokens, d.MatchedUsage.OutputTokens,
				d.MatchedUsage.CacheReadTokens, d.MatchedUsage.ttftLabel(), d.MatchedUsage.DurationMs, d.MatchedUsage.ActualCostUSD)
		}
		if d.MatchedError == nil && d.MatchedUsage == nil {
			_, _ = b.WriteString("  - No matching usage or error log found under this user account.\n")
		}
	}
	if len(d.RecentErrors) > 0 {
		fmt.Fprintf(&b, "Recent Error Logs (last 72h, %d shown):\n", len(d.RecentErrors))
		for _, e := range d.RecentErrors {
			fmt.Fprintf(&b, "  - %s model=%s status=%d up_status=%d type=%s phase=%s msg=%q\n",
				e.CreatedAt.UTC().Format("01-02 15:04Z"), e.Model, e.StatusCode, e.UpstreamStatusCode,
				e.ErrorType, e.ErrorPhase, diagFirstNonEmpty(e.ErrorMessage, e.UpstreamErrorDetail))
		}
	} else {
		_, _ = b.WriteString("No recent error evidence available.\n")
	}
	if len(d.RecentUsage) > 0 {
		fmt.Fprintf(&b, "Recent Successful Usage Logs (last 72h, %d shown):\n", len(d.RecentUsage))
		for _, u := range d.RecentUsage {
			fmt.Fprintf(&b, "  - %s model=%s in=%d out=%d ttft=%s dur=%dms cost=$%.5f\n",
				u.CreatedAt.UTC().Format("01-02 15:04Z"), u.Model, u.InputTokens, u.OutputTokens,
				u.ttftLabel(), u.DurationMs, u.ActualCostUSD)
		}
	} else {
		_, _ = b.WriteString("Recent Successful Usage Logs (last 72h): none found.\n")
	}
	if len(d.RecentOrders) > 0 {
		fmt.Fprintf(&b, "Recent Payment Orders (last 30d, %d shown):\n", len(d.RecentOrders))
		for _, o := range d.RecentOrders {
			fmt.Fprintf(&b, "  - %s status=%s type=%s/%s amount=$%.2f pay=$%.2f failed_reason=%q\n",
				o.CreatedAt.UTC().Format("01-02 15:04Z"), o.Status, o.OrderType, o.PaymentType,
				o.AmountUSD, o.PayAmountUSD, o.FailedReason)
		}
	}
	if len(d.ChannelIssues) > 0 {
		fmt.Fprintf(&b, "Active Channel Monitor Degraded/Failed Alerts (%d):\n", len(d.ChannelIssues))
		for _, ch := range d.ChannelIssues {
			fmt.Fprintf(&b, "  - provider=%s model=%s status=%s latency=%dms (%s)\n",
				ch.Provider, ch.Model, ch.Status, ch.LatencyMs, ch.CheckedAt)
		}
	} else {
		_, _ = b.WriteString("Active Channel Monitor Alerts: all monitored channels operational.\n")
	}
	return sanitizeDiagTextPreserveNewlines(b.String(), 4200)
}

func diagFirstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func sanitizeDiagTextPreserveNewlines(raw string, maxRunes int) string {
	runes := []rune(raw)
	if maxRunes > 0 && len(runes) > maxRunes {
		return string(runes[:maxRunes]) + "\n...(truncated)"
	}
	return raw
}
