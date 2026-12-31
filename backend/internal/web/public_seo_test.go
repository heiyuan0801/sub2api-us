package web

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	xhtml "golang.org/x/net/html"
)

type docsIndexFixture struct {
	articles map[string]struct {
		title, desc string
		updatedAt   time.Time
	}
	err error
}

func (d *docsIndexFixture) PublicMetadata(_ context.Context, slug string) (string, string, bool, error) {
	if d.err != nil {
		return "", "", false, d.err
	}
	item, ok := d.articles[slug]
	return item.title, item.desc, ok, nil
}

func (d *docsIndexFixture) PublicSlugs(context.Context) ([]service.DocSlugEntry, error) {
	if d.err != nil {
		return nil, d.err
	}
	entries := make([]service.DocSlugEntry, 0, len(d.articles))
	for slug, item := range d.articles {
		entries = append(entries, service.DocSlugEntry{Slug: slug, UpdatedAt: item.updatedAt})
	}
	return entries, nil
}

type blogIndexFixture struct {
	published    bool
	cover        string
	publishedAt  time.Time
	updatedAt    time.Time
	locale       string
	translations []service.BlogLanguageLink
	err          error
}

func (b *blogIndexFixture) PublicMetadata(_ context.Context, slug string) (*service.BlogPublication, error) {
	if b.err != nil || !b.published || slug != "first-api-call" {
		return nil, b.err
	}
	return &service.BlogPublication{
		BlogSummary: service.BlogSummary{
			BlogFields:  service.BlogFields{Slug: slug, Title: "First API call", Description: "Send your first request."},
			CoverImage:  b.cover,
			Locale:      b.locale,
			PublishedAt: b.publishedAt,
		},
		UpdatedAt:      b.updatedAt,
		OriginalSlug:   slug,
		OriginalLocale: b.locale,
		Translations:   b.translations,
	}, nil
}

func (b *blogIndexFixture) PublicSlugs(context.Context) ([]string, error) {
	if b.err != nil || !b.published {
		return nil, b.err
	}
	return []string{"first-api-call"}, nil
}

func (b *blogIndexFixture) PublicSitemapEntries(context.Context) ([]service.BlogSitemapEntry, error) {
	if b.err != nil || !b.published {
		return nil, b.err
	}
	updated := b.updatedAt
	if updated.IsZero() {
		updated = b.publishedAt
	}
	return []service.BlogSitemapEntry{{
		Slug:           "first-api-call",
		UpdatedAt:      updated,
		OriginalSlug:   "first-api-call",
		OriginalLocale: b.locale,
		Translations:   b.translations,
	}}, nil
}

func TestBlogDiscoveryFollowsPublishedSnapshot(t *testing.T) {
	pubTime := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	modTime := time.Date(2026, 11, 15, 8, 30, 0, 0, time.UTC)
	blog := &blogIndexFixture{
		published:   true,
		publishedAt: pubTime,
		updatedAt:   modTime,
		translations: []service.BlogLanguageLink{
			{Locale: "ja", Slug: "first-api-call-ja"},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{SiteName: "Gateway", FrontendURL: "https://gateway.example"}, nil
	}, "", nil, blog)
	head := func(path string) PageMetadata {
		meta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, path, nil))
		return meta
	}
	sitemap := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		seo.Sitemap(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
		return w
	}
	index := head("/blog?lang=zh")
	require.Equal(t, "博客 · Gateway", index.Title)
	require.Contains(t, string(index.Structured), `"@type":"Blog"`)
	require.Equal(t, "https://gateway.example/blog", index.Canonical)
	require.Equal(t, "https://gateway.example/blog/rss.xml", index.RSSURL)

	post := head("/blog/first-api-call?lang=zh")
	require.Equal(t, "First API call · Gateway", post.Title)
	require.Equal(t, "https://gateway.example/blog/first-api-call", post.Canonical)
	require.Equal(t, "article", post.OpenGraph.Type)
	require.Equal(t, "https://gateway.example/blog-assets/default-cover.webp", post.OpenGraph.Image)
	blog.cover = "/api/v1/blog/images/7106e072-38f4-47a4-b252-786311714199"
	require.Equal(t, "https://gateway.example"+blog.cover, head("/blog/first-api-call").OpenGraph.Image)
	require.Empty(t, post.OpenGraph.Locale)
	require.Contains(t, string(post.Structured), `"@type":"BlogPosting"`)
	require.Contains(t, string(post.Structured), `"headline":"First API call"`)
	require.Contains(t, string(post.Structured), `"datePublished":"2026-11-01T12:00:00Z"`)
	require.Contains(t, string(post.Structured), `"dateModified":"2026-11-15T08:30:00Z"`)
	require.Contains(t, string(post.Structured), `"author":{"@type":"Organization"`)
	require.Contains(t, string(post.Structured), `"publisher":{"@type":"Organization"`)
	require.Contains(t, string(post.Structured), `"mainEntityOfPage":{"@id":"https://gateway.example/blog/first-api-call","@type":"WebPage"}`)
	require.NotContains(t, string(post.Structured), "inLanguage")

	sitemapBody := sitemap().Body.String()
	require.Contains(t, sitemapBody, "<loc>https://gateway.example/blog/first-api-call</loc>")
	require.Contains(t, sitemapBody, "<lastmod>2026-11-15T08:30:00Z</lastmod>")
	require.Contains(t, sitemapBody, `hreflang="ja" href="https://gateway.example/blog/first-api-call-ja"`)

	blog.published = false
	missing := head("/blog/first-api-call")
	require.True(t, missing.NoIndex)
	require.Equal(t, http.StatusNotFound, missing.Status)
	require.Equal(t, http.StatusNotFound, head("/blog/first-api-call?utm_source=post").Status)
	require.Empty(t, missing.Structured)
	require.NotContains(t, sitemap().Body.String(), "first-api-call")
	blog.err = errors.New("temporarily unavailable")
	require.Equal(t, http.StatusServiceUnavailable, head("/blog/first-api-call").Status)
	require.Equal(t, http.StatusServiceUnavailable, sitemap().Code)
}

