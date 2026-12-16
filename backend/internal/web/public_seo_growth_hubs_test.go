//go:build unit

package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPublicSEOGrowthHubs(t *testing.T) {
	settings := PublicSEOSettings{
		SiteName:     "OpenMo",
		FrontendURL:  "https://openmo.dev",
		MarketPublic: true,
	}
	catalog := &providerPricingTestCatalog{
		entries: []PublicModelCatalogEntry{
			{
				Name:            "claude-sonnet-5-5",
				Platform:        "anthropic",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.000002),
				InputPrice:      floatPtr(0.0000006),
				BaseOutputPrice: floatPtr(0.00001),
				OutputPrice:     floatPtr(0.000003),
				CacheReadPrice:  floatPtr(0.00000003),
			},
			{
				Name:            "gpt-6.3-astra",
				Platform:        "openai",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.000008),
				InputPrice:      floatPtr(0.0000016),
				BaseOutputPrice: floatPtr(0.00004),
				OutputPrice:     floatPtr(0.000008),
			},
			{
				Name:            "deepseek-v4.1-flash",
				Platform:        "deepseek",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.00000015),
				InputPrice:      floatPtr(0.0000000465),
				BaseOutputPrice: floatPtr(0.0000006),
				OutputPrice:     floatPtr(0.000000186),
			},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", nil, nil).WithModels(catalog)

	// 1. /compare/openrouter renders full SSR comparison, JSON-LD (FAQPage + SoftwareApplication + BreadcrumbList), 9-lang hreflang.
	compMeta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/compare/openrouter", nil))
	require.True(t, ok)
	require.False(t, compMeta.NoIndex)
	require.Equal(t, 0, compMeta.Status)
	require.Equal(t, "https://openmo.dev/compare/openrouter", compMeta.Canonical)
	require.Contains(t, compMeta.Title, "OpenRouter Alternatives")
	require.Len(t, compMeta.Alternates, len(seoLanguages)+1)
	require.True(t, json.Valid(compMeta.Structured))
	compJSON := string(compMeta.Structured)
	require.Contains(t, compJSON, `"@type":"FAQPage"`)
	require.Contains(t, compJSON, `"@type":"SoftwareApplication"`)
	require.Contains(t, compJSON, `"@type":"BreadcrumbList"`)
	require.Contains(t, compMeta.BodyHTML, `data-ssr-page="compare-hub"`)
	require.Contains(t, compMeta.BodyHTML, `claude-sonnet-5-5`)
	require.Contains(t, compMeta.BodyHTML, `href="/compare/siliconflow"`)

	// Alias & zh localization on /compare/together?lang=zh
	compZH, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/compare/together?lang=zh", nil))
	require.False(t, compZH.NoIndex)
	require.Equal(t, "https://openmo.dev/compare/together-ai?lang=zh", compZH.Canonical)
	require.Contains(t, compZH.Title, "Together AI 替代方案")

	// Unknown competitor -> 404 + noindex
	compMissing, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/compare/nonexistent-vendor", nil))
	require.Equal(t, http.StatusNotFound, compMissing.Status)
	require.True(t, compMissing.NoIndex)

	// 2. /pricing/claude-code has its own dedicated canonical, subscription vs payg table, and FAQPage JSON-LD.
	ccMeta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/pricing/claude-code", nil))
	require.True(t, ok)
	require.False(t, ccMeta.NoIndex)
	require.Equal(t, "https://openmo.dev/pricing/claude-code", ccMeta.Canonical)
	require.Contains(t, ccMeta.Title, "Claude Code API Pricing")
	require.Contains(t, ccMeta.Title, "70%")
	require.Contains(t, ccMeta.BodyHTML, "ANTHROPIC_BASE_URL")
	require.Contains(t, ccMeta.BodyHTML, "Claude Pro")
	require.Contains(t, string(ccMeta.Structured), `"@type":"FAQPage"`)
	require.Contains(t, string(ccMeta.Structured), `"@type":"ItemList"`)

	// 3. /guides/codex and /guides/opencode render HowTo + FAQPage JSON-LD and real configs.
	codexMeta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/guides/codex-cli", nil))
	require.True(t, ok)
	require.False(t, codexMeta.NoIndex)
	require.Equal(t, "https://openmo.dev/guides/codex", codexMeta.Canonical)
	require.Contains(t, codexMeta.Title, "Codex Custom API Endpoint")
	require.Contains(t, codexMeta.BodyHTML, `data-ssr-page="tool-guide"`)
	require.Contains(t, codexMeta.BodyHTML, `wire_api = &#34;responses&#34;`)
	require.Contains(t, string(codexMeta.Structured), `"@type":"HowTo"`)
	require.Contains(t, string(codexMeta.Structured), `"@type":"FAQPage"`)

	ocMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/guides/opencode?lang=pt-BR", nil))
	require.False(t, ocMeta.NoIndex)
	require.Equal(t, "https://openmo.dev/guides/opencode?lang=pt-BR", ocMeta.Canonical)
	require.Contains(t, ocMeta.BodyHTML, `opencode.json`)

	// Unknown guide -> 404 + noindex
	guideMissing, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/guides/unknown-ide", nil))
	require.Equal(t, http.StatusNotFound, guideMissing.Status)
	require.True(t, guideMissing.NoIndex)

	// 4. Sitemap includes /compare/*, /guides/*, and /pricing/claude-code across locales.
	w := httptest.NewRecorder()
	seo.Sitemap(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, w.Code)
	sitemap := w.Body.String()
	require.Contains(t, sitemap, `<loc>https://openmo.dev/compare/openrouter</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/compare/openrouter?lang=pt-BR</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/pricing/claude-code</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/guides/codex</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/guides/opencode</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/guides/cline</loc>`)
	require.Contains(t, sitemap, `<loc>https://openmo.dev/guides/roo-code</loc>`)

	// 5. llms.txt exposes compare, guide, and claude-code hubs.
	lw := httptest.NewRecorder()
	seo.LLMsTxt(lw, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Equal(t, http.StatusOK, lw.Code)
	llms := lw.Body.String()
	require.Contains(t, llms, "https://openmo.dev/compare/openrouter")
	require.Contains(t, llms, "https://openmo.dev/guides/codex")
	require.Contains(t, llms, "https://openmo.dev/guides/opencode")
	require.Contains(t, llms, "https://openmo.dev/pricing/claude-code")

	// 6. EU/GDPR ZDR comparison content is present on /compare/openrouter & Vietnamese detection works.
	require.Contains(t, compMeta.BodyHTML, "EU / GDPR")
	require.True(t, seoHasVietnameseChars("API DeepSeek Giá Rẻ (2026): Giảm Đến 80%"))
	require.False(t, seoHasVietnameseChars("DeepSeek API Pricing Guide (2026)"))
}
