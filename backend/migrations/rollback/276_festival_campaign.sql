-- Stop the new application first. Keep the festival ledger and its history for audit.
-- Separate participation records cannot be folded into the old daily unique index.
BEGIN;
DROP VIEW IF EXISTS active_festival;
CREATE TABLE IF NOT EXISTS festival_claims_archive (LIKE reward_activity_claims INCLUDING DEFAULTS);
WITH moved AS (DELETE FROM reward_activity_claims WHERE campaign_key <> '' RETURNING *)
INSERT INTO festival_claims_archive SELECT * FROM moved;
CREATE UNIQUE INDEX IF NOT EXISTS uq_reward_activity_check_in
    ON reward_activity_claims(user_id, activity_day) WHERE kind='check_in';
DROP INDEX IF EXISTS uq_reward_check_in_campaign;
ALTER TABLE reward_activity_claims DROP COLUMN IF EXISTS campaign_key;
UPDATE settings SET value=jsonb_set(value::jsonb,'{enabled}','false')::text WHERE key='festival_campaign';
DELETE FROM schema_migrations WHERE filename = '276_festival_campaign.sql';
COMMIT;