func TestPublicSEOPageMetadata(t *testing.T) {
	settings := PublicSEOSettings{
		SiteName:          "Example",
		SiteLogo:          "/logo.svg",
		FrontendURL:       "https://gateway.example/api-site/",
		MarketPublic:      true,
		SupportEmail:      "support@gateway.example",
		SupportDiscordURL: "https://discord.gg/gateway",
	}
	loads := 0
	docs := &docsIndexFixture{
		articles: map[string]struct {
			title, desc string
			updatedAt   time.Time
		}{
			"quickstart": {
				title:     "Quickstart",
				desc:      "Connect your client",
				updatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		loads++
		return settings, nil
	}, "", docs, nil)
	allAlternates := len(seoLanguages) + 1 // one alternate per language and x-default
	tests := []struct {
		path, title, canonical, lang string
		noIndex                      bool
		status                       int
		alternateCount               int
	}{
		{"/home", "Unified AI API Gateway — Claude, GPT-6 & DeepSeek · Example", "/home", "en", false, 0, allAlternates},
		{"/home?lang=zh-TW", "統一 AI API 閘道 — Claude、GPT、Gemini 介面 · Example", "/home?lang=zh-TW", "zh-Hant", false, 0, allAlternates},
		{"/model-plaza?lang=en", "Unified AI API Pricing & Cheap LLM Comparison · Example", "/model-plaza", "en", false, 0, allAlternates},
		{"/model-market?lang=ja", "AIモデル料金比較・API価格 · Example", "/model-plaza?lang=ja", "ja", false, 0, allAlternates},
		{"/model-plaza?lang=de", "KI-Modellpreise & API-Preisvergleich · Example", "/model-plaza?lang=de", "de", false, 0, allAlternates},
		{"/quickstart", "Quickstart Guide — Claude Code, Cursor & Codex CLI · Example", "/quickstart", "en", false, 0, allAlternates},
		{"/quickstart?lang=ja", "クイックスタート — Claude Code・Cursor・Codex CLI対応 · Example", "/quickstart?lang=ja", "ja", false, 0, allAlternates},
		{"/status", "Service Status · Example", "/status", "en", false, 0, allAlternates},
		{"/support?lang=de", "Support & Hilfe-Center · Example", "/support?lang=de", "de", false, 0, allAlternates},
		{"/terms", "Customer Terms & Agreements · Example", "/terms", "en", false, 0, allAlternates},
		{"/privacy", "ZDR LLM Privacy Policy — Zero Data Retention AI API · Example", "/privacy", "en", false, 0, allAlternates},
		{"/refund-policy", "Refund Policy · Example", "/refund-policy", "en", false, 0, allAlternates},
		{"/legal/tokushoho", "Specified Commercial Transactions Act Disclosure · Example", "/legal/tokushoho", "en", false, 0, allAlternates},
		{"/legal/tokushoho?lang=ja", "特定商取引法に基づく表記 · Example", "/legal/tokushoho?lang=ja", "ja", false, 0, allAlternates},
		{"/docs?lang=ko", "API 문서 · Example", "/docs?lang=ko", "ko", false, 0, allAlternates},
		{"/docs/quickstart", "Quickstart · Example", "/docs/quickstart", "en", false, 0, 0},
		{path: "/model-plaza?embedded=1", noIndex: true},
		{path: "/model-plaza?search=deepseek&lang=zh", noIndex: true},
		{path: "/model-plaza?lang=it", noIndex: true},
		{path: "/model-plaza?lang=zh&lang=ko", noIndex: true},
		{path: "/privacy?embedded=1", noIndex: true},
		{path: "/docs/private-draft", noIndex: true, status: http.StatusNotFound},
		{path: "/docs/private-draft?utm_source=test", noIndex: true, status: http.StatusNotFound},
		{path: "/docs/batch-image", noIndex: true, status: 0},
		{path: "/admin/users", noIndex: true, status: 0},
		{path: "/login", noIndex: true, status: 0},
		{path: "/en/model-plaza", noIndex: true, status: http.StatusNotFound},
		{path: "/ja/legal/tokushoho", noIndex: true, status: http.StatusNotFound},
		{path: "/nonexistent-xyz", noIndex: true, status: http.StatusNotFound},
		{path: "/nonexistent-xyz?utm_source=ad", noIndex: true, status: http.StatusNotFound},
		{path: "/legal/custom-dpa", noIndex: true, status: 0},
		{path: "/legal/a/b", noIndex: true, status: http.StatusNotFound},
		{path: "/teams/invite/tok123", noIndex: true, status: 0},
		{path: "/custom/promo-1", noIndex: true, status: 0},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "http://untrusted.example"+test.path, nil)
			request.Header.Set("X-Forwarded-Host", "spoofed.example")
			request.Header.Set("X-Forwarded-Proto", "http")
			meta, found := seo.PageMetadata(request)
			require.True(t, found)
			require.Equal(t, test.noIndex, meta.NoIndex)
			require.Equal(t, test.status, meta.Status)
			require.Equal(t, "https://gateway.example/api-site", meta.SiteURL)
			require.Equal(t, test.title, meta.Title)
			require.Len(t, meta.Alternates, test.alternateCount)
			if test.noIndex {
				require.Empty(t, meta.Canonical)
				require.Nil(t, meta.OpenGraph)
				require.Empty(t, meta.Structured)
				require.Empty(t, meta.RSSURL)
				return
			}
			require.Equal(t, test.lang, meta.Language)
			require.Equal(t, "https://gateway.example/api-site"+test.canonical, meta.Canonical)
			require.Equal(t, "https://gateway.example/api-site/blog/rss.xml", meta.RSSURL)
			// .svg logo falls back to 1200x630 raster default OG image
			require.Equal(t, "https://gateway.example/og-default.png", meta.OpenGraph.Image)
			require.Equal(t, 1200, meta.OpenGraph.ImageWidth)
			require.Equal(t, 630, meta.OpenGraph.ImageHeight)
			require.True(t, meta.OpenGraph.LargeImage)
			require.True(t, json.Valid(meta.Structured))
			require.NotContains(t, string(meta.Structured), "AggregateRating")
			require.NotContains(t, string(meta.Structured), "spoofed.example")
			if test.alternateCount > 0 {
				require.Equal(t, "x-default", meta.Alternates[len(meta.Alternates)-1].Lang)
			}
		})
	}
	require.Equal(t, 1, loads)

	// Verify rich JSON-LD on /home: Organization, SoftwareApplication, FAQPage
	homeMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	structured := string(homeMeta.Structured)
	require.Contains(t, structured, `"@type":"Organization"`)
	require.Contains(t, structured, `"support@gateway.example"`)
	require.Contains(t, structured, `"contactType":"customer support"`)
	require.Contains(t, structured, `"sameAs":["https://discord.gg/gateway"]`)
	require.Contains(t, structured, `"@type":"SoftwareApplication"`)
	require.Contains(t, structured, `"applicationCategory":"DeveloperApplication"`)
	require.Contains(t, structured, `"@type":"FAQPage"`)
	require.Contains(t, structured, `"How do I send my first request?"`)

	// Verify raster PNG site_logo is preserved instead of falling back to og-default.png,
	// while data: URI falls back to og-default.png.
	settings.SiteLogo = "https://cdn.example/brand.png"
	seo.Invalidate()
	pngMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Equal(t, "https://cdn.example/brand.png", pngMeta.OpenGraph.Image)
	require.Equal(t, 0, pngMeta.OpenGraph.ImageWidth)

	settings.SiteLogo = "data:image/png;base64,iVBORw0KGgo="
	seo.Invalidate()
	dataMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Equal(t, "https://gateway.example/og-default.png", dataMeta.OpenGraph.Image)
	require.Equal(t, 1200, dataMeta.OpenGraph.ImageWidth)
	require.Equal(t, 630, dataMeta.OpenGraph.ImageHeight)

	// Docs DB error returns 503
	docs.err = errors.New("docs db offline")
	errDoc, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/quickstart", nil))
	require.True(t, errDoc.NoIndex)
	require.Equal(t, http.StatusServiceUnavailable, errDoc.Status)
	docs.err = nil

	settings.MarketPublic = false
	seo.Invalidate()
	meta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/model-plaza", nil))
	require.True(t, meta.NoIndex)
	require.Equal(t, 0, meta.Status)

	settings.CustomHome, settings.SiteSubtitle = true, "Custom home summary"
	seo.Invalidate()
	customHome, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home?lang=zh", nil))
	require.False(t, customHome.NoIndex)
	require.Equal(t, "Example", customHome.Title)
	require.Equal(t, "Custom home summary", customHome.Description)
	require.Equal(t, "https://gateway.example/api-site/home", customHome.Canonical)
	require.Empty(t, customHome.Alternates)
	require.Empty(t, customHome.OpenGraph.Locale)
	require.NotContains(t, string(customHome.Structured), `"@type":"FAQPage"`)

	settings.BackendMode = true
	seo.Invalidate()
	home, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.True(t, home.NoIndex)
	require.Empty(t, home.Title)
}

func TestPublicSEOKnownSPARoutesReturn200(t *testing.T) {
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{SiteName: "Example", FrontendURL: "https://gateway.example", MarketPublic: true}, nil
	}, "", nil, nil)

	spaRoutes := []string{
		"/setup", "/signin", "/signup", "/models", "/model-market", "/home",
		"/docs", "/blog", "/quickstart", "/status", "/support", "/terms", "/privacy",
		"/refund-policy", "/login", "/register", "/email-verify",
		"/auth/callback", "/auth/oauth/callback", "/auth/linuxdo/callback",
		"/auth/wechat/callback", "/auth/wechat/payment/callback",
		"/auth/dingtalk/callback", "/auth/dingtalk/email-completion", "/auth/oidc/callback",
		"/forgot-password", "/reset-password", "/key-usage",
		"/legal/tokushoho", "/legal/custom-policy", "/model-plaza",
		"/dashboard", "/notifications", "/tickets", "/keys", "/playground",
		"/teams", "/teams/invite/token-abc", "/batch-image", "/docs/batch-image",
		"/usage", "/reward-activities", "/redeem", "/affiliate", "/available-channels",
		"/settings/mcp", "/oauth/mcp/authorize", "/profile", "/subscriptions",
		"/purchase", "/orders", "/payment/qrcode", "/payment/result",
		"/payment/stripe", "/payment/airwallex", "/payment/stripe-popup",
		"/custom/42", "/monitor",
		"/admin", "/admin/dashboard", "/admin/cluster", "/admin/ops", "/admin/audit-logs",
		"/admin/users", "/admin/registration-sources", "/admin/groups",
		"/admin/channels", "/admin/channels/pricing", "/admin/channels/monitor",
		"/admin/subscriptions", "/admin/accounts", "/admin/plugins", "/admin/announcements",
		"/admin/tickets", "/admin/proxies", "/admin/redeem", "/admin/promo-codes",
		"/admin/docs", "/admin/blog", "/admin/reward-activities", "/admin/settings",
		"/admin/risk-control", "/admin/prompt-audit", "/admin/usage",
		"/admin/affiliates", "/admin/affiliates/invites", "/admin/affiliates/rebates",
		"/admin/affiliates/transfers", "/admin/orders/dashboard", "/admin/orders",
		"/admin/orders/disputes", "/admin/orders/plans", "/admin/orders/plans/prices",
	}
	for _, route := range spaRoutes {
		meta, found := seo.PageMetadata(httptest.NewRequest(http.MethodGet, route, nil))
		require.True(t, found, route)
		require.Equal(t, 0, meta.Status, "SPA route should return HTTP 200: %s", route)
	}
}

