package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
)

const (
	SupportTicketEmailCreated    = "ticket_created"
	SupportTicketEmailUserReply  = "user_reply"
	SupportTicketEmailStaffReply = "staff_reply"

	SupportTicketEmailModeSmart      = "smart"
	SupportTicketEmailModeEveryReply = "every_reply"
	SupportTicketEmailModeCreateOnly = "create_only"
	SupportTicketEmailModeOff        = "off"

	SettingKeySupportTicketEmailConfig = "support_ticket_email_config"

	defaultSupportTicketEmailDebounceSeconds  = 120
	maxSupportTicketEmailDebounceSeconds      = 600
	defaultSupportTicketEmailCooldownMinutes  = 30
	maxSupportTicketEmailCooldownMinutes      = 1440
	supportTicketEmailAITriageWaitDelaySecond = 45
)

// SupportTicketEmailSettings controls how and how often support ticket email
// notifications are delivered to administrators and ticket owners.
type SupportTicketEmailSettings struct {
	Mode                 string `json:"mode"`
	DebounceSeconds      int    `json:"debounce_seconds"`
	CooldownMinutes      int    `json:"cooldown_minutes"`
	NotifyOnAIReply      bool   `json:"notify_on_ai_reply"`
	AdminNotifyOnlyHuman bool   `json:"admin_notify_only_human"`
	SkipIfRead           bool   `json:"skip_if_read"`
}

func DefaultSupportTicketEmailSettings() SupportTicketEmailSettings {
	return SupportTicketEmailSettings{
		Mode:                 SupportTicketEmailModeSmart,
		DebounceSeconds:      defaultSupportTicketEmailDebounceSeconds,
		CooldownMinutes:      defaultSupportTicketEmailCooldownMinutes,
		NotifyOnAIReply:      false,
		AdminNotifyOnlyHuman: false,
		SkipIfRead:           true,
	}
}

func normalizeSupportTicketEmailSettings(in SupportTicketEmailSettings) SupportTicketEmailSettings {
	out := in
	switch strings.TrimSpace(strings.ToLower(out.Mode)) {
	case SupportTicketEmailModeSmart, SupportTicketEmailModeEveryReply, SupportTicketEmailModeCreateOnly, SupportTicketEmailModeOff:
		out.Mode = strings.TrimSpace(strings.ToLower(out.Mode))
	default:
		out.Mode = SupportTicketEmailModeSmart
	}
	if out.DebounceSeconds < 0 {
		out.DebounceSeconds = 0
	} else if out.DebounceSeconds > maxSupportTicketEmailDebounceSeconds {
		out.DebounceSeconds = maxSupportTicketEmailDebounceSeconds
	}
	if out.CooldownMinutes < 0 {
		out.CooldownMinutes = 0
	} else if out.CooldownMinutes > maxSupportTicketEmailCooldownMinutes {
		out.CooldownMinutes = maxSupportTicketEmailCooldownMinutes
	}
	return out
}

func validateSupportTicketEmailSettings(in SupportTicketEmailSettings) (SupportTicketEmailSettings, error) {
	mode := strings.TrimSpace(strings.ToLower(in.Mode))
	switch mode {
	case SupportTicketEmailModeSmart, SupportTicketEmailModeEveryReply, SupportTicketEmailModeCreateOnly, SupportTicketEmailModeOff:
	default:
		return SupportTicketEmailSettings{}, infraerrors.BadRequest(
			"INVALID_TICKET_EMAIL_MODE",
			"Invalid email notification mode (allowed: smart, every_reply, create_only, off)",
		)
	}
	if in.DebounceSeconds < 0 || in.DebounceSeconds > maxSupportTicketEmailDebounceSeconds {
		return SupportTicketEmailSettings{}, infraerrors.BadRequest(
			"INVALID_TICKET_EMAIL_DEBOUNCE",
			fmt.Sprintf("Debounce seconds must be between 0 and %d", maxSupportTicketEmailDebounceSeconds),
		)
	}
	if in.CooldownMinutes < 0 || in.CooldownMinutes > maxSupportTicketEmailCooldownMinutes {
		return SupportTicketEmailSettings{}, infraerrors.BadRequest(
			"INVALID_TICKET_EMAIL_COOLDOWN",
			fmt.Sprintf("Cooldown minutes must be between 0 and %d", maxSupportTicketEmailCooldownMinutes),
		)
	}
	in.Mode = mode
	return in, nil
}

