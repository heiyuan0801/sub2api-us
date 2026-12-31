ALTER TABLE auth_identities DROP CONSTRAINT IF EXISTS auth_identities_provider_type_check;
ALTER TABLE auth_identities ADD CONSTRAINT auth_identities_provider_type_check
    CHECK (provider_type IN ('email', 'linuxdo', 'wechat', 'oidc', 'github', 'google', 'dingtalk', 'apple'));

ALTER TABLE auth_identity_channels DROP CONSTRAINT IF EXISTS auth_identity_channels_provider_type_check;
ALTER TABLE auth_identity_channels ADD CONSTRAINT auth_identity_channels_provider_type_check
    CHECK (provider_type IN ('email', 'linuxdo', 'wechat', 'oidc', 'github', 'google', 'dingtalk', 'apple'));

ALTER TABLE pending_auth_sessions DROP CONSTRAINT IF EXISTS pending_auth_sessions_provider_type_check;
ALTER TABLE pending_auth_sessions ADD CONSTRAINT pending_auth_sessions_provider_type_check
    CHECK (provider_type IN ('email', 'linuxdo', 'wechat', 'oidc', 'github', 'google', 'dingtalk', 'apple'));

ALTER TABLE user_provider_default_grants DROP CONSTRAINT IF EXISTS user_provider_default_grants_provider_type_check;
ALTER TABLE user_provider_default_grants ADD CONSTRAINT user_provider_default_grants_provider_type_check
    CHECK (provider_type IN ('email', 'linuxdo', 'wechat', 'oidc', 'github', 'google', 'dingtalk', 'apple'));

ALTER TABLE auth_identities ADD COLUMN IF NOT EXISTS apple_revocation_token_encrypted TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS auth_identities_apple_user_idx ON auth_identities (user_id) WHERE provider_type = 'apple';

CREATE TABLE IF NOT EXISTS account_deletion_requests (
    request_id VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL,
    idempotency_key VARCHAR(128) NOT NULL,
    status VARCHAR(24) NOT NULL CHECK (status IN ('completed')),
    manual_apple_revocation_required BOOLEAN NOT NULL DEFAULT FALSE,
    retention_notice TEXT NOT NULL,
    status_token_hash CHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL,
    UNIQUE (user_id, idempotency_key)
);
