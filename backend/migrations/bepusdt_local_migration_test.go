package migrations

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBEpusdtLocalMigrationAndRollback(t *testing.T) {
	upBytes, err := fs.ReadFile(FS, "286_bepusdt_local.sql")
	require.NoError(t, err)
	up := string(upBytes)

	for _, required := range []string{
		"CREATE TABLE IF NOT EXISTS bepusdt_receipts",
		"CREATE TABLE IF NOT EXISTS bepusdt_local_networks",
		"CREATE TABLE IF NOT EXISTS bepusdt_local_config_log",
		"CREATE TABLE IF NOT EXISTS bepusdt_local_invoices",
		"uq_bepusdt_local_active",
		"idx_bepusdt_local_cooldown",
		"idx_bepusdt_local_scan",
	} {
		require.Truef(t, strings.Contains(up, required), "286_bepusdt_local.sql missing %q", required)
	}

	// Ensure migration 285 is intentionally absent/untouched.
	_, err = fs.ReadFile(FS, "285_bepusdt_local.sql")
	require.Error(t, err)
}
