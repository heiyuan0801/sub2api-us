package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

func effectiveRewardConfig(ctx context.Context, tx *sql.Tx, claim bool) (service.RewardActivityConfig, *service.FestivalConfig, error) {
	var data []byte
	var cfg service.FestivalConfig
	err := tx.QueryRowContext(ctx, "SELECT cfg FROM active_festival").Scan(&data)
	if err == nil {
		if err = json.Unmarshal(data, &cfg); err != nil {
			return cfg.Activities, nil, err
		}
		if rev := service.ExpectedFestivalRevision(ctx); rev != "" && rev != cfg.Revision {
			return cfg.Activities, nil, service.ErrFestivalChanged
		}
		cfg.Effective(time.Now())
		return cfg.Activities, &cfg, cfg.Activities.Validate()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return cfg.Activities, nil, err
	}
	if service.ExpectedFestivalRevision(ctx) != "" {
		return cfg.Activities, nil, service.ErrFestivalChanged
	}
	q := "SELECT config FROM reward_activity_config WHERE id = 1"
	if claim {
		q += " FOR SHARE"
	}
	everyday, err := readRewardActivityConfig(tx.QueryRowContext(ctx, q))
	return everyday, nil, err
}

func (r *rewardActivityRepository) SaveFestival(ctx context.Context, c service.FestivalConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(771027912)"); err != nil {
		return err
	}
	var raw string
	err = tx.QueryRowContext(ctx, "SELECT value FROM settings WHERE key=$1 FOR UPDATE", service.FestivalSettingKey).Scan(&raw)
	var all []service.FestivalConfig
	if err == nil {
		all, err = service.ReadFestivals(raw)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	idx := len(all)
	for i, other := range all {
		if c.Key == other.Key {
			if c.Revision != other.Revision {
				return service.ErrFestivalChanged
			}
			idx = i
		} else if c.Enabled && other.Enabled && !other.Archived && c.StartsAt.Before(other.EndsAt) && c.EndsAt.After(other.StartsAt) {
			return infraerrors.Conflict("FESTIVAL_OVERLAP", "Schedule overlaps with active campaign "+other.Title)
		}
	}
	if idx == len(all) {
		if c.Revision != "" {
			return service.ErrFestivalChanged
		}
		all = append(all, c)
	}
	c.Revision = uuid.NewString()
	all[idx] = c
	data, err := json.Marshal(service.FestivalBook{FestivalConfig: all[0], Others: all[1:]})
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO settings (key,value,updated_at) VALUES ($1,$2,NOW())
 ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value,updated_at=NOW()`, service.FestivalSettingKey, string(data)); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *rewardActivityRepository) Festival(ctx context.Context, userID int64) (*service.FestivalView, error) {
	var raw string
	v := &service.FestivalView{Now: time.Now()}
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT value FROM settings WHERE key=$1),''),
 EXISTS (SELECT 1 FROM settings WHERE key=$2 AND value='true'),
 EXISTS (SELECT 1 FROM settings WHERE key=$3 AND value='true') AND NOT EXISTS(SELECT 1 FROM settings WHERE key=$4 AND value='true')`,
		service.FestivalSettingKey, service.SettingKeyAffiliateEnabled, service.SettingPaymentEnabled, service.SettingBalancePayDisabled).Scan(&raw, &v.AffiliateEnabled, &v.PaymentEnabled)
	if err != nil {
		return nil, err
	}
	all, err := service.ReadFestivals(raw)
	if err != nil {
		return nil, err
	}
	c := service.PickFestival(all, service.Campaign(ctx), v.Now)
	if c == nil {
		return nil, service.ErrFestivalChanged
	}
	v.Config = *c
	if userID >= 0 {
		if !c.Enabled || c.Archived {
			v.Config.Enabled = false
			return v, nil
		}
		v.Config.Effective(v.Now)
	}
	if sig := service.FestivalSignals(ctx); userID >= 0 && sig.Visitor != "" && len(sig.Visitor) <= 96 {
		_, err = r.db.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source)
 SELECT $1,$2,'visit',encode(sha256(convert_to(secret||$1::text||$3::text,'UTF8')),'hex') FROM festival_salt ON CONFLICT DO NOTHING`, c.Key, userID, sig.Visitor)
		if err != nil {
			return nil, err
		}
	}
	if userID >= 0 && v.Now.Before(c.StartsAt) {
		selected := service.PickFestival(all, "", v.Now)
		v.WarmupInvite = v.AffiliateEnabled && c.WarmupSignup(v.Now) && selected != nil && selected.Key == c.Key
		if !v.WarmupInvite {
			return v, nil
		}
	}
	stats := &v.Stats
	// Admission counts reserved orders. Personal activity totals count only settled orders.
	if userID != 0 || v.WarmupInvite {
		err = r.db.QueryRowContext(ctx, `
 SELECT COALESCE(sum(cost),0),
 COALESCE(sum(cost) FILTER(WHERE grant_day=(NOW() AT TIME ZONE 'Asia/Shanghai')::date),0),
 COALESCE(sum(cost) FILTER(WHERE state='reserved'),0),
 COALESCE(sum(CASE WHEN user_id=$2 THEN cost-(friend_cents-friend_recovered) ELSE friend_cents-friend_recovered END)
 FILTER(WHERE (user_id=$2 OR friend_id=$2) AND state NOT IN ('reserved','released')),0),
 (SELECT count(*) FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind='assist')
 FROM festival_costs WHERE campaign_key=$1`,
			c.Key, userID).Scan(&stats.Used, &stats.Today, &stats.Reserved, &stats.Earned, &stats.Invited)
		if err != nil {
			return nil, err
		}
		remaining := min(c.Day(v.Now).Budget-stats.Today, c.TotalCents-stats.Used)
		v.Exhausted = remaining <= 0 || (v.WarmupInvite && remaining < c.SignupCostCents())
		if userID == 0 {
			// Visitors only need the budget decision, never account totals.
			v.Stats = service.FestivalStats{}
			return v, nil
		}
	}
	if userID < 0 || !v.Now.Before(c.StartsAt) {
		stats.Winners, err = r.festivalEntries(ctx, `SELECT kind,amount_cents,created_at FROM festival_grants
 WHERE campaign_key=$1 AND kind='wheel' AND amount_cents>0 ORDER BY id DESC LIMIT 12`, c.Key)
		if err != nil {
			return nil, err
		}
	}
	if userID > 0 {
		stats.Entries, err = r.festivalEntries(ctx, `SELECT g.kind,CASE WHEN g.user_id=$2 THEN cost-friend_cents+friend_recovered ELSE friend_cents-friend_recovered END,g.created_at
 FROM festival_costs g WHERE campaign_key=$1 AND state NOT IN ('reserved','released') AND cost>0 AND
 ((user_id=$2 AND amount_cents>recovered) OR (friend_id=$2 AND friend_cents>friend_recovered)) ORDER BY g.id DESC LIMIT 30`, c.Key, userID)
	}
	return v, err
}

func (r *rewardActivityRepository) festivalEntries(ctx context.Context, q string, args ...any) ([]service.FestivalEntry, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []service.FestivalEntry{}
	for rows.Next() {
		var e service.FestivalEntry
		if err := rows.Scan(&e.Kind, &e.Cents, &e.Time); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	return items, rows.Err()
}
