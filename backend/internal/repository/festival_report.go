package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

const festivalBoard = `SELECT e.user_id,count(*) AS score,row_number() OVER(ORDER BY count(*) DESC,max(e.id)) AS pos
 FROM festival_events e JOIN users u ON u.id=e.user_id AND u.deleted_at IS NULL
 WHERE e.campaign_key=$1 AND e.kind='assist' AND u.status='active' GROUP BY e.user_id`

func jsonRow(row *sql.Row) (any, error) {
	var raw []byte
	if err := row.Scan(&raw); err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}
func (r *rewardActivityRepository) FestivalUser(ctx context.Context, uid int64, key, share string) (any, error) {
	if key == "" {
		return jsonRow(r.db.QueryRowContext(ctx, `SELECT jsonb_build_object('badges',ARRAY(SELECT title FROM festival_badges WHERE user_id=$1 ORDER BY earned_at DESC))`, uid))
	}
	if len(share) != 36 {
		share = ""
	}
	var raw []byte
	err := r.db.QueryRowContext(ctx, "SELECT cfg FROM festival_catalog WHERE campaign_key=$1 AND cfg->>'enabled'='true' AND cfg->>'archived' IS DISTINCT FROM 'true'", key).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, service.ErrFestivalUnavailable
	}
	if err != nil {
		return nil, err
	}
	var c service.FestivalConfig
	if err = json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	day := c.Day(time.Now()).Date
	start, _ := time.ParseInLocation("2006-01-02", day, service.FestivalZone)
	return jsonRow(r.db.QueryRowContext(ctx, `WITH tasks AS (`+festivalTasks+`),board AS (`+festivalBoard+`),
 mine AS (SELECT * FROM festival_events WHERE campaign_key=$1 AND user_id=$2),
 links AS (SELECT s.user_id,s.info,s.info->>'code' AS code,split_part(s.kind,'_',1) AS game
 FROM festival_events s JOIN users u ON u.id=s.user_id AND u.status='active' AND u.deleted_at IS NULL
 WHERE s.campaign_key=$1 AND s.kind IN ('boost_start','cut_start') AND (s.user_id=$2 OR s.info->>'code'=$7)
 AND NOT EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=s.user_id AND kind='risk'))
 SELECT jsonb_build_object(
 'shares',ARRAY(SELECT l.info||jsonb_build_object('kind',l.game,'own',l.user_id=$2,
   'claimed',l.game='cut' AND EXISTS(SELECT FROM festival_events WHERE campaign_key=$1 AND user_id=l.user_id AND kind='bargain'),
   'count',r.total,'saved',r.saved,'helped',r.helped,
   'recent',ARRAY(SELECT jsonb_build_object('time',h.created_at,'cut',h.info->'cut','stars',h.info->'stars','me',h.user_id=$2)
      FROM festival_events h WHERE h.campaign_key=$1 AND h.source=l.code AND h.kind IN ('boost','cut') AND h.kind=l.game
      ORDER BY h.id DESC LIMIT 6))
   FROM links l CROSS JOIN LATERAL (SELECT count(*) AS total,COALESCE(sum((info->>'cut')::bigint),0) AS saved,
      COALESCE(bool_or(user_id=$2),false) AS helped FROM festival_events
      WHERE campaign_key=$1 AND source=l.code AND kind IN ('boost','cut') AND kind=l.game) r),
 'helped',jsonb_build_object('boost',(SELECT count(*) FROM mine WHERE kind='boost'),'cut',(SELECT count(*) FROM mine WHERE kind='cut')),
 'tasks',(SELECT to_jsonb(tasks) FROM tasks),
 'stars',(SELECT coalesce(sum(delta),0) FROM mine),
 'draws',(SELECT `+festivalDraws+` FROM mine),
 'done',ARRAY(SELECT DISTINCT CASE WHEN kind IN ('image','video') THEN 'api_call' ELSE kind END
 FROM mine WHERE source IN ($6,'once')),
 'days',ARRAY(SELECT source FROM mine WHERE kind='calendar'),
 'packets',(SELECT count(*) FROM festival_events WHERE campaign_key=$1 AND kind='packet'),
 'board',ARRAY(SELECT jsonb_build_object('name','Member · '||upper(left(md5(user_id::text||$1||(SELECT secret FROM festival_salt)),5)),'score',score,'me',user_id=$2,'pos',pos) FROM board WHERE pos<=50 OR user_id=$2 ORDER BY pos),
 'items',ARRAY(SELECT jsonb_build_object('id',info->>'item','sold',count(*),'mine',count(*) FILTER(WHERE user_id=$2)) FROM festival_events WHERE campaign_key=$1 AND kind='shop' GROUP BY info->>'item'),
 'coupons',ARRAY(SELECT jsonb_build_object('type',c.kind,'group',c.group_id,'percent',c.percent,'expires',c.expires_at,'used',c.usage_id IS NOT NULL,'cents',g.amount_cents)
 FROM festival_coupons c JOIN festival_grants g ON g.id=c.grant_id WHERE c.user_id=$2 AND c.campaign_key=$1 ORDER BY c.id DESC LIMIT 50),
 'history',ARRAY(SELECT jsonb_build_object('kind',kind,'name',info->>'name','stars',delta,'time',created_at) FROM mine WHERE delta!=0 ORDER BY id DESC LIMIT 30),
 'badges',ARRAY(SELECT title FROM festival_badges WHERE user_id=$2 AND campaign_key=$1 ORDER BY earned_at DESC))`, key, uid, start, c.StartsAt, c.EndsAt, day, share))
}

