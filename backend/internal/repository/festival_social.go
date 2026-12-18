package repository

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"math/big"
	"strconv"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

var (
	errInvalidShare   = infraerrors.BadRequest("FESTIVAL_LINK", "This share link is invalid or the activity is not enabled")
	errSelfHelp       = infraerrors.BadRequest("FESTIVAL_SELF", "You cannot boost or slash your own link; share it with friends")
	errHelped         = infraerrors.Conflict("FESTIVAL_HELPED", "You have already helped this friend in this campaign")
	errHelpFull       = infraerrors.Conflict("FESTIVAL_FULL", "This friend has already reached their goal")
	errHelpLimit      = infraerrors.Conflict("FESTIVAL_HELP_LIMIT_REACHED", "You have reached your assist limit for this game")
	errHelpRestricted = infraerrors.Conflict("FESTIVAL_HELP_RESTRICTED", "This account or device is not eligible for this holiday activity")
)

// The reward and per-link limits are frozen when a link is created.
// Global switches, anti-abuse limits and budgets remain live.
type festivalLink struct {
	Code   string `json:"code"`
	Stars  int    `json:"stars,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Target int64  `json:"target,omitempty"`
	Low    int64  `json:"low,omitempty"`
	High   int64  `json:"high,omitempty"`
}

// Participate already holds the actor and settings row locks. Do not lock a
// second user here: helpers can be simultaneously helping each other.
func festivalSocialAction(ctx context.Context, tx *sql.Tx, c *service.FestivalConfig, uid int64, a service.FestivalAction, out *service.FestivalResult) error {
	g := c.Ops.Social
	boost := a.Kind == "boost" || a.Kind == "boost_start"
	if (boost && !g.BoostEnabled) || (!boost && !g.CutEnabled) {
		return errInvalidShare
	}
	var allowed bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM users WHERE id=$2 AND status='active' AND deleted_at IS NULL)
        AND NOT EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind='risk')`, c.Key, uid).Scan(&allowed); err != nil {
		return err
	}
	if !allowed {
		return errHelpRestricted
	}
	if a.Kind == "boost_start" || a.Kind == "cut_start" {
		link := festivalLink{Code: uuid.NewString()}
		if boost {
			link.Stars, link.Limit = g.BoostStars, g.BoostLimit
		} else {
			link.Target, link.Low, link.High = g.CutCents, g.CutMin, g.CutMax
		}
		raw, err := json.Marshal(link)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source,info)
            VALUES($1,$2,$3,'once',$4::jsonb) ON CONFLICT DO NOTHING`, c.Key, uid, a.Kind, string(raw)); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, `SELECT info->>'code' FROM festival_events
            WHERE campaign_key=$1 AND user_id=$2 AND kind=$3 AND source='once'`, c.Key, uid, a.Kind).Scan(&out.Share)
	}

	if a.Kind == "bargain" {
		// Only the owner can redeem. The common grant path atomically checks
		// both budgets, credits the balance and records a single claim.
		err := tx.QueryRowContext(ctx, `SELECT (s.info->>'target')::bigint FROM festival_events s
            WHERE s.campaign_key=$1 AND s.user_id=$2 AND s.kind='cut_start' AND s.source='once'
            AND (s.info->>'target')::bigint=(SELECT sum((info->>'cut')::bigint) FROM festival_events
                WHERE campaign_key=$1 AND kind='cut' AND source=s.info->>'code')`, c.Key, uid).Scan(&out.Cents)
		if errors.Is(err, sql.ErrNoRows) {
			return service.ErrFestivalUnavailable
		}
		return err
	}

	if _, err := uuid.Parse(a.Share); err != nil {
		return errInvalidShare
	}
	var owner int64
	var raw []byte
	err := tx.QueryRowContext(ctx, `SELECT s.user_id,s.info FROM festival_events s JOIN users u ON u.id=s.user_id
        WHERE s.campaign_key=$1 AND s.kind IN ('boost_start','cut_start') AND s.kind=$2 AND s.info->>'code'=$3
        AND u.status='active' AND u.deleted_at IS NULL
        AND NOT EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=s.user_id AND kind='risk')`,
		c.Key, a.Kind+"_start", a.Share).Scan(&owner, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return errInvalidShare
	}
	if err != nil {
		return err
	}
	if uid == owner {
		return errSelfHelp
	}
	var link festivalLink
	if err = json.Unmarshal(raw, &link); err != nil {
		return err
	}
	var count, used int
	var saved int64
	var helped bool
	err = tx.QueryRowContext(ctx, `SELECT count(*),COALESCE(sum((info->>'cut')::bigint),0),COALESCE(bool_or(user_id=$2),false),
        (SELECT count(*) FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind=$3)
        FROM festival_events WHERE campaign_key=$1 AND kind IN ('boost','cut') AND kind=$3 AND source=$4`,
		c.Key, uid, a.Kind, a.Share).Scan(&count, &saved, &helped, &used)
	if err != nil {
		return err
	}
	if helped {
		return errHelped
	}
	if used >= g.HelpLimit {
		return errHelpLimit
	}
	if boost {
		if count >= link.Limit {
			return errHelpFull
		}
		out.Boost = link.Stars
	} else {
		remaining := link.Target - saved
		if remaining <= 0 {
			return errHelpFull
		}
		n, err := rand.Int(rand.Reader, big.NewInt(link.High-link.Low+1))
		if err != nil {
			return err
		}
		out.Cut = min(remaining, link.Low+n.Int64())
	}
	if err = festivalHelpMeters(ctx, tx, c, uid); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source,info)
        VALUES($1,$2,$3,$4,jsonb_build_object('cut',$5::bigint,'stars',$6::int))`,
		c.Key, uid, a.Kind, a.Share, out.Cut, out.Boost); err != nil {
		return err
	}
	if boost {
		if _, err = tx.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source,delta)
            VALUES($1,$2,'boost_received',$3,$4)`, c.Key, owner, strconv.FormatInt(uid, 10), link.Stars); err != nil {
			return err
		}
		return festivalBadge(ctx, tx, c, owner)
	}
	return nil
}

// Count distinct helpers, independently of registration. A helper may take part
// in both games without consuming a second device or network slot.
func festivalHelpMeters(ctx context.Context, tx *sql.Tx, c *service.FestivalConfig, uid int64) error {
	sig := service.FestivalSignals(ctx)
	for _, m := range []struct {
		subject, value string
		limit          int
	}{
		{"help_ip", sig.IP, c.Ops.IPLimit}, {"help_device", sig.Device, c.Ops.DeviceLimit},
	} {
		if m.limit == 0 {
			continue
		}
		if m.value == "" {
			return errHelpRestricted
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO festival_meters(campaign_key,user_id,subject,signal)
            SELECT $1,$2,$3,encode(sha256(convert_to(secret||$1::text||$3::text||$4::text,'UTF8')),'hex') FROM festival_salt
            ON CONFLICT(campaign_key,user_id,subject,signal) DO UPDATE SET created_at=statement_timestamp()`,
			c.Key, uid, m.subject, m.value)
		if err != nil {
			return err
		}
		var count int
		err = tx.QueryRowContext(ctx, `SELECT count(*) FROM festival_meters
            WHERE campaign_key=$1 AND subject=$2 AND signal=(SELECT encode(sha256(convert_to(secret||$1::text||$2::text||$3::text,'UTF8')),'hex') FROM festival_salt)
            AND ($2!='help_ip' OR created_at>=date_trunc('day',statement_timestamp() AT TIME ZONE 'Asia/Shanghai') AT TIME ZONE 'Asia/Shanghai')`,
			c.Key, m.subject, m.value).Scan(&count)
		if err != nil {
			return err
		}
		if count > m.limit {
			return errHelpRestricted
		}
	}
	return nil
}
