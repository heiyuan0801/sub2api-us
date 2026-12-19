-- Add subscription auto-renewal (wallet balance + saved Stripe card + Waffo Pancake native recurring)
-- and optional Waffo subscription product mapping on subscription_plans.

ALTER TABLE subscription_plans
    ADD COLUMN IF NOT EXISTS waffo_product_id VARCHAR(128) NOT NULL DEFAULT '';

ALTER TABLE user_subscriptions
    ADD COLUMN IF NOT EXISTS auto_renew BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS auto_renew_plan_id BIGINT NULL REFERENCES subscription_plans(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS auto_renew_provider VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_renew_external_id VARCHAR(128) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_renew_external_status VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_renew_provider_instance_id VARCHAR(64) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_renew_failed_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS auto_renew_last_error TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS auto_renew_last_attempt_at TIMESTAMPTZ NULL;

CREATE INDEX IF NOT EXISTS idx_user_subscriptions_auto_renew_due
    ON user_subscriptions (expires_at)
    WHERE auto_renew = TRUE AND status = 'active' AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_user_subscriptions_auto_renew_external_id
    ON user_subscriptions (auto_renew_external_id)
    WHERE auto_renew_external_id <> '' AND deleted_at IS NULL;
