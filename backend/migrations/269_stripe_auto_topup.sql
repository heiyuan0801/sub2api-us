-- 269_stripe_auto_topup.sql
-- Stripe Auto Top-Up per-user configuration and saved payment method metadata.
CREATE TABLE IF NOT EXISTS user_auto_topup_configs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT FALSE,
    provider_instance_id VARCHAR(64) NOT NULL DEFAULT '',
    stripe_customer_id VARCHAR(128) NOT NULL DEFAULT '',
    stripe_payment_method_id VARCHAR(128) NOT NULL DEFAULT '',
    card_brand VARCHAR(32) NOT NULL DEFAULT '',
    card_last4 VARCHAR(8) NOT NULL DEFAULT '',
    card_exp_month INTEGER NOT NULL DEFAULT 0,
    card_exp_year INTEGER NOT NULL DEFAULT 0,
    threshold_amount DECIMAL(20, 2) NOT NULL DEFAULT 10.00,
    topup_amount DECIMAL(20, 2) NOT NULL DEFAULT 50.00,
    monthly_cap DECIMAL(20, 2) NOT NULL DEFAULT 250.00,
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    last_triggered_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_user_auto_topup_configs_enabled ON user_auto_topup_configs (enabled);
