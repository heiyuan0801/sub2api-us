//go:build embed

package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestEmbeddedPublicSEOHead(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "Brand"}})
	require.NoError(t, err)
	docs := &docsIndexFixture{
		articles: map[string]struct {
			title, desc string
			updatedAt   time.Time
		}{
			"quickstart": {
				title:     "Docs Quickstart",
				desc:      "Connect via API",
				updatedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			},
		},
	}
	blog := &blogIndexFixture{
		published:   true,
		publishedAt: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
		updatedAt:   time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC),
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:          "Brand </script>",
			SiteLogo:          "/logo.svg",
			FrontendURL:       "https://gateway.example",
			MarketPublic:      true,
			SupportEmail:      "help@gateway.example",
			SupportDiscordURL: "https://discord.gg/brand",
		}, nil
	}, "", docs, blog)
	r := gin.New()
	r.Use(frontend.Middleware(seo.PageMetadata))
	r.GET("/robots.txt", gin.WrapF(seo.Robots))
	r.GET("/sitemap.xml", gin.WrapF(seo.Sitemap))
	getStatus := func(path string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, wantStatus, w.Code, path)
		return w
	}
	get := func(path string) *httptest.ResponseRecorder {
		return getStatus(path, http.StatusOK)
	}

	zh := get("/model-plaza?lang=zh")
	require.Empty(t, zh.Header().Get("X-Robots-Tag"))
	require.Contains(t, zh.Body.String(), `<html lang="zh-Hans">`)
	require.Contains(t, zh.Body.String(), `<title>统一 AI API 模型定价与低价大模型价格对比 · Brand &lt;/script&gt;</title>`)
	require.Contains(t, zh.Body.String(), `<link rel="canonical" href="https://gateway.example/model-plaza?lang=zh" data-public-seo>`)
	require.Contains(t, zh.Body.String(), `name="public-site-origin" content="https://gateway.example" data-public-seo`)
	require.Contains(t, zh.Body.String(), `property="og:title" content="统一 AI API 模型定价与低价大模型价格对比 · Brand &lt;/script&gt;" data-public-seo`)
	require.Contains(t, zh.Body.String(), `property="og:image" content="https://gateway.example/og-default.png" data-public-seo`)
	require.Contains(t, zh.Body.String(), `property="og:image:width" content="1200" data-public-seo`)
	require.Contains(t, zh.Body.String(), `property="og:image:height" content="630" data-public-seo`)
	require.Contains(t, zh.Body.String(), `name="twitter:card" content="summary_large_image" data-public-seo`)
	require.Contains(t, zh.Body.String(), `name="twitter:title" content="统一 AI API 模型定价与低价大模型价格对比 · Brand &lt;/script&gt;" data-public-seo`)
	require.Contains(t, zh.Body.String(), `name="twitter:description"`)
	require.Contains(t, zh.Body.String(), `name="twitter:image" content="https://gateway.example/og-default.png" data-public-seo`)
	require.Contains(t, zh.Body.String(), `<link rel="alternate" type="application/rss+xml" title="Blog RSS" href="https://gateway.example/blog/rss.xml" data-public-seo>`)
	require.Contains(t, zh.Body.String(), `id="public-seo-jsonld"`)
	require.Contains(t, zh.Body.String(), `\u003c/script\u003e`)

	en := get("/home")
	require.Empty(t, en.Header().Get("X-Robots-Tag"))
	require.Contains(t, en.Body.String(), `<html lang="en">`)
	require.Contains(t, en.Body.String(), `<title>Unified AI API Gateway — Claude, GPT-6 &amp; DeepSeek · Brand &lt;/script&gt;</title>`)
	require.Contains(t, en.Body.String(), `"@type":"Organization"`)
	require.Contains(t, en.Body.String(), `"@type":"SoftwareApplication"`)
	require.Contains(t, en.Body.String(), `"@type":"FAQPage"`)
	require.NotContains(t, en.Body.String(), `<title>AI 模型价格`)

	// Public portal & trust pages are indexable with canonical, hreflang, OG, Twitter, RSS & JSON-LD
	for _, portalPath := range []string{"/quickstart", "/download", "/status", "/support", "/partners", "/terms", "/privacy", "/refund-policy", "/legal/tokushoho"} {
		res := get(portalPath)
		require.Empty(t, res.Header().Get("X-Robots-Tag"), portalPath)
		require.NotContains(t, res.Body.String(), `name="robots" content="noindex"`, portalPath)
		require.Contains(t, res.Body.String(), `<link rel="canonical" href="https://gateway.example`+portalPath+`" data-public-seo>`, portalPath)
		require.Contains(t, res.Body.String(), `hreflang="x-default"`, portalPath)
		require.Contains(t, res.Body.String(), `name="twitter:card" content="summary_large_image"`, portalPath)
		require.Contains(t, res.Body.String(), `property="og:image" content="https://gateway.example/og-default.png"`, portalPath)
		require.Contains(t, res.Body.String(), `type="application/rss+xml"`, portalPath)
		require.Contains(t, res.Body.String(), `id="public-seo-jsonld"`, portalPath)
	}

	// Private / non-indexable known SPA routes still return HTTP 200 with noindex
	for _, path := range []string{"/admin/users", "/login", "/dashboard", "/docs/batch-image", "/model-plaza?embedded=1"} {
		private := get(path)
		require.Equal(t, "noindex", private.Header().Get("X-Robots-Tag"), path)
		require.Contains(t, private.Body.String(), `<meta name="robots" content="noindex" data-public-seo>`, path)
		require.Contains(t, private.Body.String(), `name="public-site-origin" content="https://gateway.example" data-public-seo>`, path)
		require.NotContains(t, private.Body.String(), `rel="canonical"`, path)
		require.NotContains(t, private.Body.String(), `id="public-seo-jsonld"`, path)
	}

	// Missing docs & genuinely unknown non-SPA routes return true HTTP 404 with SPA HTML
	for _, missingPath := range []string{"/en/model-plaza", "/ja/legal/tokushoho", "/nonexistent-xyz", "/docs/missing-doc"} {
		res := getStatus(missingPath, http.StatusNotFound)
		require.Equal(t, "noindex", res.Header().Get("X-Robots-Tag"), missingPath)
		require.Contains(t, res.Body.String(), `<meta name="robots" content="noindex" data-public-seo>`, missingPath)
		require.Contains(t, res.Body.String(), "<!doctype html>", missingPath)
	}

	require.Contains(t, get("/robots.txt").Body.String(), "Sitemap: https://gateway.example/sitemap.xml")
	sitemapBody := get("/sitemap.xml").Body.String()
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/model-plaza</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/privacy</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/legal/tokushoho</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/docs/quickstart</loc>`)
	require.Contains(t, sitemapBody, `<loc>https://gateway.example/blog/first-api-call</loc>`)

	docArticle := get("/docs/quickstart")
	require.Empty(t, docArticle.Header().Get("X-Robots-Tag"))
	require.Contains(t, docArticle.Body.String(), `<title>Docs Quickstart · Brand &lt;/script&gt;</title>`)
	require.Contains(t, docArticle.Body.String(), `"@type":"TechArticle"`)

	article := get("/blog/first-api-call")
	require.Contains(t, article.Body.String(), `<title>First API call · Brand &lt;/script&gt;</title>`)
	require.Contains(t, article.Body.String(), `"@type":"BlogPosting"`)
	require.Contains(t, article.Body.String(), `"datePublished":"2026-11-20T00:00:00Z"`)
	blog.published = false
	w := getStatus("/blog/first-api-call", http.StatusNotFound)
	require.Equal(t, "noindex", w.Header().Get("X-Robots-Tag"))
	require.NotContains(t, w.Body.String(), "First API call")
}

