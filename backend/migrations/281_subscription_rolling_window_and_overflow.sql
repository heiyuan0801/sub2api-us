-- Add configurable N-hour rolling burst window and Extra Usage wallet balance overflow
-- support for OpenCode Go-style subscription mode.
ALTER TABLE groups
    ADD COLUMN IF NOT EXISTS window_hours INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS window_limit_usd DECIMAL(20,8) NULL,
    ADD COLUMN IF NOT EXISTS allow_balance_overflow BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE user_subscriptions
    ADD COLUMN IF NOT EXISTS window_start TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS window_usage_usd DECIMAL(20,8) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS overflow_to_balance BOOLEAN NOT NULL DEFAULT TRUE;