func TestPublicSEODiscovery(t *testing.T) {
	settings := PublicSEOSettings{FrontendURL: "https://gateway.example"}
	var settingErr error
	docTime := time.Date(2026, 12, 5, 14, 30, 0, 0, time.UTC)
	docs := &docsIndexFixture{
		articles: map[string]struct {
			title, desc string
			updatedAt   time.Time
		}{
			"getting-started": {title: "Getting Started", desc: "Start here", updatedAt: docTime},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, settingErr
	}, "", docs, nil)

	// Base localized static paths: /home + 10 portal pages (including /plans, /download, and /partners) + compare hubs + tool guides + /docs.
	portalCount := 10 + len(seoCompareCompetitors) + len(seoToolGuides)
	const docsArticleCount = 1 // /docs/getting-started (single-locale)

	readSitemap := func(want int) string {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "https://untrusted.example/sitemap.xml", nil)
		request.Header.Set("X-Forwarded-Host", "spoofed.example")
		w := httptest.NewRecorder()
		seo.Sitemap(w, request)
		require.Equal(t, "application/xml; charset=utf-8", w.Header().Get("Content-Type"))
		result := struct {
			Name    xml.Name          `xml:"urlset"`
			Entries []seoSitemapEntry `xml:"url"`
		}{}
		require.NoError(t, xml.Unmarshal(w.Body.Bytes(), &result))
		require.Len(t, result.Entries, want)
		require.NotContains(t, w.Body.String(), "spoofed.example")
		require.NotContains(t, w.Body.String(), "embedded")
		if want != 0 {
			require.Contains(t, w.Body.String(), `xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"`)
			require.Contains(t, w.Body.String(), `xmlns:xhtml="http://www.w3.org/1999/xhtml"`)
			if settings.CustomHome {
				require.NotContains(t, w.Body.String(), "/home?lang=")
			} else {
				require.Contains(t, w.Body.String(), `<xhtml:link hreflang="zh-Hans" href="https://gateway.example/home?lang=zh" rel="alternate"></xhtml:link>`)
			}
			require.Equal(t, "https://gateway.example/home", result.Entries[0].URL)
			for _, portalPath := range []string{"/plans", "/quickstart", "/download", "/status", "/support", "/partners", "/terms", "/privacy", "/refund-policy", "/legal/tokushoho"} {
				require.Contains(t, w.Body.String(), "<loc>https://gateway.example"+portalPath+"</loc>")
				require.Contains(t, w.Body.String(), `<xhtml:link hreflang="ja" href="https://gateway.example`+portalPath+`?lang=ja" rel="alternate"></xhtml:link>`)
			}
			require.Contains(t, w.Body.String(), "<loc>https://gateway.example/docs</loc>")
			require.Contains(t, w.Body.String(), `<xhtml:link hreflang="ja" href="https://gateway.example/docs?lang=ja" rel="alternate"></xhtml:link>`)
			require.Contains(t, w.Body.String(), "<loc>https://gateway.example/docs/getting-started</loc>")
			require.Contains(t, w.Body.String(), "<lastmod>2026-12-05T14:30:00Z</lastmod>")
			// Docs only have a single published body: sitemap MUST NOT emit fake multi-language hreflang alternates.
			require.NotContains(t, w.Body.String(), `/docs/getting-started?lang=`)
		}
		return w.Body.String()
	}
	readRobots := func(wantSitemap bool) {
		t.Helper()
		w := httptest.NewRecorder()
		seo.Robots(w, httptest.NewRequest(http.MethodGet, "https://untrusted.example/robots.txt", nil))
		require.Equal(t, "text/plain; charset=utf-8", w.Header().Get("Content-Type"))
		require.Contains(t, w.Body.String(), "User-agent: *\nAllow: /\n")
		require.NotContains(t, w.Body.String(), "Disallow:")
		if wantSitemap {
			require.Contains(t, w.Body.String(), "Sitemap: https://gateway.example/sitemap.xml\n")
		} else {
			require.NotContains(t, w.Body.String(), "Sitemap:")
		}
	}
	readSitemap((2+portalCount)*len(seoLanguages) + docsArticleCount)
	readRobots(true)
	settings.MarketPublic = true
	seo.Invalidate()
	readSitemap((3+portalCount)*len(seoLanguages) + docsArticleCount)
	settings.CustomHome = true
	seo.Invalidate()
	readSitemap(1 + (2+portalCount)*len(seoLanguages) + docsArticleCount)
	settings.CustomHome = false
	settings.BackendMode = true
	seo.Invalidate()
	readSitemap(0)
	readRobots(false)

	settings.BackendMode = false
	seo.Invalidate()
	docs.err = errors.New("docs unavailable")
	w := httptest.NewRecorder()
	seo.Sitemap(w, httptest.NewRequest(http.MethodGet, "https://untrusted.example/sitemap.xml", nil))
	require.Equal(t, http.StatusServiceUnavailable, w.Code)
	docs.err = nil

	settings.FrontendURL = "https://gateway.example?unsafe=x"
	seo.Invalidate()
	readSitemap(0)
	readRobots(false)
	meta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "https://untrusted.example/home", nil))
	require.False(t, meta.NoIndex)
	require.Empty(t, meta.SiteURL)
	require.Empty(t, meta.Canonical)

	settingErr = errors.New("temporary database error")
	seo.Invalidate()
	readSitemap(0)
	readRobots(false)
	failed, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home?lang=zh", nil))
	require.True(t, failed.NoIndex)
}

type modelCatalogFixture struct {
	models []PublicModelCatalogEntry
	err    error
}

func (m *modelCatalogFixture) PublicCatalog(context.Context) ([]PublicModelCatalogEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.models, nil
}

type richDocsFixture struct {
	*docsIndexFixture
	markdown map[string]string
}

func (r *richDocsFixture) PublicPublication(_ context.Context, slug string) (*service.DocPublication, error) {
	if r.err != nil {
		return nil, r.err
	}
	item, ok := r.articles[slug]
	if !ok {
		return nil, nil
	}
	return &service.DocPublication{
		DocSummary: service.DocSummary{
			Slug:        slug,
			Title:       item.title,
			Description: item.desc,
			Visibility:  "public",
		},
		Markdown:    r.markdown[slug],
		PublishedAt: item.updatedAt,
	}, nil
}

func (r *richDocsFixture) PublicNavigation(context.Context) (*service.DocNavigation, error) {
	if r.err != nil {
		return nil, r.err
	}
	articles := make([]service.DocSummary, 0, len(r.articles))
	for slug, item := range r.articles {
		articles = append(articles, service.DocSummary{
			Slug:        slug,
			Title:       item.title,
			Description: item.desc,
			Visibility:  "public",
		})
	}
	return &service.DocNavigation{Articles: articles}, nil
}

type richBlogFixture struct {
	*blogIndexFixture
	markdown string
	title    string
}

func (r *richBlogFixture) PublicPublication(ctx context.Context, slug string) (*service.BlogPublication, error) {
	post, err := r.PublicMetadata(ctx, slug)
	if err != nil || post == nil {
		return nil, err
	}
	if r.title != "" {
		post.Title = r.title
	}
	post.Markdown = r.markdown
	return post, nil
}

func (r *richBlogFixture) PublicSummaries(_ context.Context, _ int) ([]service.BlogSummary, error) {
	if r.err != nil || !r.published {
		return nil, r.err
	}
	title := r.title
	if title == "" {
		title = "First API call"
	}
	return []service.BlogSummary{{
		CoverImage:  r.cover,
		Locale:      r.locale,
		BlogFields:  service.BlogFields{Slug: "first-api-call", Title: title, Description: "Send your first request."},
		PublishedAt: r.publishedAt,
	}}, nil
}

func floatPtr(v float64) *float64 { return &v }

