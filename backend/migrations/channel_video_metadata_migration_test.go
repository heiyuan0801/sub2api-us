package migrations

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChannelVideoMetadataMigration(t *testing.T) {
	upBytes, err := fs.ReadFile(FS, "292_channel_video_metadata.sql")
	require.NoError(t, err)
	up := string(upBytes)

	for _, required := range []string{
		"ALTER TABLE channel_model_pricing",
		"ADD COLUMN IF NOT EXISTS video_metadata JSONB DEFAULT NULL",
		"COMMENT ON COLUMN channel_model_pricing.video_metadata",
	} {
		require.Truef(t, strings.Contains(up, required), "292_channel_video_metadata.sql missing %q", required)
	}
}
