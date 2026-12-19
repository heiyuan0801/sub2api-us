package migrations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubscriptionAutoRenewAndWaffoRecurringMigration(t *testing.T) {
	content, err := FS.ReadFile("282_subscription_auto_renew_and_waffo_recurring.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "ALTER TABLE subscription_plans")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS waffo_product_id VARCHAR(128) NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ALTER TABLE user_subscriptions")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_plan_id BIGINT NULL REFERENCES subscription_plans(id) ON DELETE SET NULL")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_provider VARCHAR(32) NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_external_id VARCHAR(128) NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_external_status VARCHAR(32) NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_provider_instance_id VARCHAR(64) NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_failed_count INTEGER NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_last_error TEXT NOT NULL DEFAULT ''")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS auto_renew_last_attempt_at TIMESTAMPTZ NULL")

	rollbackBytes, err := os.ReadFile(filepath.Join("rollback", "282_subscription_auto_renew_and_waffo_recurring.sql"))
	require.NoError(t, err)
	rb := strings.Join(strings.Fields(string(rollbackBytes)), " ")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS auto_renew")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS auto_renew_plan_id")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS auto_renew_external_id")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS waffo_product_id")
}
