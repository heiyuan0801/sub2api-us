package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"math/big"
	"strconv"
	"time"
)

const festivalDraws = `count(*) FILTER(WHERE kind='shop' AND info->>'type'='draw')-count(*) FILTER(WHERE kind='draw_used')`
const festivalTasks = `SELECT
 EXISTS(SELECT 1 FROM usage_logs WHERE user_id=$2
   AND created_at>=greatest($3::timestamptz,$4::timestamptz)
   AND created_at<least($5::timestamptz,$3::timestamptz+interval '24 hours')
   AND created_at<=statement_timestamp()) AS api_call,
 (SELECT count(*)=7 FROM reward_activity_claims WHERE user_id=$2 AND campaign_key=$1 AND kind='check_in' AND activity_day BETWEEN ($3::timestamptz AT TIME ZONE 'Asia/Shanghai')::date-6 AND ($3::timestamptz AT TIME ZONE 'Asia/Shanghai')::date) AS streak,
 (SELECT count(*) FILTER(WHERE kind='assist')-COALESCE(max(source::int) FILTER(WHERE kind='friends'),0) FROM festival_events WHERE campaign_key=$1 AND user_id=$2) AS friends,
 (SELECT count(*) FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind='assist') AS assisted`

func festivalBadge(ctx context.Context, tx *sql.Tx, c *service.FestivalConfig, uid int64) error {
	if c.Ops.Badge == "" {
		return nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO festival_badges(user_id,campaign_key,title) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, uid, c.Key, c.Ops.Badge)
	return err
}
func festivalCredit(ctx context.Context, tx *sql.Tx, uid, amount int64) error {
	res, err := tx.ExecContext(ctx, "UPDATE users SET balance=balance+$2::numeric/100,updated_at=now() WHERE id=$1 AND deleted_at IS NULL", uid, amount)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return service.ErrFestivalUnavailable
	}
	return nil
}
func (r *rewardActivityRepository) Participate(ctx context.Context, uid int64, a service.FestivalAction) (service.FestivalResult, error) {
	var out service.FestivalResult
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback() }()
	if err = tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE", uid).Scan(&uid); err != nil {
		return out, err
	}
	if _, err = tx.ExecContext(ctx, "SELECT id FROM settings WHERE key=$1 FOR UPDATE", service.FestivalSettingKey); err != nil {
		return out, err
	}
	var data []byte
	err = tx.QueryRowContext(ctx, "SELECT cfg FROM active_festival WHERE campaign_key=$1 AND cfg->>'revision'=$2", a.Key, a.Revision).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return out, service.ErrFestivalChanged
	}
	if err != nil {
		return out, err
	}
	var c service.FestivalConfig
	if err = json.Unmarshal(data, &c); err != nil {
		return out, err
	}
	c.Defaults()
	if c.Paused {
		return out, service.ErrFestivalPaused
	}
	now := time.Now()
	d := c.Day(now)
	start, _ := time.ParseInLocation("2006-01-02", d.Date, service.FestivalZone)
	o := c.Ops
	source := d.Date
	out.Kind = a.Kind
	var item service.FestivalItem
	var grant string
	switch a.Kind {
	case "boost_start", "cut_start", "boost", "cut", "bargain":
		if err = festivalSocialAction(ctx, tx, &c, uid, a, &out); err != nil {
			return out, err
		}
		if a.Kind != "bargain" {
			return out, tx.Commit()
		}
		grant = "bargain"
		source = "once"
	case "login":
		out.Stars = o.Login
	case "calendar":
		out.Stars = d.Stars
	case "api_call", "streak", "friends":
		var apiCall, streak bool
		var friends, total int
		if err = tx.QueryRowContext(ctx, festivalTasks, c.Key, uid, start, c.StartsAt, c.EndsAt).Scan(&apiCall, &streak, &friends, &total); err != nil {
			return out, err
		}
		switch {
		case a.Kind == "api_call" && apiCall:
			// Daily event keys used to be split by media type. The user lock
			// above serializes this check with any claims from older clients.
			var alreadyClaimed bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM festival_events
     WHERE campaign_key=$1 AND user_id=$2 AND source=$3 AND kind IN ('image','video'))`, c.Key, uid, d.Date).Scan(&alreadyClaimed); err != nil {
				return out, err
			}
			if alreadyClaimed {
				return out, service.ErrFestivalUnavailable
			}
			out.Stars = o.APICall
		case a.Kind == "streak" && streak:
			out.Stars = o.Streak
			source = "once"
		case a.Kind == "friends" && friends > 0:
			out.Stars = o.Assist * friends
			source = strconv.Itoa(total)
		}
	case "packet":
		t, e := time.Parse(time.RFC3339, o.PacketStart)
		if e != nil || now.Before(t) || !now.Before(t.Add(time.Duration(o.PacketMinutes)*time.Minute)) {
			return out, service.ErrFestivalUnavailable
		}
		var count int
		if err = tx.QueryRowContext(ctx, "SELECT count(*) FROM festival_events WHERE campaign_key=$1 AND kind='packet'", c.Key).Scan(&count); err != nil {
			return out, err
		}
		if count >= o.PacketStock {
			return out, service.ErrFestivalUnavailable
		}
		pick, e := rand.Int(rand.Reader, big.NewInt(o.PacketMax-o.PacketMin+1))
		if e != nil {
			return out, e
		}
		out.Cents = o.PacketMin + pick.Int64()
		source = "once"
		grant = "packet"
	case "shop":
		request, e := uuid.Parse(a.Request)
		if e != nil {
			return out, service.ErrFestivalRule
		}
		source = request.String()
		for _, p := range o.Shop {
			if p.ID == a.Item {
				item = p
				break
			}
		}
		if item.ID == "" {
			return out, service.ErrFestivalRule
		}
		var mine, sold, stars int
		err = tx.QueryRowContext(ctx, `SELECT count(*) FILTER(WHERE user_id=$2 AND kind='shop' AND info->>'item'=$3),
   count(*) FILTER(WHERE kind='shop' AND info->>'item'=$3),coalesce(sum(delta) FILTER(WHERE user_id=$2),0)
   FROM festival_events WHERE campaign_key=$1`, c.Key, uid, item.ID).Scan(&mine, &sold, &stars)
		if err != nil {
			return out, err
		}
		if stars < item.Stars || sold >= item.Stock || mine >= item.Limit {
			return out, service.ErrFestivalUnavailable
		}
		out.Stars = -item.Stars
		out.Message = item.Name
		switch item.Kind {
		case "balance":
			grant = "exchange"
			out.Cents = item.Cents
		case "draw":
			if !c.Activities.Wheel.Enabled {
				return out, service.ErrFestivalUnavailable
			}
		default:
			grant = "voucher"
		}
	default:
		return out, service.ErrFestivalRule
	}
	if out.Stars == 0 && out.Cents == 0 {
		return out, service.ErrFestivalUnavailable
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source,delta,info)
 VALUES($1,$2,$3,$4,$5,jsonb_build_object('item',$6::text,'type',$7::text,'name',$8::text,'cents',$9::bigint)) ON CONFLICT DO NOTHING`, c.Key, uid, a.Kind, source, out.Stars, item.ID, item.Kind, item.Name, out.Cents)
	if err != nil {
		return out, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return out, service.ErrFestivalUnavailable
	}
	if grant != "" {
		ref := fmt.Sprintf("%d:%s", uid, source)
		amount := out.Cents
		if grant == "voucher" {
			amount = item.Cents
		}
		if err = c.Reserve(ctx, tx, service.FestivalGrant{Kind: grant, Source: ref, UserID: uid, Amount: amount}); err != nil {
			return out, err
		}
		if grant == "voucher" {
			_, err = tx.ExecContext(ctx, `WITH reserved AS (UPDATE festival_grants SET expires_at=now()+make_interval(hours=>$3::int)
   WHERE campaign_key=$1 AND kind='voucher' AND source=$2 RETURNING *)
   INSERT INTO festival_coupons(grant_id,user_id,campaign_key,kind,group_id,percent,expires_at)
   SELECT id,user_id,campaign_key,$4,NULLIF($5::bigint,0),$6,expires_at FROM reserved`, c.Key, ref, item.Hours, item.Kind, item.GroupID, item.Percent)
		} else {
			err = festivalCredit(ctx, tx, uid, out.Cents)
		}
		if err != nil {
			return out, err
		}
	}
	if err = festivalBadge(ctx, tx, &c, uid); err != nil {
		return out, err
	}
	return out, tx.Commit()
}
