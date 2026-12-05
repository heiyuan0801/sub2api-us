-- 271_trial_credit_grants.sql
-- Admin-configurable trial credit grants with strict anti-abuse deduplication across
-- both (user_id, grant_type) and (provider, provider_subject).
CREATE TABLE IF NOT EXISTS trial_credit_grants (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    grant_type VARCHAR(32) NOT NULL,
    provider VARCHAR(32) NOT NULL,
    provider_subject VARCHAR(255) NOT NULL,
    amount DECIMAL(20, 8) NOT NULL DEFAULT 0.00000000,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_trial_credit_grants_user_grant_type UNIQUE (user_id, grant_type),
    CONSTRAINT uq_trial_credit_grants_provider_subject UNIQUE (provider, provider_subject)
);

CREATE INDEX IF NOT EXISTS idx_trial_credit_grants_user_id ON trial_credit_grants (user_id);
CREATE INDEX IF NOT EXISTS idx_trial_credit_grants_created_at ON trial_credit_grants (created_at);