func TestPublicSEOModelDetailPagesAndSitemap(t *testing.T) {
	settings := PublicSEOSettings{
		SiteName:     "Example",
		FrontendURL:  "https://gateway.example",
		MarketPublic: true,
	}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{
			{
				Name:            "claude-sonnet-4-5",
				Platform:        "anthropic",
				BillingMode:     string(service.BillingModeToken),
				BaseInputPrice:  floatPtr(0.000003),
				InputPrice:      floatPtr(0.0000015),
				BaseOutputPrice: floatPtr(0.000015),
				OutputPrice:     floatPtr(0.0000075),
				CacheReadPrice:  floatPtr(0.00000015),
				Offers: []PublicModelOffer{
					{
						GroupName:      "Standard Anthropic",
						RateMultiplier: 0.5,
						BillingMode:    string(service.BillingModeToken),
						InputPrice:     floatPtr(0.0000015),
						OutputPrice:    floatPtr(0.0000075),
						CacheReadPrice: floatPtr(0.00000015),
					},
				},
			},
			{
				Name:            "openai/gpt-5.4",
				Platform:        "openai",
				BillingMode:     string(service.BillingModeToken),
				BaseInputPrice:  floatPtr(0.0000025),
				InputPrice:      floatPtr(0.0000025),
				BaseOutputPrice: floatPtr(0.00001),
				OutputPrice:     floatPtr(0.00001),
			},
			{
				Name:            "qwen/qwen3:free",
				Platform:        "qwen",
				BillingMode:     string(service.BillingModeToken),
				BaseInputPrice:  floatPtr(0.000001),
				InputPrice:      floatPtr(0.0000006),
				BaseOutputPrice: floatPtr(0.000002),
				OutputPrice:     floatPtr(0.0000012),
			},
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", nil, nil).WithModels(catalog)

	// 1. Exact match with savings
	meta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil))
	require.True(t, ok)
	require.False(t, meta.NoIndex)
	require.Equal(t, 0, meta.Status)
	require.Equal(t, "claude-sonnet-4-5 API Pricing — Save 50% vs Official · Example", meta.Title)
	require.Equal(t, "https://gateway.example/models/claude-sonnet-4-5", meta.Canonical)
	require.Len(t, meta.Alternates, len(seoLanguages)+1)
	require.Equal(t, "website", meta.OpenGraph.Type)
	require.True(t, json.Valid(meta.Structured))
	structured := string(meta.Structured)
	require.Contains(t, structured, `"@type":"Product"`)
	require.Contains(t, structured, `"@id":"https://gateway.example/models/claude-sonnet-4-5#product"`)
	require.Contains(t, structured, `"image":"https://gateway.example/og-default.png"`)
	require.Contains(t, structured, `"@type":"Offer"`)
	require.Contains(t, structured, `"priceCurrency":"USD"`)
	require.Contains(t, structured, `"price":"1.50"`)
	require.Contains(t, structured, `"availability":"https://schema.org/InStock"`)
	require.Contains(t, structured, `"@type":"MerchantReturnPolicy"`)
	require.Contains(t, structured, `"returnPolicyCategory":"https://schema.org/MerchantReturnNotPermitted"`)
	require.Contains(t, structured, `"merchantReturnLink":"https://gateway.example/refund-policy"`)
	require.Contains(t, structured, `"@type":"OfferShippingDetails"`)
	require.Contains(t, structured, `"@type":"ShippingDeliveryTime"`)
	require.Contains(t, structured, `"unitText":"1M tokens"`)
	require.Contains(t, meta.BodyHTML, `<main data-ssr-seo="true" data-ssr-shell="model-detail">`)
	require.Contains(t, meta.BodyHTML, `<h1>claude-sonnet-4-5 API Pricing &amp; Gateway</h1>`)
	require.Contains(t, meta.BodyHTML, `Save 50% vs Official`)
	require.Contains(t, meta.BodyHTML, `Standard Anthropic`)
	require.Contains(t, meta.BodyHTML, `ANTHROPIC_BASE_URL=https://gateway.example`)

	// 2. Case-insensitive fallback normalizes canonical to exact catalog model name
	ciMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/CLAUDE-SONNET-4-5?lang=ja", nil))
	require.False(t, ciMeta.NoIndex)
	require.Equal(t, "https://gateway.example/models/claude-sonnet-4-5?lang=ja", ciMeta.Canonical)
	require.Equal(t, "ja", ciMeta.Language)

	// 3. URL-encoded slash and colon model IDs
	slashMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/openai%2Fgpt-5.4", nil))
	require.False(t, slashMeta.NoIndex)
	require.Equal(t, "openai/gpt-5.4 API Pricing · Example", slashMeta.Title)
	require.Equal(t, "https://gateway.example/models/openai%2Fgpt-5.4", slashMeta.Canonical)

	colonMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/qwen%2Fqwen3%3Afree", nil))
	require.False(t, colonMeta.NoIndex)
	require.Equal(t, "qwen/qwen3:free API Pricing — Save 40% vs Official · Example", colonMeta.Title)
	require.Equal(t, "https://gateway.example/models/qwen%2Fqwen3%3Afree", colonMeta.Canonical)

	// 4. Unknown model returns real HTTP 404 + NoIndex + empty BodyHTML
	for _, missingPath := range []string{"/models/does-not-exist", "/models/does-not-exist?utm_source=google"} {
		missing, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, missingPath, nil))
		require.True(t, missing.NoIndex, missingPath)
		require.Equal(t, http.StatusNotFound, missing.Status, missingPath)
		require.Empty(t, missing.BodyHTML, missingPath)
		require.Empty(t, missing.Structured, missingPath)
	}

	// 5. Sitemap includes all public models with 9-locale alternates
	w := httptest.NewRecorder()
	seo.Sitemap(w, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, w.Code)
	sitemapBody := w.Body.String()
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/models/claude-sonnet-4-5</loc>`)
	require.Contains(t, sitemapBody, `<xhtml:link hreflang="zh-Hans" href="https://gateway.example/models/claude-sonnet-4-5?lang=zh" rel="alternate"></xhtml:link>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/models/openai%2Fgpt-5.4</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/models/qwen%2Fqwen3%3Afree</loc>`)

	// 6. Privacy guard: model_plaza_require_auth (MarketPublic = false) hides all models everywhere
	settings.MarketPublic = false
	seo.Invalidate()

	hiddenModel, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil))
	require.True(t, hiddenModel.NoIndex)
	require.Equal(t, http.StatusNotFound, hiddenModel.Status)
	require.Empty(t, hiddenModel.BodyHTML)

	homePrivate, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.False(t, homePrivate.NoIndex)
	require.NotContains(t, homePrivate.BodyHTML, "claude-sonnet-4-5")
	require.NotContains(t, homePrivate.BodyHTML, `href="/model-plaza"`)

	wPrivate := httptest.NewRecorder()
	seo.Sitemap(wPrivate, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.NotContains(t, wPrivate.Body.String(), "claude-sonnet-4-5")
	require.NotContains(t, wPrivate.Body.String(), "/models/")
	require.NotContains(t, wPrivate.Body.String(), "/model-plaza")

	// 7. Catalog error returns 503 on /models/:modelId and /sitemap.xml
	settings.MarketPublic = true
	catalog.err = errors.New("catalog unavailable")
	seo.Invalidate()
	errModel, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil))
	require.True(t, errModel.NoIndex)
	require.Equal(t, http.StatusServiceUnavailable, errModel.Status)

	wErr := httptest.NewRecorder()
	seo.Sitemap(wErr, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusServiceUnavailable, wErr.Code)
}

func TestPublicSEOSSRBodyAndXSSSafety(t *testing.T) {
	pubTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"safe-guide": {
					title:     `Guide <script>alert("doc-title")</script>`,
					desc:      `Safe doc <img src=x onerror=alert(1)>`,
					updatedAt: pubTime,
				},
			},
		},
		markdown: map[string]string{
			"safe-guide": "## Overview\n\nSafe paragraph with **bold**.\n\n<script>alert('xss')</script>\n\n<img src=x onerror=alert(1)>\n\n[evil](javascript:alert(1))",
		},
	}
	blog := &richBlogFixture{
		blogIndexFixture: &blogIndexFixture{
			published:   true,
			publishedAt: pubTime,
			updatedAt:   pubTime.Add(24 * time.Hour),
		},
		title:    `Release <svg onload=alert(1)>`,
		markdown: "### Highlights\n\nWelcome!\n\n<script>alert('blog-xss')</script>\n\n<iframe src=\"https://evil.example\"></iframe>\n\n[click](javascript:alert(2))",
	}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            `claude-sonnet-4-5`,
			Platform:        `anthropic`,
			BillingMode:     string(service.BillingModeToken),
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
			Offers: []PublicModelOffer{{
				GroupName:      `<img src=x onerror=alert(1)>`,
				RateMultiplier: 0.5,
				InputPrice:     floatPtr(0.0000015),
				OutputPrice:    floatPtr(0.0000075),
			}},
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     `Brand <script>alert(1)</script>`,
			FrontendURL:  "https://gateway.example",
			MarketPublic: true,
			SupportEmail: "help@gateway.example",
		}, nil
	}, "", docs, blog).WithModels(catalog)

	assertNoXSS := func(t *testing.T, body string) {
		t.Helper()
		require.NotContains(t, body, "<script")
		require.NotContains(t, body, "<iframe")
		require.NotContains(t, body, "<svg")
		require.NotContains(t, body, "javascript:")
		require.NotContains(t, body, `<img src=x`)

		doc, err := xhtml.Parse(strings.NewReader(body))
		require.NoError(t, err)
		var walk func(*xhtml.Node)
		walk = func(n *xhtml.Node) {
			if n.Type == xhtml.ElementNode {
				tag := strings.ToLower(n.Data)
				require.NotContains(t, []string{"script", "iframe", "svg", "object", "embed", "style"}, tag)
				for _, attr := range n.Attr {
					key := strings.ToLower(attr.Key)
					require.False(t, strings.HasPrefix(key, "on"), "unexpected event handler attribute %q", attr.Key)
					val := strings.ToLower(strings.TrimSpace(attr.Val))
					require.False(t, strings.HasPrefix(val, "javascript:"), "unexpected javascript: URL in %q", attr.Key)
					if tag == "img" && key == "src" {
						require.Equal(t, seoBlogCoverPath(attr.Val), attr.Val, "only sanitized blog cover images may appear in SSR body")
					}
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c)
			}
		}
		walk(doc)
	}

	// Home page body: h1, models table, 4 FAQs, nav links, escaped SiteName
	home, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Contains(t, home.BodyHTML, `<main data-ssr-seo="true">`)
	require.Contains(t, home.BodyHTML, `<h1>`)
	require.Contains(t, home.BodyHTML, `href="/models/claude-sonnet-4-5"`)
	require.Contains(t, home.BodyHTML, `Save 50%`)
	require.Contains(t, home.BodyHTML, `How do I send my first request?`)
	require.Contains(t, home.BodyHTML, `href="/privacy"`)
	require.Contains(t, home.BodyHTML, `href="/legal/tokushoho"`)
	assertNoXSS(t, home.BodyHTML)

	// Quickstart lists all 6 coding tools
	qs, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/quickstart", nil))
	for _, tool := range []string{"Claude Code", "Codex CLI", "Cursor", "Cline / Roo Code", "OpenCode", "OpenAI &amp; Anthropic SDKs"} {
		require.Contains(t, qs.BodyHTML, tool)
	}
	assertNoXSS(t, qs.BodyHTML)

	// Model detail escapes malicious group name and uses model-detail shell
	modelPage, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil))
	require.Contains(t, modelPage.BodyHTML, `data-ssr-shell="model-detail"`)
	require.Contains(t, modelPage.BodyHTML, `&lt;img src=x onerror=alert(1)&gt;`)
	assertNoXSS(t, modelPage.BodyHTML)

	// Docs detail renders safe goldmark HTML in docs-detail shell and strips raw HTML & javascript: links
	docPage, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/safe-guide", nil))
	require.Contains(t, docPage.BodyHTML, `data-ssr-shell="docs-detail"`)
	require.Contains(t, docPage.BodyHTML, `<article>`)
	require.Contains(t, docPage.BodyHTML, `<h2>Overview</h2>`)
	require.Contains(t, docPage.BodyHTML, `<strong>bold</strong>`)
	require.Contains(t, docPage.BodyHTML, `href="/docs"`)
	assertNoXSS(t, docPage.BodyHTML)

	// Blog detail renders safe goldmark HTML in blog-post shell with eager cover image & strips raw HTML
	blogPage, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/blog/first-api-call", nil))
	require.Contains(t, blogPage.BodyHTML, `data-ssr-shell="blog-post"`)
	require.Contains(t, blogPage.BodyHTML, `data-ssr-preload-image="/blog-assets/default-cover.webp"`)
	require.Contains(t, blogPage.BodyHTML, `fetchpriority="high"`)
	require.Contains(t, blogPage.BodyHTML, `<article>`)
	require.Contains(t, blogPage.BodyHTML, `<h3>Highlights</h3>`)
	require.Contains(t, blogPage.BodyHTML, `2026-12-01`)
	require.Contains(t, blogPage.BodyHTML, `href="/blog"`)
	assertNoXSS(t, blogPage.BodyHTML)

	// Blog index & Docs index list crawlable links with escaped titles in visible shells
	blogIdx, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/blog", nil))
	require.Contains(t, blogIdx.BodyHTML, `data-ssr-shell="blog"`)
	require.Contains(t, blogIdx.BodyHTML, `data-ssr-preload-image="/blog-assets/default-cover.webp"`)
	require.Contains(t, blogIdx.BodyHTML, `href="/blog/first-api-call"`)
	assertNoXSS(t, blogIdx.BodyHTML)

	docsIdx, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs", nil))
	require.Contains(t, docsIdx.BodyHTML, `data-ssr-shell="docs"`)
	require.Contains(t, docsIdx.BodyHTML, `href="/docs/safe-guide"`)
	assertNoXSS(t, docsIdx.BodyHTML)

	// Model Plaza uses immediately visible app shell + semantic pricing table
	plazaMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/model-plaza", nil))
	require.False(t, plazaMeta.NoIndex)
	require.Contains(t, plazaMeta.BodyHTML, `<main data-ssr-seo="true" data-ssr-shell="model-plaza">`)
	require.Contains(t, plazaMeta.BodyHTML, `<h1>Model Market</h1>`)
	require.Contains(t, plazaMeta.BodyHTML, `<p>Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.</p>`)
	require.Contains(t, plazaMeta.BodyHTML, `href="/models/claude-sonnet-4-5"`)
	assertNoXSS(t, plazaMeta.BodyHTML)

	// Portal pages keep default SSR semantic wrapper
	for _, p := range []string{"/status", "/support", "/partners", "/terms", "/privacy", "/refund-policy", "/legal/tokushoho"} {
		meta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, p, nil))
		require.False(t, meta.NoIndex, p)
		require.Contains(t, meta.BodyHTML, `<main data-ssr-seo="true">`, p)
		require.Contains(t, meta.BodyHTML, `<h1>`, p)
		if p == "/terms" {
			require.Contains(t, meta.BodyHTML, "Product Usage Rules")
			require.Contains(t, meta.BodyHTML, "Zero Data Retention")
			require.Contains(t, meta.BodyHTML, "Limitation of Liability")
			require.Contains(t, meta.BodyHTML, "User Breach")
		}
		assertNoXSS(t, meta.BodyHTML)
	}
}

func TestPublicSEOLLMsTxt(t *testing.T) {
	settings := PublicSEOSettings{
		SiteName:     "Sub2API US",
		FrontendURL:  "https://api.sub2api.us",
		MarketPublic: true,
	}
	docs := &docsIndexFixture{
		articles: map[string]struct {
			title, desc string
			updatedAt   time.Time
		}{
			"getting-started": {title: "Getting Started", desc: "Connect quickly"},
		},
	}
	blog := &blogIndexFixture{published: true}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "claude-sonnet-4-5",
			Platform:        "anthropic",
			BillingMode:     string(service.BillingModeToken),
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", docs, blog).WithModels(catalog)

	// Full public response
	w := httptest.NewRecorder()
	seo.LLMsTxt(w, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "text/plain; charset=utf-8", w.Header().Get("Content-Type"))
	require.Equal(t, "public, max-age=300", w.Header().Get("Cache-Control"))
	body := w.Body.String()
	require.Contains(t, body, "# Sub2API US")
	require.Contains(t, body, "## Key Pages")
	require.Contains(t, body, "https://api.sub2api.us/llms-full.txt")
	require.Contains(t, body, "https://api.sub2api.us/quickstart")
	require.Contains(t, body, "## Supported Coding Agents & SDKs")
	require.Contains(t, body, "Claude Code")
	require.Contains(t, body, "Codex CLI")
	require.Contains(t, body, "Cursor")
	require.Contains(t, body, "Cline / Roo Code")
	require.Contains(t, body, "OpenCode")
	require.Contains(t, body, "## Public Models & Pricing")
	require.Contains(t, body, "[claude-sonnet-4-5](https://api.sub2api.us/models/claude-sonnet-4-5)")
	require.Contains(t, body, "Save 50% vs official")
	require.Contains(t, body, "## Documentation")
	require.Contains(t, body, "https://api.sub2api.us/docs/getting-started")
	require.Contains(t, body, "## Blog")
	require.Contains(t, body, "https://api.sub2api.us/blog/first-api-call")

	// HEAD request returns headers with empty body
	wh := httptest.NewRecorder()
	seo.LLMsTxt(wh, httptest.NewRequest(http.MethodHead, "/llms.txt", nil))
	require.Equal(t, http.StatusOK, wh.Code)
	require.Empty(t, wh.Body.String())

	// Privacy guard: model_plaza_require_auth (MarketPublic = false) omits models & model-plaza
	settings.MarketPublic = false
	seo.Invalidate()
	wAuth := httptest.NewRecorder()
	seo.LLMsTxt(wAuth, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Equal(t, http.StatusOK, wAuth.Code)
	require.NotContains(t, wAuth.Body.String(), "claude-sonnet-4-5")
	require.NotContains(t, wAuth.Body.String(), "## Public Models & Pricing")
	require.NotContains(t, wAuth.Body.String(), "/model-plaza")

	// Backend mode returns HTTP 404
	settings.BackendMode = true
	seo.Invalidate()
	wBackend := httptest.NewRecorder()
	seo.LLMsTxt(wBackend, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Equal(t, http.StatusNotFound, wBackend.Code)
}

func TestPublicSEOLLMsFullTxt(t *testing.T) {
	pubTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	settings := PublicSEOSettings{
		SiteName:          "Sub2API US",
		SiteSubtitle:      "Unified AI API Gateway for Global Developers",
		FrontendURL:       "https://api.sub2api.us",
		MarketPublic:      true,
		SupportEmail:      "support@sub2api.us",
		SupportDiscordURL: "https://discord.gg/sub2api",
		StatusPageURL:     "https://status.weilai.chat/status/future",
	}
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"getting-started": {
					title:     "Getting Started",
					desc:      "Connect your client in 60 seconds.",
					updatedAt: pubTime,
				},
			},
		},
		markdown: map[string]string{
			"getting-started": "Set your base URL to `https://api.sub2api.us/v1` and pass your scoped key.",
		},
	}
	blog := &richBlogFixture{
		blogIndexFixture: &blogIndexFixture{
			published:   true,
			publishedAt: pubTime,
			updatedAt:   pubTime.Add(24 * time.Hour),
		},
		title:    "First API Call Guide",
		markdown: "## Why Use a Unified Gateway\n\nRoute Claude, GPT, and Gemini through one key.",
	}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "claude-sonnet-4-5",
			Platform:        "anthropic",
			BillingMode:     string(service.BillingModeToken),
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
			CacheReadPrice:  floatPtr(0.00000015),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", docs, blog).WithModels(catalog)

	// Full GET response
	w := httptest.NewRecorder()
	seo.LLMsFullTxt(w, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "text/plain; charset=utf-8", w.Header().Get("Content-Type"))
	require.Equal(t, "public, max-age=300", w.Header().Get("Cache-Control"))

	body := w.Body.String()
	require.Contains(t, body, "# Sub2API US — Complete Reference (llms-full.txt)")
	require.Contains(t, body, "https://api.sub2api.us/llms.txt")
	require.Contains(t, body, "## Quickstart & AI Coding Tool Setup")
	require.Contains(t, body, "https://api.sub2api.us/v1")
	for _, tool := range []string{"### Claude Code", "### Codex CLI", "### Cursor", "### Cline / Roo Code", "### OpenCode", "### OpenAI SDK", "### Anthropic SDK"} {
		require.Contains(t, body, tool)
	}
	require.Contains(t, body, "## Public Models & Pricing")
	require.Contains(t, body, "| `claude-sonnet-4-5` | Anthropic |")
	require.Contains(t, body, "Save 50%")
	require.Contains(t, body, "https://api.sub2api.us/models/claude-sonnet-4-5")
	require.Contains(t, body, "## Privacy, Billing & Trust")
	require.Contains(t, body, "Zero Data Retention")
	require.Contains(t, body, "領収書")
	require.Contains(t, body, "Stripe Auto Top-Up")
	require.Contains(t, body, "Team Workspaces")
	require.Contains(t, body, "https://api.sub2api.us/privacy")
	require.Contains(t, body, "https://api.sub2api.us/refund-policy")
	require.Contains(t, body, "https://api.sub2api.us/terms")
	require.Contains(t, body, "https://api.sub2api.us/legal/tokushoho")
	require.Contains(t, body, "https://status.weilai.chat/status/future")
	require.Contains(t, body, "support@sub2api.us")
	require.Contains(t, body, "https://discord.gg/sub2api")
	require.Contains(t, body, "## Public Documentation")
	require.Contains(t, body, "### Getting Started")
	require.Contains(t, body, "Set your base URL to `https://api.sub2api.us/v1`")
	require.Contains(t, body, "## Published Blog Articles")
	require.Contains(t, body, "### First API Call Guide")
	require.Contains(t, body, "Route Claude, GPT, and Gemini through one key.")

	// HEAD returns headers with empty body
	wh := httptest.NewRecorder()
	seo.LLMsFullTxt(wh, httptest.NewRequest(http.MethodHead, "/llms-full.txt", nil))
	require.Equal(t, http.StatusOK, wh.Code)
	require.Equal(t, "text/plain; charset=utf-8", wh.Header().Get("Content-Type"))
	require.Empty(t, wh.Body.String())

	// Privacy guard: model_plaza_require_auth (MarketPublic = false) omits models
	settings.MarketPublic = false
	seo.Invalidate()
	wAuth := httptest.NewRecorder()
	seo.LLMsFullTxt(wAuth, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Equal(t, http.StatusOK, wAuth.Code)
	require.NotContains(t, wAuth.Body.String(), "## Public Models & Pricing")
	require.NotContains(t, wAuth.Body.String(), "claude-sonnet-4-5")

	// Privacy guard: backend_mode returns HTTP 404
	settings.BackendMode = true
	seo.Invalidate()
	wBackend := httptest.NewRecorder()
	seo.LLMsFullTxt(wBackend, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Equal(t, http.StatusNotFound, wBackend.Code)

	// Hard 1 MiB response cap protects against OOM on huge docs/blogs
	settings.BackendMode = false
	settings.MarketPublic = true
	docs.markdown["getting-started"] = strings.Repeat("Large documentation paragraph for capping test. ", 30000)
	seo.Invalidate()
	wCap := httptest.NewRecorder()
	seo.LLMsFullTxt(wCap, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Equal(t, http.StatusOK, wCap.Code)
	require.LessOrEqual(t, wCap.Body.Len(), llmsFullMaxBytes)
	require.Contains(t, wCap.Body.String(), "Output reached the 1 MiB response cap.")
}

func TestNewPlazaGroupsCatalogIndex(t *testing.T) {
	idx := NewPlazaGroupsCatalogIndex(func(context.Context) ([]service.PlazaGroup, error) {
		return []service.PlazaGroup{
			{
				ID:             1,
				Name:           "Private VIP",
				Platform:       "anthropic",
				RateMultiplier: 0.2,
				IsExclusive:    true,
				Models: []service.PlazaModel{{
					Name:     "secret-internal-model",
					Platform: "anthropic",
					Pricing:  &service.ChannelModelPricing{InputPrice: floatPtr(0.000001)},
				}},
			},
			{
				ID:             2,
				Name:           "Standard",
				Platform:       "anthropic",
				RateMultiplier: 0.8,
				Models: []service.PlazaModel{{
					Name:            "claude-sonnet-4-5",
					Platform:        "anthropic",
					Pricing:         &service.ChannelModelPricing{InputPrice: floatPtr(0.000003), OutputPrice: floatPtr(0.000015)},
					OfficialPricing: &service.PlazaOfficialPricing{InputPrice: floatPtr(0.000003), OutputPrice: floatPtr(0.000015)},
				}},
			},
			{
				ID:             3,
				Name:           "Promo",
				Platform:       "anthropic",
				RateMultiplier: 0.5,
				Models: []service.PlazaModel{{
					Name:            "claude-sonnet-4-5",
					Platform:        "anthropic",
					Pricing:         &service.ChannelModelPricing{InputPrice: floatPtr(0.000003), OutputPrice: floatPtr(0.000015), CacheReadPrice: floatPtr(0.0000003)},
					OfficialPricing: &service.PlazaOfficialPricing{InputPrice: floatPtr(0.000003), OutputPrice: floatPtr(0.000015)},
				}},
			},
		}, nil
	})

	catalog, err := idx.PublicCatalog(context.Background())
	require.NoError(t, err)
	require.Len(t, catalog, 1)
	require.Equal(t, "claude-sonnet-4-5", catalog[0].Name)
	require.Len(t, catalog[0].Offers, 2)
	require.Equal(t, "Promo", catalog[0].Offers[0].GroupName)
	require.InDelta(t, 0.0000015, *catalog[0].InputPrice, 1e-12)
	require.InDelta(t, 0.0000075, *catalog[0].OutputPrice, 1e-12)
	require.InDelta(t, 0.00000015, *catalog[0].CacheReadPrice, 1e-12)
	require.Equal(t, 50, seoModelSavingsPercent(catalog[0]))
}

func TestPublicSEOURLDeterministicLanguage(t *testing.T) {
	pubTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"en-guide": {title: "API Quickstart", desc: "Connect your SDK", updatedAt: pubTime},
				"zh-guide": {title: "API 接入指南", desc: "配置请求地址与密钥", updatedAt: pubTime},
			},
		},
		markdown: map[string]string{
			"en-guide": "## Overview\n\nUse the unified OpenAI compatible endpoint.",
			"zh-guide": "## 请求地址\n\n使用统一网关地址发送请求。",
		},
	}
	blog := &blogIndexFixture{
		published:   true,
		locale:      "en",
		publishedAt: pubTime,
		updatedAt:   pubTime,
	}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "deepseek-v4-pro",
			Platform:        "deepseek",
			BillingMode:     string(service.BillingModeToken),
			BaseInputPrice:  floatPtr(0.000002),
			InputPrice:      floatPtr(0.000001),
			BaseOutputPrice: floatPtr(0.000004),
			OutputPrice:     floatPtr(0.000002),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", docs, blog).WithModels(catalog)

	// No ?lang= must ALWAYS resolve to English regardless of Accept-Language header.
	enPaths := []string{
		"/home", "/model-plaza", "/models/deepseek-v4-pro", "/quickstart",
		"/docs", "/blog", "/blog/first-api-call", "/docs/en-guide",
		"/status", "/support", "/partners", "/terms", "/privacy", "/refund-policy", "/legal/tokushoho",
	}
	for _, p := range enPaths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,ja;q=0.8")
		meta, ok := seo.PageMetadata(req)
		require.True(t, ok, p)
		require.False(t, meta.NoIndex, p)
		require.Equal(t, "en", meta.Language, "path=%s must ignore Accept-Language", p)
		require.Equal(t, "en_US", meta.OpenGraph.Locale, "path=%s", p)
	}

	// Explicit ?lang=zh switches language even when Accept-Language is en-US.
	zhReq := httptest.NewRequest(http.MethodGet, "/home?lang=zh", nil)
	zhReq.Header.Set("Accept-Language", "en-US,en;q=0.9")
	zhMeta, _ := seo.PageMetadata(zhReq)
	require.Equal(t, "zh-Hans", zhMeta.Language)
	require.Equal(t, "zh_CN", zhMeta.OpenGraph.Locale)
	require.Equal(t, "https://openmo.ai/home?lang=zh", zhMeta.Canonical)

	// Blog post with real zh locale serves zh-Hans even under Accept-Language: en-US.
	blog.locale = "zh"
	zhBlogReq := httptest.NewRequest(http.MethodGet, "/blog/first-api-call", nil)
	zhBlogReq.Header.Set("Accept-Language", "en-US,en;q=0.9")
	zhBlogMeta, _ := seo.PageMetadata(zhBlogReq)
	require.Equal(t, "zh-Hans", zhBlogMeta.Language)
	require.Equal(t, "zh_CN", zhBlogMeta.OpenGraph.Locale)

	// Chinese doc detects zh-Hans real content language even under Accept-Language: en-US,
	// with self-referencing canonical and ZERO fake hreflang alternates.
	zhDocReq := httptest.NewRequest(http.MethodGet, "/docs/zh-guide", nil)
	zhDocReq.Header.Set("Accept-Language", "en-US,en;q=0.9")
	zhDocMeta, _ := seo.PageMetadata(zhDocReq)
	require.False(t, zhDocMeta.NoIndex)
	require.Equal(t, "zh-Hans", zhDocMeta.Language)
	require.Equal(t, "zh_CN", zhDocMeta.OpenGraph.Locale)
	require.Equal(t, "https://openmo.ai/docs/zh-guide", zhDocMeta.Canonical)
	require.Empty(t, zhDocMeta.Alternates)
	require.Contains(t, string(zhDocMeta.Structured), `"inLanguage":"zh-Hans"`)
	require.Contains(t, zhDocMeta.BodyHTML, "更新于")
	require.Contains(t, zhDocMeta.BodyHTML, "全部文档")

	// English doc detects en real content language, self-referencing canonical, ZERO alternates.
	enDocMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/en-guide", nil))
	require.Equal(t, "en", enDocMeta.Language)
	require.Equal(t, "en_US", enDocMeta.OpenGraph.Locale)
	require.Equal(t, "https://openmo.ai/docs/en-guide", enDocMeta.Canonical)
	require.Empty(t, enDocMeta.Alternates)
	require.Contains(t, string(enDocMeta.Structured), `"inLanguage":"en"`)
	require.Contains(t, enDocMeta.BodyHTML, "Updated")
	require.Contains(t, enDocMeta.BodyHTML, "All Documentation")
}

