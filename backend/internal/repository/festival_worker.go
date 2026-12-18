package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// The advisory lock elects a worker for one short batch. Ownership and the
// payment markers commit together, so a restart can safely replay a tick.
func (r *rewardActivityRepository) FestivalTick(ctx context.Context) ([]int64, error) {
	// Keep announcement failures independent of coupon and ranking settlement.
	if err := r.queueFestivalReminder(ctx); err != nil {
		slog.Warn("festival reminder queue", "error", err)
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var leader bool
	if err = tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock(771027913)").Scan(&leader); err != nil || !leader {
		return nil, err
	}
	if err = reverseFestivalInvites(ctx, tx); err != nil {
		return nil, err
	}
	ids, err := redeemFestivalCoupons(ctx, tx)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT cfg FROM festival_catalog f WHERE cfg->>'enabled'='true' AND cfg->>'paused' IS DISTINCT FROM 'true'
 AND (cfg->>'ends_at')::timestamptz<=now() AND jsonb_array_length(coalesce(cfg->'ops'->'ranking','[]'))>0
 AND NOT EXISTS(SELECT FROM festival_events e WHERE e.kind='settled' AND e.campaign_key=f.campaign_key)`)
	if err != nil {
		return nil, err
	}
	var due []service.FestivalConfig
	for rows.Next() {
		var b []byte
		var c service.FestivalConfig
		if err = rows.Scan(&b); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if err = json.Unmarshal(b, &c); err != nil {
			_ = rows.Close()
			return nil, err
		}
		due = append(due, c)
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for i := range due {
		c := &due[i]
		var winners []int64
		err = tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(user_id ORDER BY pos),'[]') FROM (`+festivalBoard+`) b WHERE pos<=$2`, c.Key, len(c.Ops.Ranking)).Scan(jsonIDs{&winners})
		if err != nil {
			return nil, err
		}
		complete := true
		for j, id := range winners {
			src := strconv.Itoa(j + 1)
			value := c.Ops.Ranking[j]
			var paid bool
			if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM festival_grants WHERE campaign_key=$1 AND kind='ranking' AND source=$2)", c.Key, src).Scan(&paid); err != nil {
				return nil, err
			}
			if paid {
				continue
			}
			if _, err = tx.ExecContext(ctx, "SELECT id FROM users WHERE id=$1 FOR UPDATE", id); err != nil {
				return nil, err
			}
			if err = c.Reserve(ctx, tx, service.FestivalGrant{Kind: "ranking", Source: src, UserID: id, Amount: value}); errors.Is(err, service.ErrFestivalBudget) {
				complete = false
				break
			} else if err != nil {
				return nil, err
			}
			if err = festivalCredit(ctx, tx, id, value); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		if complete {
			if _, err = tx.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source) VALUES ($1,0,'settled','ranking') ON CONFLICT DO NOTHING`, c.Key); err != nil {
				return nil, err
			}
		}
	}
	return ids, tx.Commit()
}

type jsonIDs struct{ ids *[]int64 }

func (s jsonIDs) Scan(value any) error {
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, s.ids)
	case string:
		return json.Unmarshal([]byte(v), s.ids)
	default:
		return errors.New("unexpected festival IDs")
	}
}

// Redeem oldest expiring coupons first. A usage row can fund at most one
// rebate. Image/video rebates cover one unit, group rebates one request.
func redeemFestivalCoupons(ctx context.Context, tx *sql.Tx) ([]int64, error) {
	var coupons, users []int64
	err := tx.QueryRowContext(ctx, `SELECT coalesce(json_agg(id),'[]') FROM (
 SELECT c.id FROM festival_coupons c JOIN festival_grants g ON g.id=c.grant_id JOIN festival_catalog f ON f.campaign_key=c.campaign_key
 WHERE c.usage_id IS NULL AND g.released_at IS NULL AND f.cfg->>'paused' IS DISTINCT FROM 'true'
 AND (c.expires_at<=now() OR EXISTS(SELECT FROM usage_logs u WHERE u.user_id=c.user_id AND u.created_at>=c.created_at AND u.created_at<c.expires_at
 AND u.billing_type=0 AND u.actual_cost>0 AND (c.group_id IS NULL OR c.group_id=u.group_id)
 AND u.actual_cost*CASE c.kind WHEN 'image' THEN 100::numeric/greatest(1,u.image_count)
 WHEN 'video' THEN 100::numeric/greatest(1,u.video_count) ELSE c.percent END >= 1
 AND (c.kind='group' OR (c.kind='image' AND u.image_count>0) OR (c.kind='video' AND u.video_count>0))
 AND NOT EXISTS(SELECT FROM festival_coupons a WHERE a.usage_id=u.id)))
 ORDER BY c.expires_at,c.id LIMIT 200) batch`).Scan(jsonIDs{&coupons})
	if err != nil {
		return nil, err
	}
	for _, id := range coupons {
		var uid, amount int64
		err = tx.QueryRowContext(ctx, `WITH chosen AS (
   SELECT c.id,u.id AS usage_id,least(g.amount_cents,floor(u.actual_cost*CASE c.kind WHEN 'image' THEN 100::numeric/greatest(1,u.image_count)
   WHEN 'video' THEN 100::numeric/greatest(1,u.video_count) ELSE c.percent END))::bigint AS reward
   FROM festival_coupons c JOIN festival_grants g ON g.id=c.grant_id JOIN usage_logs u ON u.user_id=c.user_id
   WHERE c.id=$1 AND c.usage_id IS NULL AND u.created_at>=c.created_at AND u.created_at<c.expires_at
    AND u.billing_type=0 AND u.actual_cost>0 AND (c.group_id IS NULL OR c.group_id=u.group_id)
 AND u.actual_cost*CASE c.kind WHEN 'image' THEN 100::numeric/greatest(1,u.image_count)
 WHEN 'video' THEN 100::numeric/greatest(1,u.video_count) ELSE c.percent END >= 1
    AND (c.kind='group' OR (c.kind='image' AND u.image_count>0) OR (c.kind='video' AND u.video_count>0))
    AND NOT EXISTS(SELECT FROM festival_coupons a WHERE a.usage_id=u.id)
   ORDER BY u.created_at,u.id),
   used AS (UPDATE festival_coupons c SET redeemed_at=now(),usage_id=x.usage_id FROM (SELECT * FROM chosen WHERE reward>0 LIMIT 1) x
   WHERE c.id=x.id RETURNING c.grant_id,x.reward)
   UPDATE festival_grants g SET redeemed_at=now(),amount_cents=used.reward FROM used WHERE g.id=used.grant_id RETURNING g.user_id,g.amount_cents`, id).Scan(&uid, &amount)
		if errors.Is(err, sql.ErrNoRows) {
			if _, err = tx.ExecContext(ctx, `UPDATE festival_grants SET released_at=now() WHERE id=(SELECT grant_id FROM festival_coupons WHERE id=$1 AND usage_id IS NULL AND expires_at<=now())`, id); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		if err = festivalCredit(ctx, tx, uid, amount); err != nil {
			return nil, err
		}
		users = append(users, uid)
	}
	return users, nil
}

// Only reverse identifiable, untransferred accruals. Money already withdrawn
// stays visible in the admin ledger for review. Never debit the wallet twice.
func reverseFestivalInvites(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `WITH legs AS (
 SELECT g.id,g.user_id,g.source||':inviter' AS op,round(g.amount_cents*g.refund_ratio)-g.recovered AS cents,false AS friend FROM festival_costs g WHERE g.kind='invite' AND g.state='refunded'
 UNION ALL SELECT g.id,g.friend_id,g.source||':invitee',round(g.friend_cents*g.refund_ratio)-g.friend_recovered,true FROM festival_costs g WHERE g.kind='invite' AND g.state='refunded'),
 locked AS MATERIALIZED (
 SELECT l.*,a.id AS entry,a.frozen_until IS NOT NULL AS frozen FROM legs l JOIN user_affiliate_ledger a ON a.operation_id=l.op AND a.user_id=l.user_id
 WHERE l.cents>0 AND a.amount>=l.cents/100 AND (a.frozen_until IS NOT NULL OR NOT EXISTS(SELECT FROM user_affiliate_ledger m WHERE m.user_id=a.user_id AND m.id>a.id AND m.action!='accrue'))
 ORDER BY a.user_id,a.id LIMIT 500 FOR UPDATE OF a),
 sums AS (SELECT user_id,coalesce(sum(cents) FILTER(WHERE frozen),0)/100 AS held,coalesce(sum(cents) FILTER(WHERE NOT frozen),0)/100 AS available FROM locked GROUP BY user_id),
 deducted AS (UPDATE user_affiliates u SET aff_quota=u.aff_quota-s.available,aff_frozen_quota=u.aff_frozen_quota-s.held,aff_history_quota=greatest(0,u.aff_history_quota-s.available-s.held),updated_at=now()
 FROM sums s WHERE s.user_id=u.user_id AND u.aff_quota>=s.available AND u.aff_frozen_quota>=s.held RETURNING u.user_id),
 reversed AS (UPDATE user_affiliate_ledger a SET amount=a.amount-l.cents/100,updated_at=now() FROM locked l JOIN deducted d USING(user_id) WHERE a.id=l.entry RETURNING l.id,l.friend,l.cents)
 UPDATE festival_grants g SET recovered=g.recovered+r.owner_amt,friend_recovered=g.friend_recovered+r.friend_amt
 FROM (SELECT id,coalesce(sum(cents) FILTER(WHERE NOT friend),0) AS owner_amt,coalesce(sum(cents) FILTER(WHERE friend),0) AS friend_amt FROM reversed GROUP BY id) r WHERE g.id=r.id`)
	return err
}
