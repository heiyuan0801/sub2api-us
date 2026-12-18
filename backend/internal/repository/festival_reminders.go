package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// The existing announcement dispatcher snapshots recipients and retries delivery.
// Its outbox row and our per-campaign phase marker must commit together.
func (r *rewardActivityRepository) queueFestivalReminder(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var raw string
	var now time.Time
	err = tx.QueryRowContext(ctx, "SELECT value, statement_timestamp() FROM settings WHERE key=$1 FOR SHARE", service.FestivalSettingKey).Scan(&raw, &now)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	all, err := service.ReadFestivals(raw)
	if err != nil {
		return err
	}
	c := service.PickFestival(all, "", now)
	if c == nil {
		return nil
	}
	phase, p := c.ReminderAt(now)
	if !p.Notify {
		return nil
	}

	// Zero is reserved for campaign-wide worker events. A settings edit or
	// another instance cannot duplicate a reminder, even after withdrawal.
	var eventID int64
	err = tx.QueryRowContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source)
		VALUES ($1,0,'reminder',$2) ON CONFLICT DO NOTHING RETURNING id`, c.Key, phase).Scan(&eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	label := map[string]string{"warmup": "Starting Soon", "started": "Now Live", "ending": "Ending Soon"}[phase]
	text := strings.TrimSpace(p.Text)
	if text == "" {
		text = strings.TrimSpace(c.Ops.PopupText)
	}
	if text == "" {
		text = c.Subtitle
	}
	// The notification center renders Markdown. Copy is plain text and
	// the action always points to the campaign on this site.
	text = strings.NewReplacer("\\", "\\\\", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;", "*", "\\*", "```", "").Replace(text)
	const stamp = "2006-01-02 15:04 UTC"
	content := fmt.Sprintf("%s\n\nEvent Window: %s – %s\n\n[View Holiday Event](/festival?key=%s)", text, c.StartsAt.UTC().Format(stamp), c.EndsAt.UTC().Format(stamp), c.Key)
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO announcements(title,content,status,notify_mode,targeting,starts_at,ends_at)
	    VALUES($1,$2,'active','silent',$3::jsonb,$4,$5) RETURNING id`, c.Title+" · "+label, content, unpublishedLegacyTargeting, now, c.EndsAt).Scan(&id)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO announcement_publications(announcement_id,kind,audience,delivery_status,next_attempt_at)
		VALUES ($1,'activity','{"mode":"all"}','queued',$2)`, id, now); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE festival_events SET info=jsonb_build_object('announcement_id',$2::bigint) WHERE id=$1`, eventID, id); err != nil {
		return err
	}
	return tx.Commit()
}