func TestPublicSEODocPlaceholderDomainReplacement(t *testing.T) {
	pubTime := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"api": {
					title:     "API 接入",
					desc:      "调用 https://your-sub2api.example/v1 接口",
					updatedAt: pubTime,
				},
			},
		},
		markdown: map[string]string{
			"api": "```bash\ncurl https://your-sub2api.example/v1/models \\\n  -H \"Authorization: Bearer YOUR_API_KEY\"\n```\n\nHTTP fallback: http://your-sub2api.example/v1/chat/completions\nHost: `your-sub2api.example`\n",
		},
	}

	// 1. Prefer api_base_url over frontend_url
	settings := PublicSEOSettings{
		SiteName:    "OpenMo",
		FrontendURL: "https://openmo.ai",
		APIBaseURL:  "https://api.openmo.ai/",
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return settings, nil
	}, "", docs, nil)

	docMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/api", nil))
	require.NotContains(t, docMeta.Description, "your-sub2api.example")
	require.Contains(t, docMeta.Description, "https://api.openmo.ai/v1")
	require.NotContains(t, docMeta.BodyHTML, "your-sub2api.example")
	require.Contains(t, docMeta.BodyHTML, "https://api.openmo.ai/v1/models")
	require.Contains(t, docMeta.BodyHTML, "https://api.openmo.ai/v1/chat/completions")
	require.Contains(t, docMeta.BodyHTML, "<code>api.openmo.ai</code>")
	require.Contains(t, docMeta.BodyHTML, "YOUR_API_KEY")

	wFull := httptest.NewRecorder()
	seo.LLMsFullTxt(wFull, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Equal(t, http.StatusOK, wFull.Code)
	require.NotContains(t, wFull.Body.String(), "your-sub2api.example")
	require.Contains(t, wFull.Body.String(), "https://api.openmo.ai/v1/models")
	require.Contains(t, wFull.Body.String(), "YOUR_API_KEY")

	// 2. Fallback to frontend_url when api_base_url is empty
	settings.APIBaseURL = ""
	seo.Invalidate()
	docFallback, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/api", nil))
	require.NotContains(t, docFallback.BodyHTML, "your-sub2api.example")
	require.Contains(t, docFallback.BodyHTML, "https://openmo.ai/v1/models")
	require.Contains(t, docFallback.BodyHTML, "YOUR_API_KEY")

	// 3. Keep original only if both api_base_url and frontend_url are empty
	settings.FrontendURL = ""
	seo.Invalidate()
	docEmpty, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/api", nil))
	require.Contains(t, docEmpty.BodyHTML, "https://your-sub2api.example/v1/models")
	require.Contains(t, docEmpty.BodyHTML, "YOUR_API_KEY")
}

