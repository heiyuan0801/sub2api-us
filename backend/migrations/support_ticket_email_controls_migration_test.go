package migrations

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSupportTicketEmailControlsMigration(t *testing.T) {
	upBytes, err := fs.ReadFile(FS, "291_support_ticket_email_controls.sql")
	require.NoError(t, err)
	up := string(upBytes)

	for _, required := range []string{
		"ALTER TABLE support_tickets",
		"user_last_read_at TIMESTAMPTZ",
		"staff_last_read_at TIMESTAMPTZ",
		"support_ticket_email_outbox_finished_idx",
	} {
		require.Truef(t, strings.Contains(up, required), "291_support_ticket_email_controls.sql missing %q", required)
	}
}