func (r *rewardActivityRepository) FestivalReport(ctx context.Context, q service.FestivalQuery) (any, error) {
	v, err := r.Festival(service.WithCampaign(ctx, q.Key), -1)
	if err != nil {
		return nil, err
	}
	c := v.Config
	return jsonRow(r.db.QueryRowContext(ctx, `WITH
 costs AS MATERIALIZED (SELECT * FROM festival_costs WHERE campaign_key=$1),
 entries AS MATERIALIZED (SELECT * FROM festival_events WHERE campaign_key=$1),
 people AS (SELECT user_id FROM entries WHERE kind NOT IN('visit','risk','settled') UNION SELECT user_id FROM costs WHERE cost>0 UNION SELECT friend_id FROM costs WHERE friend_id IS NOT NULL AND friend_cents>0),
 orders AS MATERIALIZED (SELECT p.user_id,p.pay_amount,coalesce(nullif(upper(p.provider_snapshot->>'currency'),''),'USD') AS currency, (p.paid_at AT TIME ZONE 'Asia/Shanghai')::date AS day FROM payment_orders p WHERE p.paid_at>=$2 AND p.paid_at<$3 AND p.status IN ('COMPLETED','PARTIALLY_REFUNDED') AND p.order_type='balance'),
 totals AS (SELECT currency,sum(pay_amount) AS paid FROM orders GROUP BY currency),
 income AS (SELECT day,jsonb_object_agg(currency,paid) AS paid FROM (SELECT day,currency,sum(pay_amount) AS paid FROM orders GROUP BY day,currency) a GROUP BY day),
 payouts AS (SELECT grant_day AS day,sum(cost) AS rewards FROM costs WHERE state NOT IN ('released','reserved') GROUP BY grant_day),
 trend AS (SELECT day,coalesce(paid,'{}'::jsonb) AS paid,coalesce(rewards,0) AS rewards FROM income FULL JOIN payouts USING(day)),
 ledger AS (SELECT g.id,g.kind,g.user_id,u.email,g.friend_id,g.order_id,g.cost,g.amount_cents,g.friend_cents,g.created_at,g.state,g.recovered,g.friend_recovered,
 CASE WHEN state='refunded' AND kind='invite' THEN round(amount_cents*refund_ratio)+round(friend_cents*refund_ratio)-recovered-friend_recovered ELSE 0 END AS pending
 FROM costs g LEFT JOIN users u ON u.id=g.user_id WHERE ($4='' OR kind=$4 OR state=$4 OR user_id::text=$4 OR friend_id::text=$4 OR order_id::text=$4 OR u.email ILIKE '%'||$4||'%'))
 SELECT jsonb_build_object(
 'campaigns',ARRAY(SELECT jsonb_build_object('key',campaign_key,'title',cfg->>'title','start',cfg->>'starts_at','end',cfg->>'ends_at','enabled',cfg->'enabled','paused',cfg->'paused','archived',cfg->'archived') FROM festival_catalog ORDER BY (cfg->>'starts_at')::timestamptz DESC),
 'social',(SELECT jsonb_build_object('invites',count(*) FILTER(WHERE kind='boost_start'),
   'boosts',count(*) FILTER(WHERE kind='boost'),'stars',COALESCE(sum(delta) FILTER(WHERE kind='boost_received'),0),
   'rounds',count(*) FILTER(WHERE kind='cut_start'),'cuts',count(*) FILTER(WHERE kind='cut'),
   'claims',count(*) FILTER(WHERE kind='bargain'),'paid',COALESCE(sum((info->>'cents')::bigint) FILTER(WHERE kind='bargain'),0)) FROM entries),
 'visits',(SELECT count(distinct source) FROM entries WHERE kind='visit'),
 'participants',(SELECT count(*) FROM people WHERE user_id>0),
 'new_users',(SELECT count(*) FROM users WHERE created_at>=$2 AND created_at<$3),
 'paying',(SELECT count(distinct user_id) FROM orders),
 'revenue',(SELECT coalesce(jsonb_object_agg(currency,paid),'{}'::jsonb) FROM totals),
 'conversions',(SELECT count(distinct user_id) FROM orders WHERE user_id IN(SELECT user_id FROM people)),
 'trend',ARRAY(SELECT to_jsonb(trend) FROM trend ORDER BY day),
 'prizes',ARRAY(SELECT jsonb_build_object('name',prize_name,'count',count(*),'cents',sum(reward_cents)) FROM reward_activity_claims WHERE campaign_key=$1 AND kind='wheel' GROUP BY prize_name ORDER BY count(*) DESC),
 'risks',ARRAY(SELECT jsonb_build_object('user',user_id,'owner',info->'owner','reason',info->>'reason','time',created_at) FROM entries WHERE kind='risk' ORDER BY id DESC LIMIT 100),
 'today_limit',$6::bigint,
 'count',(SELECT count(*) FROM ledger),
 'ledger',ARRAY(SELECT to_jsonb(ledger) FROM ledger ORDER BY id DESC OFFSET $5 LIMIT 25))`,
		c.Key, c.StartsAt, c.EndsAt, q.Kind, (min(max(q.Page, 1), 100000)-1)*25, c.Day(v.Now).Budget))
}