func TestPublicSEOModelDetailLocalizationAndCatalogScope(t *testing.T) {
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "deepseek-v4-pro",
			Platform:        "deepseek",
			BillingMode:     string(service.BillingModeToken),
			BaseInputPrice:  floatPtr(0.000002),
			InputPrice:      floatPtr(0.000001),
			BaseOutputPrice: floatPtr(0.000008),
			OutputPrice:     floatPtr(0.000004),
			CacheReadPrice:  floatPtr(0.0000002),
			Offers: []PublicModelOffer{{
				GroupName:      "Public DeepSeek",
				RateMultiplier: 0.5,
				BillingMode:    string(service.BillingModeToken),
				InputPrice:     floatPtr(0.000001),
				OutputPrice:    floatPtr(0.000004),
				CacheReadPrice: floatPtr(0.0000002),
			}},
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			APIBaseURL:   "https://api.openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", nil, nil).WithModels(catalog)

	// Verify all 9 supported locales produce genuine localized title, description, H1, labels, cURL base URL, and updated note.
	localeExpectations := map[string]struct {
		langTag       string
		titleSub      string
		h1Sub         string
		summarySub    string
		billingSub    string
		groupAvailSub string
		updatedSub    string
	}{
		"en":    {"en", "API Pricing — Save 50% vs Official", "deepseek-v4-pro API Pricing &amp; Gateway", "Pricing Summary", "Billing Unit", "Group Availability", "Pricing reflects live public group rates"},
		"zh":    {"zh-Hans", "API 价格 — 较官方立省 50%", "deepseek-v4-pro API 价格与统一网关接入", "价格概览", "计费方式", "可用分组", "以上价格基于当前公开分组实时倍率计算"},
		"zh-TW": {"zh-Hant", "API 價格 — 較官方現省 50%", "deepseek-v4-pro API 價格與統一閘道串接", "價格概覽", "計費方式", "可用群組", "以上價格依目前公開群組即時倍率計算"},
		"ja":    {"ja", "API 料金 — 公式比 50% 割引", "deepseek-v4-pro API 料金と統合ゲートウェイ", "料金概要", "課金単位", "利用可能グループ", "記載の料金は公開グループのリアルタイム倍率"},
		"ko":    {"ko", "API 요금 — 공식 대비 50% 절약", "deepseek-v4-pro API 요금 및 통합 게이트웨이", "요금 요약", "과금 단위", "이용 가능 그룹", "요금은 공개 그룹의 실시간 배율"},
		"de":    {"de", "API-Preise — 50% günstiger als offiziell", "deepseek-v4-pro API-Preise &amp; Gateway", "Preisübersicht", "Abrechnungseinheit", "Gruppenverfügbarkeit", "Die Preise entsprechen den aktuellen öffentlichen Gruppentarifen"},
		"fr":    {"fr", "Tarifs API deepseek-v4-pro — Économisez 50% vs officiel", "Tarifs API et Passerelle deepseek-v4-pro", "Résumé des tarifs", "Unité de facturation", "Disponibilité des groupes", "Les tarifs reflètent les groupes publics en direct"},
		"es":    {"es", "Precios de API de deepseek-v4-pro — Ahorra 50% frente a oficial", "Precios de API y Pasarela para deepseek-v4-pro", "Resumen de precios", "Unidad de facturación", "Disponibilidad por grupo", "Los precios reflejan tarifas públicas en vivo"},
		"pt-BR": {"pt-BR", "Preços da API deepseek-v4-pro — Economize 50% vs oficial", "Preços da API e Gateway deepseek-v4-pro", "Resumo de preços", "Unidade de cobrança", "Disponibilidade por grupo", "Os preços refletem as taxas públicas em tempo real"},
	}

	for code, want := range localeExpectations {
		t.Run("model_detail_"+code, func(t *testing.T) {
			reqPath := "/models/deepseek-v4-pro"
			if code != "en" {
				reqPath += "?lang=" + code
			}
			meta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, reqPath, nil))
			require.True(t, ok)
			require.False(t, meta.NoIndex)
			require.Equal(t, want.langTag, meta.Language)
			require.Contains(t, meta.Title, want.titleSub)
			require.Contains(t, meta.BodyHTML, "<h1>"+want.h1Sub+"</h1>")
			require.Contains(t, meta.BodyHTML, want.summarySub)
			require.Contains(t, meta.BodyHTML, want.billingSub)
			require.Contains(t, meta.BodyHTML, want.groupAvailSub)
			require.Contains(t, meta.BodyHTML, want.updatedSub)
			require.Contains(t, meta.BodyHTML, "curl https://api.openmo.ai/v1/chat/completions")
			require.Contains(t, meta.BodyHTML, "ANTHROPIC_BASE_URL=https://api.openmo.ai")
		})
	}

	// Verify catalog scope note truthfully notes missing flagship models (Claude, GPT, Gemini)
	// in SSR /home, SSR /model-plaza, /llms.txt, and /llms-full.txt.
	homeMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Contains(t, homeMeta.BodyHTML, "Claude, GPT, Gemini")
	require.Contains(t, homeMeta.BodyHTML, "signing in")

	plazaMeta, _ := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/model-plaza", nil))
	require.Contains(t, plazaMeta.BodyHTML, "Claude, GPT, Gemini")
	require.Contains(t, plazaMeta.BodyHTML, "signing in")

	wFull := httptest.NewRecorder()
	seo.LLMsFullTxt(wFull, httptest.NewRequest(http.MethodGet, "/llms-full.txt", nil))
	require.Contains(t, wFull.Body.String(), "Claude, GPT, Gemini")
	require.Contains(t, wFull.Body.String(), "signing in")

	wShort := httptest.NewRecorder()
	seo.LLMsTxt(wShort, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Contains(t, wShort.Body.String(), "Claude, GPT, Gemini")
}

