-- 268_user_balance_webhook.sql
-- Add optional low-balance alert webhook URL (Discord / Slack / custom JSON) to users table.
ALTER TABLE users ADD COLUMN IF NOT EXISTS balance_notify_webhook_url VARCHAR(500) NOT NULL DEFAULT '';
