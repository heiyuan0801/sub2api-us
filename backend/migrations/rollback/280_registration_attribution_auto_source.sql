DROP INDEX IF EXISTS idx_user_reg_attr_landing_path;
DROP INDEX IF EXISTS idx_user_reg_attr_referrer_host;
DROP INDEX IF EXISTS idx_user_reg_attr_country_code;
DROP INDEX IF EXISTS idx_user_reg_attr_detected_source;
DROP INDEX IF EXISTS idx_user_reg_attr_detected_channel;

ALTER TABLE user_registration_attributions
    DROP COLUMN IF EXISTS accept_language,
    DROP COLUMN IF EXISTS registration_ip,
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS detected_source,
    DROP COLUMN IF EXISTS detected_channel,
    DROP COLUMN IF EXISTS click_id_type,
    DROP COLUMN IF EXISTS landing_path,
    DROP COLUMN IF EXISTS referrer_url,
    DROP COLUMN IF EXISTS referrer_host;
