-- P0 anti-abuse: per-IP and per-subnet self-registration tracking table.
CREATE TABLE IF NOT EXISTS user_registration_ips (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    ip_key VARCHAR(64) NOT NULL,
    subnet_key VARCHAR(64) NOT NULL DEFAULT '',
    raw_ip VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_registration_ips_ip_key_created_at
    ON user_registration_ips (ip_key, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_user_registration_ips_subnet_key_created_at
    ON user_registration_ips (subnet_key, created_at DESC);
