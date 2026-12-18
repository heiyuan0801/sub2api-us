package repository

import (
	"context"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func festivalInviteAllowed(ctx context.Context, client *dbent.Client, c *service.FestivalConfig, owner, friend int64, signup bool) (bool, error) {
	c.Defaults()
	if signup {
		if _, err := client.ExecContext(ctx, "SELECT id FROM settings WHERE key=$1 FOR UPDATE", service.FestivalSettingKey); err != nil {
			return false, err
		}
		sig := service.FestivalSignals(ctx)
		for _, rule := range []struct {
			name, value string
			limit       int
		}{{"ip", sig.IP, c.Ops.IPLimit}, {"device", sig.Device, c.Ops.DeviceLimit}} {
			if rule.limit == 0 || rule.value == "" {
				continue
			}
			if _, err := client.ExecContext(ctx, `INSERT INTO festival_meters(campaign_key,user_id,subject,signal)
   SELECT $1,$2,$3,encode(sha256(convert_to(secret||$1::text||$4::text,'UTF8')),'hex') FROM festival_salt ON CONFLICT DO NOTHING`, c.Key, friend, rule.name, rule.value); err != nil {
				return false, err
			}
			if _, err := client.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source,info)
   SELECT $1,$2,'risk','signup',jsonb_build_object('owner',$4::bigint,'reason',$3::text)
   WHERE (SELECT count(*) FROM festival_meters a JOIN festival_meters b USING(campaign_key,subject,signal)
    WHERE a.campaign_key=$1 AND a.user_id=$2 AND a.subject=$3 AND
    ($3!='ip' OR b.created_at>=date_trunc('day',now() AT TIME ZONE 'Asia/Shanghai') AT TIME ZONE 'Asia/Shanghai'))>$5
   ON CONFLICT DO NOTHING`, c.Key, friend, rule.name, owner, rule.limit); err != nil {
				return false, err
			}
		}
		if _, err := client.ExecContext(ctx, `INSERT INTO festival_events(campaign_key,user_id,kind,source)
   SELECT $1,$2,'assist',$3::bigint::text WHERE NOT EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=$3 AND kind='risk')
   AND EXISTS(SELECT FROM festival_catalog WHERE campaign_key=$1 AND cfg->>'revision'=$4
       AND (EXISTS(SELECT FROM active_festival WHERE campaign_key=$1) OR (`+service.FestivalWarmupPredicate+`))) ON CONFLICT DO NOTHING`, c.Key, owner, friend, c.Revision); err != nil {
			return false, err
		}
	}
	rows, err := client.QueryContext(ctx, "SELECT NOT EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=$2 AND kind='risk')", c.Key, friend)
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	var ok bool
	if !rows.Next() {
		return false, rows.Err()
	}
	err = rows.Scan(&ok)
	return ok, err
}
