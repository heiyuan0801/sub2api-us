-- One scheduled campaign is stored under settings.festival_campaign. The ordinary
-- settings never change. Event keys namespace spend, claims and the budget ledger.
ALTER TABLE reward_activity_claims ADD COLUMN IF NOT EXISTS campaign_key text NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS uq_reward_check_in_campaign
    ON reward_activity_claims(user_id, activity_day, campaign_key) WHERE kind='check_in';
DROP INDEX IF EXISTS uq_reward_activity_check_in;

CREATE TABLE IF NOT EXISTS festival_spend (
    campaign_key text NOT NULL,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    spend_day date NOT NULL,
    amount numeric(24,8) NOT NULL CHECK(amount >= 0),
    PRIMARY KEY(campaign_key, user_id)
);
CREATE TABLE IF NOT EXISTS festival_grants (
    id bigserial PRIMARY KEY,
    campaign_key text NOT NULL,
    grant_day date NOT NULL DEFAULT ((statement_timestamp() AT TIME ZONE 'Asia/Shanghai')::date),
    user_id bigint NOT NULL,
    friend_id bigint,
    kind text NOT NULL CHECK(kind IN ('signup','invite','topup','check_in','wheel')),
    source text NOT NULL,
    amount_cents bigint NOT NULL CHECK(amount_cents >= 0),
    friend_cents bigint NOT NULL DEFAULT 0 CHECK(friend_cents >= 0),
    order_id bigint,
    created_at timestamptz NOT NULL DEFAULT NOW(),
    UNIQUE(campaign_key,kind,source)
);
CREATE INDEX IF NOT EXISTS idx_festival_grants_user ON festival_grants(campaign_key,user_id,id DESC);
CREATE INDEX IF NOT EXISTS idx_festival_grants_friend ON festival_grants(campaign_key,friend_id) WHERE friend_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_festival_grants_day ON festival_grants(campaign_key,grant_day);
CREATE INDEX IF NOT EXISTS idx_festival_grants_feed ON festival_grants(campaign_key,id DESC) WHERE kind='wheel' AND amount_cents > 0;

CREATE OR REPLACE VIEW active_festival AS
WITH selected AS MATERIALIZED (SELECT value::jsonb AS cfg FROM settings WHERE key='festival_campaign')
SELECT cfg, cfg->>'key' AS campaign_key FROM selected
WHERE cfg->>'enabled'='true'
  AND (cfg->>'starts_at')::timestamptz <= statement_timestamp()
  AND (cfg->>'ends_at')::timestamptz > statement_timestamp();
