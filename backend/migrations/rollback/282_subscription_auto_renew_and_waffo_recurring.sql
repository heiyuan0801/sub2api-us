DROP INDEX IF EXISTS idx_user_subscriptions_auto_renew_external_id;
DROP INDEX IF EXISTS idx_user_subscriptions_auto_renew_due;

ALTER TABLE user_subscriptions
    DROP COLUMN IF EXISTS auto_renew_last_attempt_at,
    DROP COLUMN IF EXISTS auto_renew_last_error,
    DROP COLUMN IF EXISTS auto_renew_failed_count,
    DROP COLUMN IF EXISTS auto_renew_provider_instance_id,
    DROP COLUMN IF EXISTS auto_renew_external_status,
    DROP COLUMN IF EXISTS auto_renew_external_id,
    DROP COLUMN IF EXISTS auto_renew_provider,
    DROP COLUMN IF EXISTS auto_renew_plan_id,
    DROP COLUMN IF EXISTS auto_renew;

ALTER TABLE subscription_plans
    DROP COLUMN IF EXISTS waffo_product_id;