func TestEmbeddedPublicSEOSSRBodyModelsAndLLMsTxt(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "Brand"}})
	require.NoError(t, err)

	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "claude-sonnet-4-5",
			Platform:        "anthropic",
			BillingMode:     "token",
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
			CacheReadPrice:  floatPtr(0.00000015),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "Brand",
			FrontendURL:  "https://gateway.example",
			MarketPublic: true,
		}, nil
	}, "", nil, nil).WithModels(catalog)

	r := gin.New()
	r.Use(frontend.Middleware(seo.PageMetadata))
	r.GET("/llms.txt", gin.WrapF(seo.LLMsTxt))
	r.GET("/sitemap.xml", gin.WrapF(seo.Sitemap))
	apiHit := false
	r.GET("/models/:model", func(c *gin.Context) {
		apiHit = true
		c.JSON(http.StatusOK, gin.H{"id": c.Param("model")})
	})

	// 1. /home injects semantic SSR HTML inside <div id="app">...</div>
	wHome := httptest.NewRecorder()
	r.ServeHTTP(wHome, httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Equal(t, http.StatusOK, wHome.Code)
	require.Contains(t, wHome.Body.String(), `<div id="app"><main data-ssr-seo="true">`)
	require.Contains(t, wHome.Body.String(), `main[data-ssr-seo="true"]{opacity:0;animation:ssr-seo-reveal`)
	require.Contains(t, wHome.Body.String(), `<noscript><style data-public-seo>main[data-ssr-seo="true"]{opacity:1!important;animation:none!important}</style></noscript>`)
	require.Contains(t, wHome.Body.String(), `href="/models/claude-sonnet-4-5"`)

	// 2. Unauthenticated browser/crawler GET /models/claude-sonnet-4-5 serves SSR SEO HTML (200)
	wModel := httptest.NewRecorder()
	r.ServeHTTP(wModel, httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil))
	require.Equal(t, http.StatusOK, wModel.Code)
	require.False(t, apiHit)
	require.Empty(t, wModel.Header().Get("X-Robots-Tag"))
	require.Contains(t, wModel.Body.String(), `<title>claude-sonnet-4-5 API Pricing — Save 50% vs Official · Brand</title>`)
	require.Contains(t, wModel.Body.String(), `<div id="app"><main data-ssr-seo="true" data-ssr-shell="model-detail">`)
	require.Contains(t, wModel.Body.String(), `<h1>claude-sonnet-4-5 API Pricing &amp; Gateway</h1>`)
	require.Contains(t, wModel.Body.String(), `"@type":"Product"`)
	require.Contains(t, wModel.Body.String(), `"@type":"Offer"`)

	// 3. Unknown /models/does-not-exist returns real HTTP 404 + noindex and NO SSR body
	wMissing := httptest.NewRecorder()
	r.ServeHTTP(wMissing, httptest.NewRequest(http.MethodGet, "/models/does-not-exist", nil))
	require.Equal(t, http.StatusNotFound, wMissing.Code)
	require.Equal(t, "noindex", wMissing.Header().Get("X-Robots-Tag"))
	require.NotContains(t, wMissing.Body.String(), `data-ssr-seo="true"`)

	// 4. Private route /login has noindex and NO SSR body
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, httptest.NewRequest(http.MethodGet, "/login", nil))
	require.Equal(t, http.StatusOK, wLogin.Code)
	require.Equal(t, "noindex", wLogin.Header().Get("X-Robots-Tag"))
	require.NotContains(t, wLogin.Body.String(), `data-ssr-seo="true"`)

	// 5. Authenticated / JSON API calls to /models/:model still bypass to gateway API handler
	for _, tc := range []struct {
		name   string
		header [2]string
	}{
		{"bearer_auth", [2]string{"Authorization", "Bearer sk-test"}},
		{"x_api_key", [2]string{"x-api-key", "sk-test"}},
		{"accept_json", [2]string{"Accept", "application/json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiHit = false
			wAPI := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/models/claude-sonnet-4-5", nil)
			req.Header.Set(tc.header[0], tc.header[1])
			r.ServeHTTP(wAPI, req)
			require.True(t, apiHit, "gateway API handler should run for %s", tc.name)
			require.Equal(t, http.StatusOK, wAPI.Code)
			require.Contains(t, wAPI.Body.String(), `"id":"claude-sonnet-4-5"`)
		})
	}

	// 6. GET /llms.txt bypasses SPA middleware and serves plain-text Markdown
	wLLMs := httptest.NewRecorder()
	r.ServeHTTP(wLLMs, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	require.Equal(t, http.StatusOK, wLLMs.Code)
	require.Equal(t, "text/plain; charset=utf-8", wLLMs.Header().Get("Content-Type"))
	require.Contains(t, wLLMs.Body.String(), "# Brand")
	require.Contains(t, wLLMs.Body.String(), "https://gateway.example/models/claude-sonnet-4-5")
}

