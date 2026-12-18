-- Stop all workers first. Preserve rewards, redemptions and audit entries.
BEGIN;
DROP TRIGGER IF EXISTS festival_release_order ON payment_orders;
DROP FUNCTION IF EXISTS release_festival_order();
DROP VIEW IF EXISTS festival_costs;
CREATE OR REPLACE VIEW active_festival AS
SELECT value::jsonb AS cfg,value::jsonb->>'key' AS campaign_key FROM settings
WHERE key='festival_campaign' AND value::jsonb->>'enabled'='true'
AND (value::jsonb->>'starts_at')::timestamptz<=statement_timestamp()
AND (value::jsonb->>'ends_at')::timestamptz>statement_timestamp();
DROP VIEW IF EXISTS festival_catalog;
UPDATE settings SET value=jsonb_set(value::jsonb,'{enabled}','false')::text WHERE key='festival_campaign';
DELETE FROM schema_migrations WHERE filename = '277_festival_operations.sql';
COMMIT;
