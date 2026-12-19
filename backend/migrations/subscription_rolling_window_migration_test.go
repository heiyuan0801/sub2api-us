package migrations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubscriptionRollingWindowAndOverflowMigration(t *testing.T) {
	content, err := FS.ReadFile("281_subscription_rolling_window_and_overflow.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "ALTER TABLE groups")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS window_hours INTEGER NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS window_limit_usd DECIMAL(20,8) NULL")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS allow_balance_overflow BOOLEAN NOT NULL DEFAULT FALSE")
	require.Contains(t, sql, "ALTER TABLE user_subscriptions")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS window_start TIMESTAMPTZ NULL")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS window_usage_usd DECIMAL(20,8) NOT NULL DEFAULT 0")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS overflow_to_balance BOOLEAN NOT NULL DEFAULT TRUE")

	rollbackBytes, err := os.ReadFile(filepath.Join("rollback", "281_subscription_rolling_window_and_overflow.sql"))
	require.NoError(t, err)
	rb := strings.Join(strings.Fields(string(rollbackBytes)), " ")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS overflow_to_balance")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS window_usage_usd")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS window_start")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS allow_balance_overflow")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS window_limit_usd")
	require.Contains(t, rb, "DROP COLUMN IF EXISTS window_hours")
}