func TestEmbeddedRootRedirect301ToHomeAndURLDeterministicLanguage(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "OpenMo"}})
	require.NoError(t, err)

	backendMode := false
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"api": {
					title:     "API 接入",
					desc:      "配置 https://your-sub2api.example/v1",
					updatedAt: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
				},
			},
		},
		markdown: map[string]string{
			"api": "```bash\ncurl https://your-sub2api.example/v1/models -H \"Authorization: Bearer YOUR_API_KEY\"\n```",
		},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			APIBaseURL:   "https://api.openmo.ai",
			BackendMode:  backendMode,
			MarketPublic: true,
		}, nil
	}, "", docs, nil)

	r := gin.New()
	r.Use(frontend.Middleware(seo.PageMetadata))
	r.GET("/health", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/setup/status", func(c *gin.Context) { c.String(http.StatusOK, "ready") })

	// 1. GET / -> 301 /home
	wGet := httptest.NewRecorder()
	r.ServeHTTP(wGet, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusMovedPermanently, wGet.Code)
	require.Equal(t, "/home", wGet.Header().Get("Location"))

	// 2. HEAD / -> 301 /home with empty body
	wHead := httptest.NewRecorder()
	r.ServeHTTP(wHead, httptest.NewRequest(http.MethodHead, "/", nil))
	require.Equal(t, http.StatusMovedPermanently, wHead.Code)
	require.Equal(t, "/home", wHead.Header().Get("Location"))
	require.Empty(t, wHead.Body.String())

	// 3. GET /?lang=zh preserves query string safely
	wLang := httptest.NewRecorder()
	r.ServeHTTP(wLang, httptest.NewRequest(http.MethodGet, "/?lang=zh", nil))
	require.Equal(t, http.StatusMovedPermanently, wLang.Code)
	require.Equal(t, "/home?lang=zh", wLang.Header().Get("Location"))

	// 4. Open redirect prevention: Location always stays on relative /home
	wOpen := httptest.NewRecorder()
	r.ServeHTTP(wOpen, httptest.NewRequest(http.MethodGet, "/?next=https://evil.example", nil))
	require.Equal(t, http.StatusMovedPermanently, wOpen.Code)
	require.Equal(t, "/home?next=https%3A%2F%2Fevil.example", wOpen.Header().Get("Location"))

	// 5. POST / is not 301 redirected
	wPost := httptest.NewRecorder()
	r.ServeHTTP(wPost, httptest.NewRequest(http.MethodPost, "/", nil))
	require.NotEqual(t, http.StatusMovedPermanently, wPost.Code)

	// 6. Health/setup routes are unaffected
	wHealth := httptest.NewRecorder()
	r.ServeHTTP(wHealth, httptest.NewRequest(http.MethodGet, "/health", nil))
	require.Equal(t, http.StatusOK, wHealth.Code)

	wSetup := httptest.NewRecorder()
	r.ServeHTTP(wSetup, httptest.NewRequest(http.MethodGet, "/setup/status", nil))
	require.Equal(t, http.StatusOK, wSetup.Code)

	// 7. GET /home with Accept-Language: zh-CN deterministically renders en
	reqHome := httptest.NewRequest(http.MethodGet, "/home", nil)
	reqHome.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	wHome := httptest.NewRecorder()
	r.ServeHTTP(wHome, reqHome)
	require.Equal(t, http.StatusOK, wHome.Code)
	require.Contains(t, wHome.Body.String(), `<html lang="en">`)
	require.Contains(t, wHome.Body.String(), `property="og:locale" content="en_US"`)

	// 8. GET /docs/api renders zh-Hans, ZERO hreflang alternates, and replaces your-sub2api.example
	wDoc := httptest.NewRecorder()
	r.ServeHTTP(wDoc, httptest.NewRequest(http.MethodGet, "/docs/api", nil))
	require.Equal(t, http.StatusOK, wDoc.Code)
	docHTML := wDoc.Body.String()
	require.Contains(t, docHTML, `<html lang="zh-Hans">`)
	require.Contains(t, docHTML, `property="og:locale" content="zh_CN"`)
	require.Contains(t, docHTML, `<link rel="canonical" href="https://openmo.ai/docs/api" data-public-seo>`)
	require.NotContains(t, docHTML, `hreflang=`)
	require.NotContains(t, docHTML, `your-sub2api.example`)
	require.Contains(t, docHTML, `https://api.openmo.ai/v1/models`)
	require.Contains(t, docHTML, `YOUR_API_KEY`)

	// 9. BackendMode disables / -> 301 redirect
	backendMode = true
	seo.Invalidate()
	wBackend := httptest.NewRecorder()
	r.ServeHTTP(wBackend, httptest.NewRequest(http.MethodGet, "/", nil))
	require.Equal(t, http.StatusOK, wBackend.Code)
	require.Equal(t, "noindex", wBackend.Header().Get("X-Robots-Tag"))
}

