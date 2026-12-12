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

type providerPricingTestCatalog struct {
	entries []PublicModelCatalogEntry
}

func (c *providerPricingTestCatalog) PublicCatalog(context.Context) ([]PublicModelCatalogEntry, error) {
	return c.entries, nil
}

func TestPublicSEOProviderPricingHub(t *testing.T) {
	settings := PublicSEOSettings{
		SiteName:     "OpenMo",
		FrontendURL:  "https://openmo.dev",
		MarketPublic: true,
	}
	catalog := &providerPricingTestCatalog{
		entries: []PublicModelCatalogEntry{
			{
				Name:            "deepseek-v4-pro",
				Platform:        "deepseek",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.00000066),
				InputPrice:      floatPtr(0.000000264),
				BaseOutputPrice: floatPtr(0.00000198),
				OutputPrice:     floatPtr(0.000000792),
				CacheReadPrice:  floatPtr(0.0000000088),
			},
			{
				Name:            "deepseek-v4-1-flash-1017",
				Platform:        "deepseek",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.00000015),
				InputPrice:      floatPtr(0.00000003),
				BaseOutputPrice: floatPtr(0.0000006),
				OutputPrice:     floatPtr(0.00000012),
			},
			{
				Name:            "claude-sonnet-5-5",
				Platform:        "anthropic",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.000002),
				InputPrice:      floatPtr(0.0000006),
				BaseOutputPrice: floatPtr(0.00001),
				OutputPrice:     floatPtr(0.000003),
			},
			{
				Name:            "glm-5.3",
				Platform:        "zhipu",
				BillingMode:     "token",
				BaseInputPrice:  floatPtr(0.0000014),
				InputPrice:      floatPtr(0.00000056),
				BaseOutputPrice: floatPtr(0.0000044),
				OutputPrice:     floatPtr(0.00000176),
			},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", nil, nil).WithModels(catalog)

	// 1. Canonical DeepSeek hub renders 200, 9-locale hreflang, CollectionPage + ItemList + BreadcrumbList, and model links.
	meta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/pricing/deepseek", nil))
	require.True(t, ok)
	require.False(t, meta.NoIndex)
	require.Equal(t, 0, meta.Status)
	require.Equal(t, "https://openmo.dev/pricing/deepseek", meta.Canonical)
	require.Contains(t, meta.Title, "DeepSeek API Pricing")
	require.Contains(t, meta.Title, "80%")
	require.Len(t, meta.Alternates, len(seoLanguages)+1)
	require.True(t, json.Valid(meta.Structured))
	structured := string(meta.Structured)
	require.Contains(t, structured, `"@type":"CollectionPage"`)
	require.Contains(t, structured, `"@type":"ItemList"`)
	require.Contains(t, structured, `"@type":"BreadcrumbList"`)
	require.Contains(t, structured, `https://openmo.dev/models/deepseek-v4-1-flash-1017`)
	require.Contains(t, meta.BodyHTML, `data-ssr-page="provider-pricing"`)
	require.Contains(t, meta.BodyHTML, `href="/models/deepseek-v4-pro"`)
	require.Contains(t, meta.BodyHTML, `href="/pricing/zhipu"`)

	// 2. Provider aliases normalize canonical URL and localize pt-BR cleanly.
	ptClaude, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/pricing/claude?lang=pt-BR", nil))
	require.False(t, ptClaude.NoIndex)
	require.Equal(t, "https://openmo.dev/pricing/anthropic?lang=pt-BR", ptClaude.Canonical)
	require.Equal(t, "pt-BR", ptClaude.Language)
	require.Contains(t, ptClaude.Title, "Preços da API Anthropic Claude")

	glmAlias, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/pricing/glm", nil))
	require.False(t, glmAlias.NoIndex)
	require.Equal(t, "https://openmo.dev/pricing/zhipu", glmAlias.Canonical)

	// 3. Unknown provider returns 404 + noindex.
	missing, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/pricing/unknown-vendor", nil))
	require.Equal(t, http.StatusNotFound, missing.Status)
	require.True(t, missing.NoIndex)

	// 4. Sitemap includes localized provider pricing hubs with hreflang alternates.
	w := httptest.NewRecorder()
	seo.Sitemap(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, w.Code)
	sitemapBody := w.Body.String()
	require.Contains(t, sitemapBody, `<loc>https://openmo.dev/pricing/deepseek</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://openmo.dev/pricing/deepseek?lang=pt-BR</loc>`)
	require.Contains(t, sitemapBody, `<xhtml:link hreflang="pt-BR" href="https://openmo.dev/pricing/anthropic?lang=pt-BR" rel="alternate"></xhtml:link>`)
	require.Contains(t, sitemapBody, `<loc>https://openmo.dev/pricing/zhipu</loc>`)

	// 5. Model detail page links back to its provider pricing hub.
	modelPage, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/deepseek-v4-pro", nil))
	require.Contains(t, modelPage.BodyHTML, `href="/pricing/deepseek"`)
}
