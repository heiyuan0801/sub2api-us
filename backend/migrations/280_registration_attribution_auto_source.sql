-- Expand user_registration_attributions with automatic referrer/landing/click-id/geo
-- signals and auto-classified channel/source columns for zero-touch acquisition analytics.
ALTER TABLE user_registration_attributions
    ADD COLUMN IF NOT EXISTS referrer_host VARCHAR(160) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS referrer_url VARCHAR(320) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS landing_path VARCHAR(240) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS click_id_type VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS detected_channel VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS detected_source VARCHAR(120) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS country_code VARCHAR(8) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS registration_ip VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS accept_language VARCHAR(32) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_user_reg_attr_detected_channel ON user_registration_attributions (detected_channel);
CREATE INDEX IF NOT EXISTS idx_user_reg_attr_detected_source ON user_registration_attributions (detected_source);
CREATE INDEX IF NOT EXISTS idx_user_reg_attr_country_code ON user_registration_attributions (country_code);
CREATE INDEX IF NOT EXISTS idx_user_reg_attr_referrer_host ON user_registration_attributions (referrer_host);
CREATE INDEX IF NOT EXISTS idx_user_reg_attr_landing_path ON user_registration_attributions (landing_path);