func TestModelPlazaSEODescriptionAndSSRShellLocalization(t *testing.T) {
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", nil, nil)

	cases := []struct {
		code     string
		desc     string
		heading  string
		subtitle string
	}{
		{
			code:     "en",
			desc:     "Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention.",
			heading:  "Model Market",
			subtitle: "Compare models and pricing across available groups.",
		},
		{
			code:     "zh",
			desc:     "实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。",
			heading:  "模型市场",
			subtitle: "按分组对比模型与计费，找到适合业务的选择。",
		},
		{
			code:     "zh-TW",
			desc:     "對比公開 AI 模型的輸入、輸出與快取 Token 價格。登入後可查看帳戶所屬群組的可用模型與費率。",
			heading:  "模型市場",
			subtitle: "按群組對比模型與計費，找到適合業務的選擇。",
		},
		{
			code:     "ja",
			desc:     "公開 AI モデルの入力・出力・キャッシュトークン単価を比較できます。ログインするとアカウントのグループで利用可能なモデルとレートを確認できます。",
			heading:  "モデルマーケット",
			subtitle: "利用可能なグループのモデルと料金を比較できます。",
		},
		{
			code:     "ko",
			desc:     "공개 AI 모델의 입력·출력·캐시 토큰 요금을 비교하세요. 로그인하면 계정에 배정된 그룹의 사용 가능한 모델과 요율을 확인할 수 있습니다.",
			heading:  "모델 마켓",
			subtitle: "사용 가능한 그룹의 모델과 요금을 비교하세요.",
		},
		{
			code:     "es",
			desc:     "Compara los precios de tokens de entrada, salida y caché de los modelos de IA públicos. Inicia sesión para ver los modelos y tarifas disponibles para tu cuenta.",
			heading:  "Mercado de modelos",
			subtitle: "Compara modelos y precios entre los grupos disponibles.",
		},
		{
			code:     "fr",
			desc:     "Comparez les tarifs des jetons d’entrée, de sortie et de cache des modèles d’IA publics. Connectez-vous pour voir les modèles et tarifs disponibles pour votre compte.",
			heading:  "Catalogue des modèles",
			subtitle: "Comparez les modèles et les tarifs selon les groupes disponibles.",
		},
		{
			code:     "de",
			desc:     "Vergleichen Sie Eingabe-, Ausgabe- und Cache-Token-Preise öffentlicher KI-Modelle. Melden Sie sich an, um die für Ihr Konto verfügbaren Modelle und Tarife zu sehen.",
			heading:  "Modellmarkt",
			subtitle: "Vergleichen Sie Modelle und Preise über verfügbare Gruppen hinweg.",
		},
		{
			code:     "pt-BR",
			desc:     "Compare os preços de tokens de entrada, saída e cache dos modelos de IA públicos. Faça login para ver os modelos e tarifas disponíveis para sua conta.",
			heading:  "Catálogo de modelos",
			subtitle: "Compare modelos e preços entre os grupos disponíveis.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			reqPath := "/model-plaza"
			if tc.code != "en" {
				reqPath += "?lang=" + tc.code
			}
			meta, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, reqPath, nil))
			require.True(t, ok)
			require.False(t, meta.NoIndex)
			require.Equal(t, tc.desc, meta.Description)
			require.Contains(t, string(meta.Structured), tc.desc)
			require.Contains(t, meta.BodyHTML, `<main data-ssr-seo="true" data-ssr-shell="model-plaza">`)
			require.Contains(t, meta.BodyHTML, `<h1>`+tc.heading+`</h1>`)
			require.Contains(t, meta.BodyHTML, `<p>`+tc.desc+`</p>`)
			require.Contains(t, meta.BodyHTML, `catalog-discovery-skeleton`)
			require.Contains(t, meta.BodyHTML, `provider-navigation-skeleton`)
			require.Contains(t, meta.BodyHTML, `catalog-totals-skeleton`)
			require.Contains(t, meta.BodyHTML, `catalog-card-skeleton`)
		})
	}
}

