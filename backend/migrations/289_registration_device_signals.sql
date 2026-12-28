-- Anti-abuse: persist per-user registration device ID hash and browser hardware
-- fingerprint hash alongside user_registration_ips so same-device self-invites
-- are detected even across proxy IP rotation and incognito browser windows.
ALTER TABLE user_registration_ips
    ADD COLUMN IF NOT EXISTS device_id_hash VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS device_fp_hash VARCHAR(64) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_user_registration_ips_device_id_created_at
    ON user_registration_ips (device_id_hash, created_at DESC)
    WHERE device_id_hash <> '';

CREATE INDEX IF NOT EXISTS idx_user_registration_ips_device_fp_created_at
    ON user_registration_ips (device_fp_hash, created_at DESC)
    WHERE device_fp_hash <> '';