func TestEmbeddedModelPlazaVisibleShellDescriptionsAndPreloads(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "OpenMo"}})
	require.NoError(t, err)

	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "claude-sonnet-4-5",
			Platform:        "anthropic",
			BillingMode:     "token",
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", nil, nil).WithModels(catalog)

	r := gin.New()
	r.Use(frontend.Middleware(seo.PageMetadata))

	const wantEnDesc = "Compare live unified AI API input, output, and cache token prices across public models — transparent 1:1 USD pay-as-you-go rates, real-time discounts, and Zero Data Retention."
	const wantZhDesc = "实时对比公开模型的统一 AI API 输入、输出与缓存 Token 单价，公开透明 1:1 美元按量计费与折扣倍率。"

	// English /model-plaza
	wEn := httptest.NewRecorder()
	r.ServeHTTP(wEn, httptest.NewRequest(http.MethodGet, "/model-plaza", nil))
	require.Equal(t, http.StatusOK, wEn.Code)
	enHTML := wEn.Body.String()
	require.Contains(t, enHTML, `<meta name="description" content="`+wantEnDesc+`" data-public-seo>`)
	require.Contains(t, enHTML, `<meta property="og:description" content="`+wantEnDesc+`" data-public-seo>`)
	require.Contains(t, enHTML, `<meta name="twitter:description" content="`+wantEnDesc+`" data-public-seo>`)
	require.Contains(t, enHTML, `"description":"`+wantEnDesc+`"`)
	// Immediately visible app shell (opacity:1, no 2s opacity:0 delay)
	require.Contains(t, enHTML, `<div id="app"><main data-ssr-seo="true" data-ssr-shell="model-plaza">`)
	require.Contains(t, enHTML, `main[data-ssr-seo="true"][data-ssr-shell="model-plaza"]{`)
	require.Contains(t, enHTML, `opacity:1`)
	require.NotContains(t, enHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, enHTML, `<h1>Model Market</h1>`)
	require.Contains(t, enHTML, `<p>`+wantEnDesc+`</p>`)
	require.Contains(t, enHTML, `href="/models/claude-sonnet-4-5"`)
	// Route JS modulepreload + route CSS preload + active English public locale modulepreload
	jsHref := matchRouteModulePreload(frontend.routePreloads, "/model-plaza")
	cssHref := matchRouteStylePreload(frontend.routeStylePreloads, "/model-plaza")
	enLocaleHref := frontend.localePreloads["en"]
	require.NotEmpty(t, jsHref)
	require.NotEmpty(t, cssHref)
	require.NotEmpty(t, enLocaleHref)
	require.Contains(t, enHTML, `<link rel="modulepreload" href="`+jsHref+`">`)
	require.Contains(t, enHTML, `<link rel="preload" as="style" href="`+cssHref+`" crossorigin>`)
	require.Contains(t, enHTML, `<link rel="modulepreload" href="`+enLocaleHref+`" crossorigin>`)

	// Simplified Chinese /model-plaza?lang=zh
	wZh := httptest.NewRecorder()
	r.ServeHTTP(wZh, httptest.NewRequest(http.MethodGet, "/model-plaza?lang=zh", nil))
	require.Equal(t, http.StatusOK, wZh.Code)
	zhHTML := wZh.Body.String()
	require.Contains(t, zhHTML, `<meta name="description" content="`+wantZhDesc+`" data-public-seo>`)
	require.Contains(t, zhHTML, `<meta property="og:description" content="`+wantZhDesc+`" data-public-seo>`)
	require.Contains(t, zhHTML, `<meta name="twitter:description" content="`+wantZhDesc+`" data-public-seo>`)
	require.Contains(t, zhHTML, `"description":"`+wantZhDesc+`"`)
	require.Contains(t, zhHTML, `<h1>模型市场</h1>`)
	require.Contains(t, zhHTML, `<p>`+wantZhDesc+`</p>`)
	zhLocaleHref := frontend.localePreloads["zh"]
	require.NotEmpty(t, zhLocaleHref)
	require.Contains(t, zhHTML, `<link rel="modulepreload" href="`+zhLocaleHref+`" crossorigin>`)
	require.NotContains(t, zhHTML, `<link rel="modulepreload" href="`+enLocaleHref+`" crossorigin>`)

	// Japanese /model-plaza?lang=ja preloads both ja and en fallback locale chunks
	wJa := httptest.NewRecorder()
	r.ServeHTTP(wJa, httptest.NewRequest(http.MethodGet, "/model-plaza?lang=ja", nil))
	require.Equal(t, http.StatusOK, wJa.Code)
	jaHTML := wJa.Body.String()
	jaLocaleHref := frontend.localePreloads["ja"]
	require.NotEmpty(t, jaLocaleHref)
	require.Contains(t, jaHTML, `<link rel="modulepreload" href="`+jaLocaleHref+`" crossorigin>`)
	require.Contains(t, jaHTML, `<link rel="modulepreload" href="`+enLocaleHref+`" crossorigin>`)

	// Other routes (e.g. /home) retain opacity:0 anti-FOUC behavior untouched
	wHome := httptest.NewRecorder()
	r.ServeHTTP(wHome, httptest.NewRequest(http.MethodGet, "/home", nil))
	require.Equal(t, http.StatusOK, wHome.Code)
	homeHTML := wHome.Body.String()
	require.Contains(t, homeHTML, `main[data-ssr-seo="true"]{opacity:0;animation:ssr-seo-reveal`)
	require.NotContains(t, homeHTML, `data-ssr-shell="model-plaza"`)
}

