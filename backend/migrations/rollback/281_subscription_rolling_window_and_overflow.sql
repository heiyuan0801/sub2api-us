ALTER TABLE user_subscriptions
    DROP COLUMN IF EXISTS overflow_to_balance,
    DROP COLUMN IF EXISTS window_usage_usd,
    DROP COLUMN IF EXISTS window_start;

ALTER TABLE groups
    DROP COLUMN IF EXISTS allow_balance_overflow,
    DROP COLUMN IF EXISTS window_limit_usd,
    DROP COLUMN IF EXISTS window_hours;
