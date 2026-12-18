-- Keep the original setting as the root entry, so existing campaigns keep their IDs.
CREATE OR REPLACE VIEW festival_catalog AS
SELECT item AS cfg, item->>'key' AS campaign_key
FROM (SELECT value::jsonb AS root FROM settings WHERE key='festival_campaign') s
CROSS JOIN LATERAL jsonb_array_elements(jsonb_build_array(root-'others') || COALESCE(root->'others','[]'::jsonb)) item;

CREATE OR REPLACE VIEW active_festival AS
SELECT cfg,campaign_key FROM festival_catalog
WHERE cfg->>'enabled'='true' AND cfg->>'archived' IS DISTINCT FROM 'true'
 AND (cfg->>'starts_at')::timestamptz<=statement_timestamp() AND (cfg->>'ends_at')::timestamptz>statement_timestamp()
ORDER BY (cfg->>'starts_at')::timestamptz LIMIT 1;

ALTER TABLE festival_grants DROP CONSTRAINT IF EXISTS festival_grants_kind_check;
-- A rollback retains later payouts. Enforce this intermediate rule on new
-- writes only. Migration 280 validates the complete ledger including bargains.
ALTER TABLE festival_grants ADD CONSTRAINT festival_grants_kind_check CHECK(kind IN
 ('signup','invite','topup','check_in','wheel','exchange','voucher','packet','ranking')) NOT VALID;
ALTER TABLE festival_grants ADD COLUMN IF NOT EXISTS expires_at timestamptz;
ALTER TABLE festival_grants ADD COLUMN IF NOT EXISTS redeemed_at timestamptz;
ALTER TABLE festival_grants ADD COLUMN IF NOT EXISTS released_at timestamptz;
ALTER TABLE festival_grants ADD COLUMN IF NOT EXISTS recovered bigint NOT NULL DEFAULT 0;
ALTER TABLE festival_grants ADD COLUMN IF NOT EXISTS friend_recovered bigint NOT NULL DEFAULT 0;
CREATE INDEX IF NOT EXISTS idx_festival_order_grants ON festival_grants(order_id) WHERE order_id IS NOT NULL;

CREATE OR REPLACE FUNCTION release_festival_order() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 UPDATE festival_grants SET released_at=COALESCE(released_at,now())
 WHERE order_id=NEW.id AND kind='topup';
 RETURN NEW;
END $$;
DROP TRIGGER IF EXISTS festival_release_order ON payment_orders;
CREATE TRIGGER festival_release_order AFTER UPDATE OF status ON payment_orders
FOR EACH ROW WHEN (NEW.status IN ('CANCELLED','EXPIRED','FAILED') AND NEW.paid_at IS NULL)
EXECUTE FUNCTION release_festival_order();

-- A late paid callback re-enters the budget automatically, at the immutable quoted amount.
CREATE OR REPLACE VIEW festival_costs AS
SELECT q.*,
 CASE WHEN state='released' THEN 0
      WHEN state='refunded' AND kind='topup' THEN amount_cents-round(amount_cents*refund_ratio)::bigint
      ELSE amount_cents+friend_cents-recovered-friend_recovered END AS cost
FROM (
 SELECT g.*,
  CASE
    WHEN g.kind='voucher' AND g.redeemed_at IS NULL THEN CASE WHEN g.released_at IS NOT NULL THEN 'released' ELSE 'reserved' END
    WHEN g.kind IN ('topup','invite') AND p.status IN ('REFUNDED','PARTIALLY_REFUNDED') THEN 'refunded'
    WHEN g.kind='topup' AND p.paid_at IS NULL AND p.status IN ('FAILED','CANCELLED','EXPIRED') THEN 'released'
    WHEN g.kind='topup' AND p.status IN ('PENDING','PAID','RECHARGING','FAILED') THEN 'reserved'
    WHEN g.kind='topup' AND g.released_at IS NOT NULL THEN 'late'
    ELSE 'credited' END AS state,
  CASE WHEN p.status='REFUNDED' THEN 1::numeric ELSE LEAST(1::numeric,GREATEST(0::numeric,COALESCE(p.refund_amount/NULLIF(p.amount,0),0)::numeric)) END AS refund_ratio
 FROM festival_grants g LEFT JOIN payment_orders p ON p.id=g.order_id
) q;

CREATE TABLE IF NOT EXISTS festival_events (
 id bigserial PRIMARY KEY, campaign_key text NOT NULL, user_id bigint NOT NULL,
 kind text NOT NULL, source text NOT NULL, delta int NOT NULL DEFAULT 0,
 info jsonb NOT NULL DEFAULT '{}', created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(campaign_key,user_id,kind,source)
);
CREATE INDEX IF NOT EXISTS idx_festival_events_kind ON festival_events(campaign_key,kind,created_at);
CREATE INDEX IF NOT EXISTS idx_festival_events_user ON festival_events(user_id,kind);
CREATE TABLE IF NOT EXISTS festival_meters (
 campaign_key text NOT NULL, user_id bigint NOT NULL, subject text NOT NULL,
 signal text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(campaign_key,user_id,subject,signal)
);
CREATE INDEX IF NOT EXISTS idx_festival_meter_count ON festival_meters(campaign_key,subject,signal,created_at);
CREATE TABLE IF NOT EXISTS festival_salt(id int PRIMARY KEY CHECK(id=1), secret text NOT NULL);
INSERT INTO festival_salt VALUES(1,gen_random_uuid()::text) ON CONFLICT DO NOTHING;
CREATE TABLE IF NOT EXISTS festival_coupons(
 id bigserial PRIMARY KEY, grant_id bigint UNIQUE NOT NULL REFERENCES festival_grants(id),
 user_id bigint NOT NULL, campaign_key text NOT NULL, kind text NOT NULL, group_id bigint,
 percent int NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), expires_at timestamptz NOT NULL,
 usage_id bigint UNIQUE, redeemed_at timestamptz
);
CREATE INDEX IF NOT EXISTS idx_festival_unused ON festival_coupons(user_id,expires_at) WHERE usage_id IS NULL;
CREATE TABLE IF NOT EXISTS festival_badges (
 user_id bigint NOT NULL, campaign_key text NOT NULL, title text NOT NULL,
 earned_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(user_id,campaign_key)
);
