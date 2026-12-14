-- Prevent free trial credit farming from the same IPv4 address or IPv6 /64 subnet.
-- Each (ip_bucket, grant_type) may receive a trial credit bonus at most once.
CREATE TABLE IF NOT EXISTS trial_credit_ip_claims (
    ip_bucket  VARCHAR(64) NOT NULL,
    grant_type VARCHAR(32) NOT NULL,
    user_id    BIGINT NOT NULL,
    raw_ip     VARCHAR(64) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (ip_bucket, grant_type)
);

CREATE INDEX IF NOT EXISTS idx_trial_credit_ip_claims_user_id ON trial_credit_ip_claims (user_id);
