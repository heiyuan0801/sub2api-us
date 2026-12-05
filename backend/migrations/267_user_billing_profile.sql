-- 267_user_billing_profile.sql
-- Add optional buyer billing profile fields to users table for payment receipts.
ALTER TABLE users ADD COLUMN IF NOT EXISTS billing_name VARCHAR(200) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS billing_address TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS billing_country VARCHAR(100) NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS billing_tax_id VARCHAR(100) NOT NULL DEFAULT '';
