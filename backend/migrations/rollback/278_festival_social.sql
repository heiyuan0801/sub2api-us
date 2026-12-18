-- Stop the new workers first. NOT VALID preserves previous payouts for accounting.
BEGIN;
DROP INDEX IF EXISTS uq_festival_share_code;
DROP INDEX IF EXISTS idx_festival_help;
ALTER TABLE festival_grants DROP CONSTRAINT IF EXISTS festival_grants_kind_check;
ALTER TABLE festival_grants ADD CONSTRAINT festival_grants_kind_check CHECK(kind IN
 ('signup','invite','topup','check_in','wheel','exchange','voucher','packet','ranking')) NOT VALID;
DELETE FROM schema_migrations WHERE filename = '278_festival_social.sql';
COMMIT;