// GetSupportTicketEmailSettings loads support ticket email notification settings,
// falling back to sensible anti-spam defaults when unconfigured.
func (s *SettingService) GetSupportTicketEmailSettings(ctx context.Context) (SupportTicketEmailSettings, error) {
	defaults := DefaultSupportTicketEmailSettings()
	if s == nil || s.settingRepo == nil {
		return defaults, nil
	}
	raw, err := s.settingRepo.GetValue(ctx, SettingKeySupportTicketEmailConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return defaults, nil
		}
		return defaults, err
	}
	if strings.TrimSpace(raw) == "" {
		return defaults, nil
	}
	parsed := defaults
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		slog.Warn("Invalid support_ticket_email_config JSON; falling back to defaults", "error", err)
		return defaults, nil
	}
	return normalizeSupportTicketEmailSettings(parsed), nil
}

// UpdateSupportTicketEmailSettings validates and persists support ticket email settings.
func (s *SettingService) UpdateSupportTicketEmailSettings(ctx context.Context, input SupportTicketEmailSettings) (SupportTicketEmailSettings, error) {
	if s == nil || s.settingRepo == nil {
		return SupportTicketEmailSettings{}, infraerrors.ServiceUnavailable("SETTINGS_UNAVAILABLE", "Settings service is unavailable")
	}
	validated, err := validateSupportTicketEmailSettings(input)
	if err != nil {
		return SupportTicketEmailSettings{}, err
	}
	payload, err := json.Marshal(validated)
	if err != nil {
		return SupportTicketEmailSettings{}, err
	}
	if err := s.settingRepo.Set(ctx, SettingKeySupportTicketEmailConfig, string(payload)); err != nil {
		return SupportTicketEmailSettings{}, err
	}
	return validated, nil
}

type supportTicketMailer interface {
	SendEmail(context.Context, string, string, string) error
}

type SupportTicketEmailWorker struct {
	db       *sql.DB
	mailer   supportTicketMailer
	users    UserRepository
	ops      *OpsService
	settings *SettingService
	locales  *NotificationEmailService
	nowFn    func() time.Time
	cancel   context.CancelFunc
	done     chan struct{}
}

type supportTicketEmailJob struct {
	messageID        int64
	ticketID         int64
	ownerID          int64
	event            string
	attempt          int
	sent             []string
	ticketStatus     string
	messageRole      string
	messageCreatedAt time.Time
	userLastReadAt   sql.NullTime
	staffLastReadAt  sql.NullTime
	aiTriageRaw      sql.NullString
	messageCount     int
}

type supportTicketDeliveryContext struct {
	pendingIDs                 []int64
	latestPendingAt            time.Time
	maxPendingID               int64
	lastSentAt                 sql.NullTime
	oppositeReplyAfterLastSent bool
	oppositeReplyAfterLatest   bool
	assistantRepliedAfterJob   bool
}

type supportTicketEmailRecipient struct {
	address string
	userID  int64
}

func (w *SupportTicketEmailWorker) now() time.Time {
	if w != nil && w.nowFn != nil {
		return w.nowFn()
	}
	return time.Now()
}

func (w *SupportTicketEmailWorker) loadEmailSettings(ctx context.Context) SupportTicketEmailSettings {
	if w == nil || w.settings == nil {
		return DefaultSupportTicketEmailSettings()
	}
	cfg, err := w.settings.GetSupportTicketEmailSettings(ctx)
	if err != nil {
		slog.Warn("Failed to load support ticket email settings; using defaults", "error", err)
		return DefaultSupportTicketEmailSettings()
	}
	return cfg
}

