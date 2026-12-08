package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDocsTranslationsMigrationEmbeddedAndIdempotent(t *testing.T) {
	raw, err := FS.ReadFile("273_docs_translations.sql")
	require.NoError(t, err)
	sql := string(raw)

	for _, fragment := range []string{
		"ALTER TABLE docs_categories ADD COLUMN IF NOT EXISTS name_i18n JSONB NOT NULL DEFAULT '{}'::jsonb",
		"ALTER TABLE docs_articles ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE docs_publications ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT ''",
		"CREATE TABLE IF NOT EXISTS docs_translations",
		"CREATE INDEX IF NOT EXISTS docs_translations_queue_idx",
		"CREATE TABLE IF NOT EXISTS docs_translation_publications",
		"CREATE INDEX IF NOT EXISTS docs_translation_publications_search",
		"search_vector TSVECTOR GENERATED ALWAYS AS",
	} {
		require.True(t, strings.Contains(sql, fragment), "expected migration to contain %q", fragment)
	}
}
