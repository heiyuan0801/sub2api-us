-- Shared links are opaque and scoped to the campaign. One start per owner and game
-- and one action per helper and link use the existing event uniqueness constraint.
CREATE UNIQUE INDEX IF NOT EXISTS uq_festival_share_code ON festival_events(campaign_key, (info->>'code'))
 WHERE kind IN ('boost_start','cut_start');
CREATE INDEX IF NOT EXISTS idx_festival_help ON festival_events(campaign_key,source,kind,id DESC)
 WHERE kind IN ('boost','cut');
ALTER TABLE festival_grants DROP CONSTRAINT IF EXISTS festival_grants_kind_check;
ALTER TABLE festival_grants ADD CONSTRAINT festival_grants_kind_check CHECK(kind IN
 ('signup','invite','topup','check_in','wheel','exchange','voucher','packet','ranking','bargain'));