func (w *SupportTicketEmailWorker) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.done = make(chan struct{})
	go func() {
		defer close(w.done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			for i := 0; i < 8 && ctx.Err() == nil; i++ {
				ok, err := w.deliverNext(ctx)
				if err != nil && ctx.Err() == nil {
					slog.Warn("Support ticket email outbox failed", "error", err)
				}
				if !ok || err != nil {
					break
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (w *SupportTicketEmailWorker) Stop() {
	if w == nil || w.cancel == nil {
		return
	}
	w.cancel()
	<-w.done
}

func (w *SupportTicketEmailWorker) deliverNext(ctx context.Context) (bool, error) {
	cfg := w.loadEmailSettings(ctx)
	replyDebounceSec := 0
	createDelaySec := 0
	if cfg.Mode == SupportTicketEmailModeSmart {
		replyDebounceSec = cfg.DebounceSeconds
		if cfg.AdminNotifyOnlyHuman {
			createDelaySec = supportTicketEmailAITriageWaitDelaySecond
		}
	}

	var job supportTicketEmailJob
	err := w.db.QueryRowContext(ctx, `WITH candidate AS (
		SELECT o.message_id FROM support_ticket_email_outbox o
		JOIN support_ticket_messages m ON m.id = o.message_id
		WHERE o.finished_at IS NULL
		  AND o.next_attempt_at <= NOW()
		  AND (o.lease_until IS NULL OR o.lease_until <= NOW())
		  AND (
			o.attempts > 0
			OR $1 = 0 AND $2 = 0
			OR (o.event = 'ticket_created' AND ($2 = 0 OR m.created_at + make_interval(secs => $2) <= NOW()))
			OR (o.event <> 'ticket_created' AND ($1 = 0 OR m.created_at + make_interval(secs => $1) <= NOW()))
		  )
		ORDER BY o.next_attempt_at, o.message_id LIMIT 1 FOR UPDATE OF o SKIP LOCKED
	), claimed AS (
		UPDATE support_ticket_email_outbox o
		SET attempts=o.attempts+1, lease_until=NOW()+INTERVAL '5 minutes'
		FROM candidate WHERE o.message_id=candidate.message_id
		RETURNING o.message_id,o.event,o.attempts,o.sent_recipients
	)
	SELECT c.message_id,c.event,c.attempts,c.sent_recipients,t.id,t.user_id,t.status,m.role,m.created_at,
		t.user_last_read_at,t.staff_last_read_at,t.ai_triage
	FROM claimed c
	JOIN support_ticket_messages m ON m.id=c.message_id
	JOIN support_tickets t ON t.id=m.ticket_id`, replyDebounceSec, createDelaySec).Scan(
		&job.messageID, &job.event, &job.attempt, pq.Array(&job.sent),
		&job.ticketID, &job.ownerID, &job.ticketStatus, &job.messageRole, &job.messageCreatedAt,
		&job.userLastReadAt, &job.staffLastReadAt, &job.aiTriageRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	job.messageCount = 1

	// Keep one attempt shorter than the claim lease even when multiple SMTP recipients fail.
	ctx, cancelAttempt := context.WithTimeout(ctx, 90*time.Second)
	defer cancelAttempt()

	var coalescedIDs []int64
	// Only apply suppression and coalescing before any recipient has accepted this job.
	if len(job.sent) == 0 {
		switch {
		case cfg.Mode == SupportTicketEmailModeOff:
			return true, w.finish(ctx, job, "skipped_disabled", false, nil)
		case cfg.Mode == SupportTicketEmailModeCreateOnly && job.event != SupportTicketEmailCreated:
			return true, w.finish(ctx, job, "skipped_create_only", false, nil)
		case job.event == SupportTicketEmailStaffReply && job.messageRole == SupportTicketRoleAssistant && !cfg.NotifyOnAIReply:
			return true, w.finish(ctx, job, "skipped_ai_reply", false, nil)
		case cfg.Mode == SupportTicketEmailModeSmart:
			delivCtx, ctxErr := w.loadTicketDeliveryContext(ctx, job, cfg)
			if ctxErr != nil {
				return true, w.finish(ctx, job, "delivery_context_failed", true, nil)
			}
			skipReason := w.evaluateSmartSuppression(job, delivCtx, cfg)
			if skipReason != "" {
				return true, w.finish(ctx, job, skipReason, false, delivCtx.pendingIDs)
			}
			coalescedIDs = delivCtx.pendingIDs
			job.messageCount = 1 + len(coalescedIDs)
		}
	}

	recipients, err := w.resolveRecipients(ctx, job)
	if err != nil {
		return true, w.finish(ctx, job, "recipient_unavailable", true, nil)
	}
	if len(recipients) == 0 {
		return true, w.finish(ctx, job, "recipient_unavailable", false, coalescedIDs)
	}
	var frontendURL string
	if w.settings != nil {
		frontendURL = w.settings.GetFrontendURL(ctx)
	}
	var failure string
	for _, recipient := range recipients {
		if ctx.Err() != nil {
			failure = "interrupted"
			break
		}
		key := notificationEmailHash(recipient.address)
		if slices.Contains(job.sent, key) {
			continue
		}
		locale := w.locales.ResolveRecipientLocale(ctx, recipient.userID, recipient.address)
		subject, body := supportTicketEmailContent(job, locale, frontendURL)
		if err := w.mailer.SendEmail(ctx, recipient.address, subject, body); err != nil {
			if errors.Is(err, ErrEmailNotConfigured) {
				failure = "smtp_not_configured"
				break
			}
			failure = "smtp_failed"
			continue
		}
		// Save each accepted recipient so a retry after partial success does not resend it.
		saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		result, err := w.db.ExecContext(saveCtx, `UPDATE support_ticket_email_outbox
			SET sent_recipients=array_append(sent_recipients,$3),lease_until=NOW()+INTERVAL '5 minutes'
			WHERE message_id=$1 AND attempts=$2`, job.messageID, job.attempt, key)
		cancel()
		if err != nil {
			return true, err
		}
		updated, err := result.RowsAffected()
		if err != nil || updated == 0 {
			return true, err
		}
	}
	if failure != "" {
		return true, w.finish(ctx, job, failure, true, nil)
	}
	return true, w.finish(ctx, job, "", false, coalescedIDs)
}

func (w *SupportTicketEmailWorker) loadTicketDeliveryContext(
	ctx context.Context,
	job supportTicketEmailJob,
	cfg SupportTicketEmailSettings,
) (supportTicketDeliveryContext, error) {
	isAdmin := job.event != SupportTicketEmailStaffReply
	var out supportTicketDeliveryContext
	var pending pq.Int64Array
	err := w.db.QueryRowContext(ctx, `WITH pending AS (
		SELECT o.message_id, m.created_at
		FROM support_ticket_email_outbox o
		JOIN support_ticket_messages m ON m.id = o.message_id
		WHERE m.ticket_id = $1
		  AND o.finished_at IS NULL
		  AND o.message_id <> $2
		  AND (
			($3 AND o.event IN ('ticket_created', 'user_reply'))
			OR (NOT $3 AND o.event = 'staff_reply' AND ($4 OR m.role <> 'assistant'))
		  )
	), pending_agg AS (
		SELECT COALESCE(array_agg(message_id ORDER BY message_id), '{}'::bigint[]) AS ids,
			COALESCE(MAX(created_at), $5) AS latest_at,
			COALESCE(MAX(message_id), $2) AS max_id
		FROM pending
	), last_sent AS (
		SELECT o.finished_at, o.message_id
		FROM support_ticket_email_outbox o
		JOIN support_ticket_messages m ON m.id = o.message_id
		WHERE m.ticket_id = $1
		  AND o.finished_at IS NOT NULL
		  AND o.last_error = ''
		  AND (
			($3 AND o.event IN ('ticket_created', 'user_reply'))
			OR (NOT $3 AND o.event = 'staff_reply')
		  )
		ORDER BY o.finished_at DESC, o.message_id DESC
		LIMIT 1
	)
	SELECT p.ids,
		GREATEST(p.latest_at, $5),
		GREATEST(p.max_id, $2),
		ls.finished_at,
		EXISTS (
			SELECT 1 FROM support_ticket_messages m
			WHERE m.ticket_id = $1
			  AND ls.message_id IS NOT NULL
			  AND m.id > ls.message_id
			  AND (($3 AND m.role = 'staff') OR (NOT $3 AND m.role = 'user'))
		),
		EXISTS (
			SELECT 1 FROM support_ticket_messages m
			WHERE m.ticket_id = $1
			  AND m.id > GREATEST(p.max_id, $2)
			  AND (($3 AND m.role = 'staff') OR (NOT $3 AND m.role = 'user'))
		),
		EXISTS (
			SELECT 1 FROM support_ticket_messages m
			WHERE m.ticket_id = $1
			  AND m.id > GREATEST(p.max_id, $2)
			  AND m.role = 'assistant'
		)
	FROM pending_agg p
	LEFT JOIN last_sent ls ON TRUE`,
		job.ticketID, job.messageID, isAdmin, cfg.NotifyOnAIReply, job.messageCreatedAt,
	).Scan(
		&pending,
		&out.latestPendingAt,
		&out.maxPendingID,
		&out.lastSentAt,
		&out.oppositeReplyAfterLastSent,
		&out.oppositeReplyAfterLatest,
		&out.assistantRepliedAfterJob,
	)
	if err != nil {
		return out, err
	}
	if len(pending) > 0 {
		out.pendingIDs = []int64(pending)
	}
	return out, nil
}

func (w *SupportTicketEmailWorker) evaluateSmartSuppression(
	job supportTicketEmailJob,
	delivCtx supportTicketDeliveryContext,
	cfg SupportTicketEmailSettings,
) string {
	isAdmin := job.event != SupportTicketEmailStaffReply
	latestAt := delivCtx.latestPendingAt
	if latestAt.IsZero() {
		latestAt = job.messageCreatedAt
	}

	// Closed tickets no longer need an admin follow-up reminder.
	if isAdmin && job.event == SupportTicketEmailUserReply && job.ticketStatus == SupportTicketClosed {
		return "skipped_ticket_closed"
	}

	// Opposite side already replied during the debounce window.
	if delivCtx.oppositeReplyAfterLatest {
		return "skipped_already_replied"
	}

	// Recipient already viewed the ticket after the latest pending message.
	if cfg.SkipIfRead {
		if isAdmin && job.staffLastReadAt.Valid && !job.staffLastReadAt.Time.Before(latestAt) {
			return "skipped_already_read"
		}
		if !isAdmin && job.userLastReadAt.Valid && !job.userLastReadAt.Time.Before(latestAt) {
			return "skipped_already_read"
		}
	}

	// Admin opted into receiving notifications only when AI did not resolve it or flagged needs_human.
	if isAdmin && cfg.AdminNotifyOnlyHuman && delivCtx.assistantRepliedAfterJob && job.aiTriageRaw.Valid && strings.TrimSpace(job.aiTriageRaw.String) != "" {
		var triage SupportTicketAITriage
		if err := json.Unmarshal([]byte(job.aiTriageRaw.String), &triage); err == nil && !triage.NeedsHuman {
			return "skipped_ai_handled"
		}
	}

	// Turn-based suppression + per-ticket cooldown (never suppress the very first ticket_created alert).
	if job.event != SupportTicketEmailCreated && delivCtx.lastSentAt.Valid {
		readSinceLastSent := (isAdmin && job.staffLastReadAt.Valid && job.staffLastReadAt.Time.After(delivCtx.lastSentAt.Time)) ||
			(!isAdmin && job.userLastReadAt.Valid && job.userLastReadAt.Time.After(delivCtx.lastSentAt.Time))
		if !delivCtx.oppositeReplyAfterLastSent && !readSinceLastSent {
			return "skipped_turn_notified"
		}
		if cfg.CooldownMinutes > 0 && w.now().Sub(delivCtx.lastSentAt.Time) < time.Duration(cfg.CooldownMinutes)*time.Minute {
			return "skipped_cooldown"
		}
	}

	return ""
}

func (w *SupportTicketEmailWorker) finish(ctx context.Context, job supportTicketEmailJob, reason string, retry bool, coalescedIDs []int64) error {
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if retry {
		delay := time.Minute << min(job.attempt-1, 6)
		slog.Warn("Support ticket email deferred", "ticket_id", job.ticketID, "message_id", job.messageID, "attempt", job.attempt, "reason", reason)
		_, err := w.db.ExecContext(saveCtx, `UPDATE support_ticket_email_outbox SET lease_until=NULL,last_error=$3,
			next_attempt_at=NOW()+$4*INTERVAL '1 second' WHERE message_id=$1 AND attempts=$2`, job.messageID, job.attempt, reason, int64(delay/time.Second))
		return err
	}
	_, err := w.db.ExecContext(saveCtx, `UPDATE support_ticket_email_outbox SET lease_until=NULL,last_error=$3,finished_at=NOW()
		WHERE message_id=$1 AND attempts=$2`, job.messageID, job.attempt, reason)
	if err != nil {
		return err
	}
	if len(coalescedIDs) > 0 {
		batchReason := "coalesced"
		if reason != "" {
			batchReason = reason
		}
		if _, batchErr := w.db.ExecContext(saveCtx, `UPDATE support_ticket_email_outbox
			SET lease_until=NULL,last_error=$2,finished_at=NOW()
			WHERE message_id = ANY($1) AND finished_at IS NULL`, pq.Array(coalescedIDs), batchReason); batchErr != nil {
			slog.Warn("Failed to finalize coalesced ticket email rows", "ticket_id", job.ticketID, "error", batchErr)
		}
	}
	return nil
}

func (w *SupportTicketEmailWorker) resolveRecipients(ctx context.Context, job supportTicketEmailJob) ([]supportTicketEmailRecipient, error) {
	if job.event == SupportTicketEmailStaffReply {
		owner, err := w.users.GetByID(ctx, job.ownerID)
		if err != nil && !errors.Is(err, ErrUserNotFound) {
			return nil, err
		}
		if owner == nil || !owner.IsActive() {
			return nil, nil
		}
		if address := supportTicketEmailAddress(owner.Email); address != "" {
			return []supportTicketEmailRecipient{{address: address, userID: owner.ID}}, nil
		}
		return nil, nil
	}
	cfg, err := w.ops.GetEmailNotificationConfig(ctx)
	if err != nil {
		return nil, err
	}
	if cfg.Alert.Enabled {
		var recipients []supportTicketEmailRecipient
		seen := make(map[string]bool)
		for _, raw := range cfg.Alert.Recipients {
			address := supportTicketEmailAddress(raw)
			key := strings.ToLower(address)
			if address != "" && !seen[key] {
				seen[key] = true
				recipients = append(recipients, supportTicketEmailRecipient{address: address})
			}
		}
		if len(recipients) > 0 {
			return recipients, nil
		}
	}
	admin, err := w.users.GetFirstAdmin(ctx)
	if err != nil {
		return nil, err
	}
	if admin != nil && admin.IsActive() {
		if address := supportTicketEmailAddress(admin.Email); address != "" {
			return []supportTicketEmailRecipient{{address: address, userID: admin.ID}}, nil
		}
	}
	return nil, errors.New("no support ticket alert recipient")
}

func supportTicketEmailAddress(raw string) string {
	address, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil || isReservedEmail(address.Address) {
		return ""
	}
	return address.Address
}

func supportTicketEmailContent(job supportTicketEmailJob, locale, frontendURL string) (string, string) {
	admin := job.event != SupportTicketEmailStaffReply
	section, path := "Online tickets", "tickets"
	if admin {
		section, path = "Ticket management", "admin/tickets"
	}
	count := max(job.messageCount, 1)
	var subject, instruction string
	if locale == notificationEmailLocaleChinese {
		switch job.event {
		case SupportTicketEmailCreated:
			subject = fmt.Sprintf("收到新工单 #%d", job.ticketID)
		case SupportTicketEmailUserReply:
			if count > 1 {
				subject = fmt.Sprintf("工单有 %d 条用户新回复 #%d", count, job.ticketID)
			} else {
				subject = fmt.Sprintf("工单有用户回复 #%d", job.ticketID)
			}
		default:
			if count > 1 {
				subject = fmt.Sprintf("客服发送了 %d 条工单新回复 #%d", count, job.ticketID)
			} else {
				subject = fmt.Sprintf("客服已回复工单 #%d", job.ticketID)
			}
		}
		section = "在线工单"
		if admin {
			section = "工单管理"
		}
		instruction = "请登录后打开「%s」查看。"
	} else {
		switch job.event {
		case SupportTicketEmailCreated:
			subject = fmt.Sprintf("New support ticket #%d", job.ticketID)
		case SupportTicketEmailUserReply:
			if count > 1 {
				subject = fmt.Sprintf("%d new messages from the ticket owner #%d", count, job.ticketID)
			} else {
				subject = fmt.Sprintf("New message from the ticket owner #%d", job.ticketID)
			}
		default:
			if count > 1 {
				subject = fmt.Sprintf("Support sent %d new replies to your ticket #%d", count, job.ticketID)
			} else {
				subject = fmt.Sprintf("Support replied to your ticket #%d", job.ticketID)
			}
		}
		instruction = "Sign in and open %s to view the conversation."
	}
	section = html.EscapeString(section)
	if base, err := url.Parse(strings.TrimSpace(frontendURL)); err == nil && base.Hostname() != "" && base.User == nil && (base.Scheme == "http" || base.Scheme == "https") {
		base.RawQuery, base.Fragment, base.RawFragment, base.ForceQuery = "", "", "", false
		section = fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(base.JoinPath(path).String()), section)
	}
	return subject, "<p>" + html.EscapeString(subject) + "</p><p>" + fmt.Sprintf(instruction, section) + "</p>"
}
