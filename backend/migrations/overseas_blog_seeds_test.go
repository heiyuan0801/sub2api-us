package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigration272OverseasBlogSeedsIsIdempotentAndEmbedded(t *testing.T) {
	content, err := FS.ReadFile("272_overseas_blog_seeds.sql")
	require.NoError(t, err)

	sql := string(content)
	require.NotEmpty(t, strings.TrimSpace(sql))
	require.NotContains(t, strings.ToUpper(sql), "CONCURRENTLY")
	require.NotContains(t, strings.ToUpper(sql), "DO UPDATE")

	for _, required := range []string{
		"INSERT INTO blog_posts",
		"INSERT INTO blog_publications",
		"INSERT INTO blog_translations",
		"INSERT INTO blog_translation_publications",
		"ON CONFLICT (slug) DO NOTHING",
		"ON CONFLICT DO NOTHING",
		"reduce-claude-code-api-cost-guide",
		"cursor-cline-codex-cli-unified-api-setup",
		"ai-model-api-pricing-comparison-claude-gpt-gemini",
		"zero-data-retention-privacy-architecture-for-developers",
		"team-ai-api-billing-budget-caps-and-receipts",
	} {
		require.Contains(t, sql, required)
	}
}
