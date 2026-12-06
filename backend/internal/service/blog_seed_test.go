package service

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/migrations"
	"github.com/stretchr/testify/require"
)

type parsedBlogSeedTranslation struct {
	locale      string
	slug        string
	sourceHash  string
	title       string
	description string
	markdown    string
}

type parsedBlogSeedArticle struct {
	slug         string
	title        string
	description  string
	markdown     string
	translations []parsedBlogSeedTranslation
}

func extractDollarQuoted(t *testing.T, sql, tag string) string {
	t.Helper()
	delim := "$" + tag + "$"
	start := strings.Index(sql, delim)
	require.NotEqual(t, -1, start, "missing opening dollar-quote %s", delim)
	rest := sql[start+len(delim):]
	end := strings.Index(rest, delim)
	require.NotEqual(t, -1, end, "missing closing dollar-quote %s", delim)
	return rest[:end]
}

func parseOverseasBlogSeedsSQL(t *testing.T, sql string) []parsedBlogSeedArticle {
	t.Helper()
	postRe := regexp.MustCompile(`INSERT INTO blog_posts \(slug, title, description, markdown, revision, status, locale, updated_at\)\s+VALUES \(\s+'([a-z0-9-]+)',\s+\$(p\d+_en_t)\$`)
	trRe := regexp.MustCompile(`\('([A-Za-z-]+)', '([a-z0-9-]+)', '([0-9a-f]{64})', \$(p\d+_[a-z_]+)_t\$`)

	blocks := strings.Split(sql, "WITH inserted_post AS (")
	require.Greater(t, len(blocks), 1, "expected CTE blocks in 272_overseas_blog_seeds.sql")

	articles := make([]parsedBlogSeedArticle, 0, len(blocks)-1)
	for _, block := range blocks[1:] {
		pm := postRe.FindStringSubmatch(block)
		require.Len(t, pm, 3, "failed to match blog_posts INSERT in CTE block")
		slug := pm[1]
		titleTag := pm[2]
		prefix := strings.TrimSuffix(titleTag, "_t")

		article := parsedBlogSeedArticle{
			slug:        slug,
			title:       extractDollarQuoted(t, block, titleTag),
			description: extractDollarQuoted(t, block, prefix+"_d"),
			markdown:    extractDollarQuoted(t, block, prefix+"_m"),
		}

		trMatches := trRe.FindAllStringSubmatch(block, -1)
		for _, tm := range trMatches {
			trPrefix := tm[4]
			article.translations = append(article.translations, parsedBlogSeedTranslation{
				locale:      tm[1],
				slug:        tm[2],
				sourceHash:  tm[3],
				title:       extractDollarQuoted(t, block, trPrefix+"_t"),
				description: extractDollarQuoted(t, block, trPrefix+"_d"),
				markdown:    extractDollarQuoted(t, block, trPrefix+"_m"),
			})
		}

		articles = append(articles, article)
	}
	return articles
}