func TestEmbeddedDocsBlogAndModelDetailVisibleShellsAndCoverPreloads(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "OpenMo"}})
	require.NoError(t, err)

	pubTime := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	docs := &richDocsFixture{
		docsIndexFixture: &docsIndexFixture{
			articles: map[string]struct {
				title, desc string
				updatedAt   time.Time
			}{
				"api": {
					title:     "API 接入指南",
					desc:      "五分钟完成统一 AI API 网关接入。",
					updatedAt: pubTime,
				},
			},
		},
		markdown: map[string]string{
			"api": "## 简介\n\n配置你的 Base URL 即可调用全部模型。",
		},
	}
	coverPath := "/api/v1/blog/images/11111111-2222-3333-4444-555555555555"
	blog := &richBlogFixture{
		blogIndexFixture: &blogIndexFixture{
			published:   true,
			publishedAt: pubTime,
			updatedAt:   pubTime.Add(24 * time.Hour),
			cover:       coverPath,
			locale:      "en",
			translations: []service.BlogLanguageLink{
				{Locale: "zh", Slug: "first-api-call-zh"},
			},
		},
		title:    "First API Call Guide",
		markdown: "## Overview\n\nMake your first call cleanly.",
	}
	catalog := &modelCatalogFixture{
		models: []PublicModelCatalogEntry{{
			Name:            "claude-sonnet-4-5",
			Platform:        "anthropic",
			BillingMode:     "token",
			BaseInputPrice:  floatPtr(0.000003),
			InputPrice:      floatPtr(0.0000015),
			BaseOutputPrice: floatPtr(0.000015),
			OutputPrice:     floatPtr(0.0000075),
			CacheReadPrice:  floatPtr(0.00000015),
		}},
	}
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{
			SiteName:     "OpenMo",
			FrontendURL:  "https://openmo.ai",
			MarketPublic: true,
		}, nil
	}, "", docs, blog).WithModels(catalog)

	r := gin.New()
	r.Use(frontend.Middleware(seo.PageMetadata))

	getHTML := func(target string) string {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		require.Equal(t, http.StatusOK, w.Code, target)
		return w.Body.String()
	}

	// 1. /docs directory visible shell + route JS/CSS + locale preloads
	docsIndexHTML := getHTML("/docs")
	require.Contains(t, docsIndexHTML, `data-ssr-shell="docs"`)
	require.Contains(t, docsIndexHTML, `main[data-ssr-seo="true"][data-ssr-shell^="docs"]{`)
	require.NotContains(t, docsIndexHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, docsIndexHTML, `href="/docs/api"`)
	require.Contains(t, docsIndexHTML, `<link rel="modulepreload" href="`+matchRouteModulePreload(frontend.routePreloads, "/docs")+`">`)
	require.Contains(t, docsIndexHTML, `<link rel="preload" as="style" href="`+matchRouteStylePreload(frontend.routeStylePreloads, "/docs")+`" crossorigin>`)

	// 2. /docs/:slug Chinese doc detail visible shell + zh locale modulepreload
	docDetailHTML := getHTML("/docs/api")
	require.Contains(t, docDetailHTML, `data-ssr-shell="docs-detail"`)
	require.NotContains(t, docDetailHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, docDetailHTML, `<h1>API 接入指南</h1>`)
	require.Contains(t, docDetailHTML, `<h2>简介</h2>`)
	require.Contains(t, docDetailHTML, `<link rel="modulepreload" href="`+frontend.localePreloads["zh"]+`" crossorigin>`)

	// 3. /blog list visible shell + eager hero cover preload + <img>
	blogListHTML := getHTML("/blog")
	require.Contains(t, blogListHTML, `data-ssr-shell="blog"`)
	require.NotContains(t, blogListHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, blogListHTML, `<link rel="preload" as="image" href="`+coverPath+`" fetchpriority="high" data-public-seo>`)
	require.Contains(t, blogListHTML, `<img src="`+coverPath+`"`)
	require.Contains(t, blogListHTML, `loading="eager" decoding="sync" fetchpriority="high"`)
	require.Contains(t, blogListHTML, `<link rel="modulepreload" href="`+matchRouteModulePreload(frontend.routePreloads, "/blog")+`">`)

	// 4. /blog/:slug visible shell + hero cover preload + real clickable alternate-language <a> link
	blogPostHTML := getHTML("/blog/first-api-call")
	require.Contains(t, blogPostHTML, `data-ssr-shell="blog-post"`)
	require.NotContains(t, blogPostHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, blogPostHTML, `<link rel="preload" as="image" href="`+coverPath+`" fetchpriority="high" data-public-seo>`)
	require.Contains(t, blogPostHTML, `<img src="`+coverPath+`"`)
	require.Contains(t, blogPostHTML, `<a href="/blog/first-api-call-zh?lang=zh" hreflang="zh-Hans">简体中文</a>`)
	require.Contains(t, blogPostHTML, `<link rel="modulepreload" href="`+matchRouteModulePreload(frontend.routePreloads, "/blog/first-api-call")+`">`)

	// 5. /models/:modelId visible shell + pricing cards + route preloads
	modelHTML := getHTML("/models/claude-sonnet-4-5")
	require.Contains(t, modelHTML, `data-ssr-shell="model-detail"`)
	require.NotContains(t, modelHTML, `animation:ssr-seo-reveal`)
	require.Contains(t, modelHTML, `<h1>claude-sonnet-4-5 API Pricing &amp; Gateway</h1>`)
	require.Contains(t, modelHTML, `ssr-price-tile`)
	require.Contains(t, modelHTML, `<link rel="modulepreload" href="`+matchRouteModulePreload(frontend.routePreloads, "/models/claude-sonnet-4-5")+`">`)
	require.Contains(t, modelHTML, `<link rel="preload" as="style" href="`+matchRouteStylePreload(frontend.routeStylePreloads, "/models/claude-sonnet-4-5")+`" crossorigin>`)

	// 6. /pricing maps to model-plaza route preload
	require.Equal(t, matchRouteModulePreload(frontend.routePreloads, "/model-plaza"), matchRouteModulePreload(frontend.routePreloads, "/pricing"))

	// 7. Embedded blog cover static media emits Cache-Control so Vue hydration reuses preloaded image
	wCover := httptest.NewRecorder()
	r.ServeHTTP(wCover, httptest.NewRequest(http.MethodGet, "/blog-assets/default-cover.webp", nil))
	require.Equal(t, http.StatusOK, wCover.Code)
	require.Equal(t, publicMediaCacheControl, wCover.Header().Get("Cache-Control"))
}

func TestEmbeddedDownloadPublicPage(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{settings: map[string]string{"site_name": "OpenMo"}})
	require.NoError(t, err)
	seo := NewPublicSEO(func(context.Context) (PublicSEOSettings, error) {
		return PublicSEOSettings{SiteName: "OpenMo", FrontendURL: "https://gateway.example"}, nil
	}, "", nil, nil)
	router := gin.New()
	router.Use(frontend.Middleware(seo.PageMetadata))
	for _, path := range []string{"/download", "/download?lang=zh"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		require.Equal(t, http.StatusOK, w.Code)
		require.Empty(t, w.Header().Get("X-Robots-Tag"))
		body := w.Body.String()
		require.Contains(t, body, `rel="canonical" href="https://gateway.example`+path+`"`)
		require.Contains(t, body, `rel="modulepreload" href="/assets/DownloadView-`)
		require.Contains(t, body, `hreflang="x-default"`)
		require.NotContains(t, body, `name="robots" content="noindex"`)
	}
}