type localizedDocsFixture struct {
	navByLocale map[string]*service.DocNavigation
	pubByLocale map[string]map[string]*service.DocPublication
	sitemap     []service.DocSlugEntry
}

func (f *localizedDocsFixture) PublicMetadata(_ context.Context, slug string) (string, string, bool, error) {
	if m, ok := f.pubByLocale[slug]; ok {
		if pub, ok := m["zh"]; ok {
			return pub.Title, pub.Description, true, nil
		}
	}
	return "", "", false, nil
}

func (f *localizedDocsFixture) PublicSlugs(context.Context) ([]service.DocSlugEntry, error) {
	return f.sitemap, nil
}

func (f *localizedDocsFixture) PublicSitemapEntries(context.Context) ([]service.DocSlugEntry, error) {
	return f.sitemap, nil
}

func (f *localizedDocsFixture) PublicNavigation(_ context.Context) (*service.DocNavigation, error) {
	return f.PublicNavigationForLocale(context.Background(), "")
}

func (f *localizedDocsFixture) PublicNavigationForLocale(_ context.Context, locale string) (*service.DocNavigation, error) {
	if nav, ok := f.navByLocale[locale]; ok {
		return nav, nil
	}
	return f.navByLocale["en"], nil
}

func (f *localizedDocsFixture) PublicPublication(_ context.Context, slug string) (*service.DocPublication, error) {
	return f.PublicPublicationForLocale(context.Background(), slug, "")
}

func (f *localizedDocsFixture) PublicPublicationForLocale(_ context.Context, slug, locale string) (*service.DocPublication, error) {
	byLoc, ok := f.pubByLocale[slug]
	if !ok {
		return nil, nil
	}
	if pub, ok := byLoc[locale]; ok {
		return pub, nil
	}
	return byLoc["zh"], nil
}

func TestPublicSEOMultilingualDocsAndLocalizedModelGroupSSR(t *testing.T) {
	docTime := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	docs := &localizedDocsFixture{
		navByLocale: map[string]*service.DocNavigation{
			"ja": {
				Categories: []service.DocCategory{{ID: 1, Name: "クイックスタート"}},
				Articles: []service.DocSummary{{
					ID: 1, CategoryID: 1, Slug: "quickstart", Title: "クイックスタートガイド",
					Description: "数分でAPIキーを作成", Visibility: "public",
					Locale: "ja", AvailableLocales: []string{"zh", "en", "ja"},
				}},
			},
			"en": {
				Categories: []service.DocCategory{{ID: 1, Name: "Quickstart"}},
				Articles: []service.DocSummary{{
					ID: 1, CategoryID: 1, Slug: "quickstart", Title: "Quickstart Guide",
					Description: "Create an API key in minutes", Visibility: "public",
					Locale: "en", AvailableLocales: []string{"zh", "en", "ja"},
				}},
			},
		},
		pubByLocale: map[string]map[string]*service.DocPublication{
			"quickstart": {
				"zh": {
					DocSummary: service.DocSummary{
						ID: 1, CategoryID: 1, Slug: "quickstart", Title: "快速开始",
						Description: "几分钟完成接入", Visibility: "public",
						Locale: "zh", AvailableLocales: []string{"zh", "en", "ja"},
					},
					OriginalLocale: "zh",
					Markdown:       "## 创建 API 密钥\n\n从这里开始。",
					PublishedAt:    docTime,
				},
				"en": {
					DocSummary: service.DocSummary{
						ID: 1, CategoryID: 1, Slug: "quickstart", Title: "Quickstart Guide",
						Description: "Get started in minutes", Visibility: "public",
						Locale: "en", AvailableLocales: []string{"zh", "en", "ja"},
					},
					OriginalLocale: "zh",
					Markdown:       "## Create API Key\n\nStart here.",
					PublishedAt:    docTime,
				},
				"ja": {
					DocSummary: service.DocSummary{
						ID: 1, CategoryID: 1, Slug: "quickstart", Title: "クイックスタートガイド",
						Description: "数分で連携完了", Visibility: "public",
						Locale: "ja", AvailableLocales: []string{"zh", "en", "ja"},
					},
					OriginalLocale: "zh",
					Markdown:       "## APIキーを作成\n\nここから始めましょう。",
					PublishedAt:    docTime,
				},
			},
		},
		sitemap: []service.DocSlugEntry{{
			Slug:              "quickstart",
			UpdatedAt:         docTime,
			Locale:            "zh",
			TranslatedLocales: []string{"en", "ja"},
		}},
	}

	inPrice := 0.000003
	outPrice := 0.000015
	catalog := NewPlazaGroupsCatalogIndex(func(context.Context) ([]service.PlazaGroup, error) {
		return []service.PlazaGroup{{
			ID:             1,
			Name:           "标准通道",
			Platform:       "anthropic",
			RateMultiplier: 0.8,
			I18n: service.GroupI18n{
				"en": {Name: "Standard Route"},
				"ja": {Name: "スタンダード回線"},
			},
			Models: []service.PlazaModel{{
				Name:     "claude-sonnet-4-5",
				Platform: "anthropic",
				Pricing: &service.ChannelModelPricing{
					BillingMode: service.BillingModeToken,
					InputPrice:  &inPrice,
					OutputPrice: &outPrice,
				},
			}},
		}}, nil
	})

	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "Sub2API",
			FrontendURL:  "https://openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", docs, nil).WithModels(catalog)

	// 1. /docs?lang=ja renders localized category & article summary + 9-locale hreflang
	docsIdx, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs?lang=ja", nil))
	require.True(t, ok)
	require.False(t, docsIdx.NoIndex)
	require.Equal(t, "https://openmo.ai/docs?lang=ja", docsIdx.Canonical)
	require.Len(t, docsIdx.Alternates, len(seoLanguages)+1)
	require.Contains(t, docsIdx.BodyHTML, `data-ssr-shell="docs"`)
	require.Contains(t, docsIdx.BodyHTML, `<h2>クイックスタート</h2>`)
	require.Contains(t, docsIdx.BodyHTML, `<h3>クイックスタートガイド</h3>`)
	require.Contains(t, docsIdx.BodyHTML, `href="/docs/quickstart?lang=ja"`)

	// 2. /docs/quickstart?lang=ja serves JA translation + real-only hreflang + clickable alternates
	docJA, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/quickstart?lang=ja", nil))
	require.True(t, ok)
	require.False(t, docJA.NoIndex)
	require.Equal(t, "ja", docJA.Language)
	require.Equal(t, "https://openmo.ai/docs/quickstart?lang=ja", docJA.Canonical)
	require.Contains(t, docJA.BodyHTML, `data-ssr-shell="docs-detail"`)
	require.Contains(t, docJA.BodyHTML, `<h1>クイックスタートガイド</h1>`)
	require.Contains(t, docJA.BodyHTML, `ここから始めましょう。`)
	require.Contains(t, docJA.BodyHTML, `data-ssr-doc-alternates`)
	require.Contains(t, docJA.BodyHTML, `href="/docs/quickstart" hreflang="en"`)
	require.Contains(t, docJA.BodyHTML, `href="/docs/quickstart?lang=zh" hreflang="zh-Hans"`)
	require.Len(t, docJA.Alternates, 4) // zh-Hans, en, ja, x-default
	altTags := make([]string, 0, len(docJA.Alternates))
	for _, a := range docJA.Alternates {
		altTags = append(altTags, a.Lang)
	}
	require.ElementsMatch(t, []string{"zh-Hans", "en", "ja", "x-default"}, altTags)

	// 3. /docs/quickstart?lang=fr (untranslated) falls back to original zh and canonicalizes to zh URL
	docFR, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/docs/quickstart?lang=fr", nil))
	require.True(t, ok)
	require.Equal(t, "zh-Hans", docFR.Language)
	require.Equal(t, "https://openmo.ai/docs/quickstart?lang=zh", docFR.Canonical)
	require.Contains(t, docFR.BodyHTML, `<h1>快速开始</h1>`)

	// 4. /sitemap.xml includes localized /docs and translated /docs/quickstart entries with real hreflang
	wMap := httptest.NewRecorder()
	seo.Sitemap(wMap, httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, wMap.Code)
	mapXML := wMap.Body.String()
	require.Contains(t, mapXML, `<loc>https://openmo.ai/docs?lang=ja</loc>`)
	require.Contains(t, mapXML, `<loc>https://openmo.ai/docs/quickstart</loc>`)
	require.Contains(t, mapXML, `<loc>https://openmo.ai/docs/quickstart?lang=zh</loc>`)
	require.Contains(t, mapXML, `<loc>https://openmo.ai/docs/quickstart?lang=ja</loc>`)
	require.Contains(t, mapXML, `<xhtml:link hreflang="ja" href="https://openmo.ai/docs/quickstart?lang=ja" rel="alternate"></xhtml:link>`)
	require.NotContains(t, mapXML, `/docs/quickstart?lang=fr`)

	// 5. /models/claude-sonnet-4-5?lang=ja renders localized Japanese group name in SSR table
	modelJA, ok := seo.PageMetadata(httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5?lang=ja", nil))
	require.True(t, ok)
	require.Contains(t, modelJA.BodyHTML, `<td>スタンダード回線</td>`)
	require.NotContains(t, modelJA.BodyHTML, `<td>标准通道</td>`)
}

func TestFestivalKnownSPARoutes(t *testing.T) {
	for _, route := range []string{"/christmas", "/festival", "/admin/festival", "/admin/festival/preview"} {
		require.True(t, isKnownSPARoute(route), "expected %s to be a known SPA route", route)
	}
}