func TestOverseasBlogSeedsMigrationIntegrityAndSourceHash(t *testing.T) {
	raw, err := migrations.FS.ReadFile("272_overseas_blog_seeds.sql")
	require.NoError(t, err)
	sql := string(raw)

	// Transactional migration runner rejects any file containing CONCURRENTLY.
	require.NotContains(t, strings.ToUpper(sql), "CONCURRENTLY")

	// Strict brand neutrality and safe Markdown checks.
	lowerSQL := strings.ToLower(sql)
	require.NotContains(t, lowerSQL, "weilai")
	require.NotContains(t, lowerSQL, "<script")
	require.NotContains(t, lowerSQL, "javascript:")

	// Idempotency: must never overwrite or delete operator-edited posts.
	require.NotContains(t, strings.ToUpper(sql), "DO UPDATE")
	require.NotContains(t, strings.ToUpper(sql), "DELETE FROM BLOG_")
	blocks := strings.Split(sql, "WITH inserted_post AS (")
	require.Len(t, blocks, 6, "expected header + 5 CTE article blocks")
	for i, block := range blocks[1:] {
		require.Equal(t, 1, strings.Count(block, "ON CONFLICT (slug) DO NOTHING"), "article %d missing ON CONFLICT (slug) DO NOTHING", i+1)
		require.Equal(t, 3, strings.Count(block, "ON CONFLICT DO NOTHING"), "article %d must guard publications, translations, and translation publications with ON CONFLICT DO NOTHING", i+1)
	}

	expectedSlugs := []string{
		"reduce-claude-code-api-cost-guide",
		"cursor-cline-codex-cli-unified-api-setup",
		"ai-model-api-pricing-comparison-claude-gpt-gemini",
		"zero-data-retention-privacy-architecture-for-developers",
		"team-ai-api-billing-budget-caps-and-receipts",
	}
	expectedTargets, err := BlogTargetLocales("en", nil)
	require.NoError(t, err)
	require.Len(t, expectedTargets, 8)

	allowedLinks := map[string]struct{}{
		"/model-plaza":     {},
		"/quickstart":      {},
		"/playground":      {},
		"/privacy":         {},
		"/refund-policy":   {},
		"/legal/tokushoho": {},
		"/purchase":        {},
		"/teams":           {},
		"/orders":          {},
		"/profile":         {},
		"/keys":            {},
	}
	linkRe := regexp.MustCompile(`\]\(([^)]+)\)`)

	articles := parseOverseasBlogSeedsSQL(t, sql)
	require.Len(t, articles, len(expectedSlugs))

	seenSlugs := make(map[string]struct{}, 45)
	enLocale := "en"

	for i, article := range articles {
		require.Equal(t, expectedSlugs[i], article.slug)
		require.NotContains(t, seenSlugs, article.slug)
		seenSlugs[article.slug] = struct{}{}

		// Verify English canonical post satisfies BlogInput.Normalize(0) verbatim.
		normalized, err := (BlogInput{
			BlogFields: BlogFields{
				Slug:        article.slug,
				Title:       article.title,
				Description: article.description,
			},
			Locale:   &enLocale,
			Markdown: article.markdown,
			Revision: 0,
		}).Normalize(0)
		require.NoError(t, err, "article %s failed BlogInput.Normalize", article.slug)
		require.Equal(t, article.slug, normalized.Slug)
		require.Equal(t, article.title, normalized.Title)
		require.Equal(t, article.description, normalized.Description)
		require.True(t, ValidPublicBlogSlug(article.slug))
		require.Contains(t, article.markdown, "| --- |")
		require.Contains(t, article.markdown, "## ")

		for _, match := range linkRe.FindAllStringSubmatch(article.markdown, -1) {
			_, ok := allowedLinks[match[1]]
			require.True(t, ok, "unexpected link %q in %s", match[1], article.slug)
		}

		expectedHash := BlogSourceHash(BlogFields{
			Slug:        article.slug,
			Title:       article.title,
			Description: article.description,
		}, "en", article.markdown)

		require.Len(t, article.translations, len(expectedTargets), "article %s must have 8 translations", article.slug)
		seenLocales := make(map[string]struct{}, len(expectedTargets))

		for _, tr := range article.translations {
			require.True(t, ValidBlogLocale(tr.locale), "invalid locale %q", tr.locale)
			require.NotEqual(t, "en", tr.locale)
			require.NotContains(t, seenLocales, tr.locale)
			seenLocales[tr.locale] = struct{}{}

			require.True(t, ValidBlogSlug(tr.slug), "invalid translated slug %q", tr.slug)
			require.True(t, ValidPublicBlogSlug(tr.slug), "invalid public translated slug %q", tr.slug)
			require.NotContains(t, seenSlugs, tr.slug, "duplicate slug %q", tr.slug)
			seenSlugs[tr.slug] = struct{}{}

			require.Equal(t, expectedHash, tr.sourceHash, "source_hash mismatch for %s (%s)", article.slug, tr.locale)

			require.Equal(t, strings.TrimSpace(tr.title), tr.title)
			require.Equal(t, strings.TrimSpace(tr.description), tr.description)
			require.NotEmpty(t, tr.title)
			require.NotEmpty(t, tr.description)
			require.NotEmpty(t, strings.TrimSpace(tr.markdown))
			require.LessOrEqual(t, utf8.RuneCountInString(tr.title), 160, "title too long for %s", tr.slug)
			require.LessOrEqual(t, utf8.RuneCountInString(tr.description), 320, "description too long for %s", tr.slug)
			require.LessOrEqual(t, len(tr.markdown), MaxDocMarkdownBytes, "markdown too large for %s", tr.slug)
			require.True(t, utf8.ValidString(tr.title) && utf8.ValidString(tr.description) && utf8.ValidString(tr.markdown))
			require.NotContains(t, tr.markdown, "\x00")
			require.Contains(t, tr.markdown, "| --- |", "missing markdown table in %s", tr.slug)
			require.Contains(t, tr.markdown, "## ", "missing markdown headings in %s", tr.slug)

			for _, match := range linkRe.FindAllStringSubmatch(tr.markdown, -1) {
				_, ok := allowedLinks[match[1]]
				require.True(t, ok, "unexpected link %q in %s", match[1], tr.slug)
			}
		}

		for _, target := range expectedTargets {
			require.Contains(t, seenLocales, target, "article %s missing locale %s", article.slug, target)
		}
	}

	require.Len(t, seenSlugs, 45)
}
