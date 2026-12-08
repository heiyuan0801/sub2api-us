//go:build embed

package web

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/andybalholm/brotli"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func decompressEmbeddedBody(t *testing.T, encoding string, raw []byte) []byte {
	t.Helper()
	switch encoding {
	case "br":
		out, err := io.ReadAll(brotli.NewReader(bytes.NewReader(raw)))
		require.NoError(t, err)
		return out
	case "gzip":
		gr, err := gzip.NewReader(bytes.NewReader(raw))
		require.NoError(t, err)
		defer func() { _ = gr.Close() }()
		out, err := io.ReadAll(gr)
		require.NoError(t, err)
		return out
	default:
		return raw
	}
}

func findEmbeddedAssetByExt(t *testing.T, distFS fs.FS, ext string) string {
	t.Helper()
	entries, err := fs.ReadDir(distFS, "assets")
	require.NoError(t, err)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		candidate := "assets/" + name
		if strings.HasSuffix(name, ext) && isFingerprintedEmbeddedAssetPath(candidate) {
			info, statErr := entry.Info()
			require.NoError(t, statErr)
			if info.Size() >= 512 {
				return candidate
			}
		}
	}
	t.Fatalf("no embedded fingerprinted asset found with ext %s", ext)
	return ""
}

func TestEmbeddedStaticAssets_BrotliGzipAndNoBinaryDoubleCompression(t *testing.T) {
	server, err := NewFrontendServer(&mockSettingsProvider{
		settings: map[string]string{"site_name": "Brand"},
	})
	require.NoError(t, err)

	jsAsset := findEmbeddedAssetByExt(t, server.distFS, ".js")
	cssAsset := findEmbeddedAssetByExt(t, server.distFS, ".css")
	rawJS, err := fs.ReadFile(server.distFS, jsAsset)
	require.NoError(t, err)
	rawCSS, err := fs.ReadFile(server.distFS, cssAsset)
	require.NoError(t, err)
	rawPNG, err := fs.ReadFile(server.distFS, "og-default.png")
	require.NoError(t, err)

	router := gin.New()
	router.Use(middleware.Compress())
	router.Use(server.Middleware())

	for _, asset := range []struct {
		name string
		path string
		raw  []byte
		ct   string
	}{
		{"js", jsAsset, rawJS, "text/javascript"},
		{"css", cssAsset, rawCSS, "text/css"},
	} {
		t.Run(asset.name+"_brotli", func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/"+asset.path, nil)
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "br", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, staticAssetsCacheControl, w.Header().Get("Cache-Control"))
			assert.Contains(t, w.Header().Get("Content-Type"), asset.ct)
			assert.Equal(t, strconv.Itoa(w.Body.Len()), w.Header().Get("Content-Length"))
			assert.Less(t, w.Body.Len(), len(asset.raw))
			assert.Equal(t, asset.raw, decompressEmbeddedBody(t, "br", w.Body.Bytes()))
		})

		t.Run(asset.name+"_gzip", func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/"+asset.path, nil)
			req.Header.Set("Accept-Encoding", "gzip")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, staticAssetsCacheControl, w.Header().Get("Cache-Control"))
			assert.Contains(t, w.Header().Get("Content-Type"), asset.ct)
			assert.Equal(t, strconv.Itoa(w.Body.Len()), w.Header().Get("Content-Length"))
			assert.Less(t, w.Body.Len(), len(asset.raw))
			assert.Equal(t, asset.raw, decompressEmbeddedBody(t, "gzip", w.Body.Bytes()))
		})

		t.Run(asset.name+"_identity", func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/"+asset.path, nil)
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Empty(t, w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, staticAssetsCacheControl, w.Header().Get("Cache-Control"))
			assert.Equal(t, asset.raw, w.Body.Bytes())
		})

		t.Run(asset.name+"_head_br", func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodHead, "/"+asset.path, nil)
			req.Header.Set("Accept-Encoding", "br, gzip")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "br", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, staticAssetsCacheControl, w.Header().Get("Cache-Control"))
			cl, convErr := strconv.Atoi(w.Header().Get("Content-Length"))
			require.NoError(t, convErr)
			assert.Greater(t, cl, 0)
			assert.Empty(t, w.Body.Bytes())
		})
	}

	t.Run("png_not_compressed", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/og-default.png", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, w.Header().Get("Content-Encoding"))
		assert.Equal(t, rawPNG, w.Body.Bytes())
	})

	t.Run("woff2_not_compressed_in_static_cache", func(t *testing.T) {
		syntheticFS := fstest.MapFS{
			"assets/inter-AbCd1234.woff2": &fstest.MapFile{
				Data: bytes.Repeat([]byte("font-binary-payload-"), 100),
			},
		}
		cache := newCompressedAssetCache()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/assets/inter-AbCd1234.woff2", nil)
		c.Request.Header.Set("Accept-Encoding", "br, gzip")

		served := cache.serve(c, syntheticFS, "assets/inter-AbCd1234.woff2")
		assert.False(t, served)
		assert.Empty(t, w.Header().Get("Content-Encoding"))
	})

	t.Run("concurrent_static_cache_access", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 0; i < 16; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				enc := "br, gzip"
				wantEnc := "br"
				if idx%2 == 1 {
					enc = "gzip"
					wantEnc = "gzip"
				}
				w := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "/"+jsAsset, nil)
				req.Header.Set("Accept-Encoding", enc)
				router.ServeHTTP(w, req)
				assert.Equal(t, http.StatusOK, w.Code)
				assert.Equal(t, wantEnc, w.Header().Get("Content-Encoding"))
			}(i)
		}
		wg.Wait()
	})
}

func TestEmbeddedHTML_CompressionBfcacheAndRouteModulePreload(t *testing.T) {
	frontend, err := NewFrontendServer(&mockSettingsProvider{
		settings: map[string]string{
			"site_name": "Sub2API",
			"site_logo": "/logo.svg",
		},
	})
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
			SiteName:     "Sub2API",
			SiteLogo:     "/logo.svg",
			FrontendURL:  "https://gateway.example",
			MarketPublic: true,
		}, nil
	}, "", docs, blog).WithModels(catalog)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(middleware.CSPNonceKey, "req-nonce-123")
		c.Next()
	})
	router.Use(middleware.Compress())
	router.Use(frontend.Middleware(seo.PageMetadata))
	router.GET("/sitemap.xml", gin.WrapF(seo.Sitemap))
	router.GET("/llms.txt", gin.WrapF(seo.LLMsTxt))
	router.GET("/llms-full.txt", gin.WrapF(seo.LLMsFullTxt))
	router.GET("/robots.txt", gin.WrapF(seo.Robots))
	router.GET(BlogRSSPath, gin.WrapF(BlogRSS(
		stubBlogFeedSettings{},
		func(context.Context) ([]service.BlogSummary, error) {
			return []service.BlogSummary{{
				ID:          1,
				Slug:        "first-api-call",
				Title:       "First API Call",
				Description: strings.Repeat("Make your first unified API call with lower latency. ", 12),
				PublishedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			}}, nil
		},
	)))
	router.GET("/api/v1/settings/public", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"site_name": "Sub2API",
			"features":  strings.Repeat("public-settings-payload-", 40),
		})
	})

	t.Run("root_redirects_301_to_home", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/?lang=zh", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusMovedPermanently, w.Code)
		assert.Equal(t, "/home?lang=zh", w.Header().Get("Location"))
	})

	routeCases := []struct {
		path           string
		expectedPrefix string
	}{
		{"/home", "HomeView-"},
		{"/model-plaza", "ModelPlazaView-"},
		{"/models/claude-sonnet-4-5", "ModelDetailView-"},
		{"/quickstart", "QuickstartView-"},
		{"/docs", "DocsView-"},
		{"/docs/quickstart", "DocsView-"},
		{"/blog", "BlogIndexView-"},
		{"/blog/first-api-call", "BlogArticleView-"},
	}

	for _, tc := range routeCases {
		t.Run("modulepreload_and_br_"+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Accept-Encoding", "br, gzip")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "br", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, "private, no-cache, must-revalidate", w.Header().Get("Cache-Control"))
			assert.NotContains(t, w.Header().Get("Cache-Control"), "no-store")
			assert.Equal(t, "no-store", w.Header().Get("CDN-Cache-Control"))
			assert.Equal(t, "no-store", w.Header().Get("Surrogate-Control"))

			htmlBody := string(decompressEmbeddedBody(t, "br", w.Body.Bytes()))
			expectedHref := matchRouteModulePreload(frontend.routePreloads, tc.path)
			require.NotEmpty(t, expectedHref, "expected route preload for %s", tc.path)
			assert.True(t, strings.HasPrefix(expectedHref, "/assets/"+tc.expectedPrefix), "href=%s", expectedHref)
			assert.True(t, strings.HasSuffix(expectedHref, ".js"), "href=%s", expectedHref)
			// Verify preloaded chunk actually exists in distFS.
			assert.True(t, frontend.fileExists(strings.TrimPrefix(expectedHref, "/")), "chunk missing from distFS: %s", expectedHref)
			assert.Contains(t, htmlBody, `<link rel="modulepreload" href="`+expectedHref+`">`)
		})
	}

	t.Run("404_page_does_not_inject_route_modulepreload", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/models/does-not-exist", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusNotFound, w.Code)
		assert.Equal(t, "private, no-cache, must-revalidate", w.Header().Get("Cache-Control"))
		htmlBody := string(decompressEmbeddedBody(t, w.Header().Get("Content-Encoding"), w.Body.Bytes()))
		assert.NotContains(t, htmlBody, `rel="modulepreload"`)
	})

	t.Run("sitemap_llms_rss_and_public_settings_compressed", func(t *testing.T) {
		for _, tc := range []struct {
			path     string
			contains string
		}{
			{"/sitemap.xml", "https://gateway.example/model-plaza"},
			{"/llms.txt", "# Sub2API"},
			{"/llms-full.txt", "# Sub2API — Complete Reference (llms-full.txt)"},
			{BlogRSSPath, "First API Call"},
			{"/api/v1/settings/public", `"site_name":"Sub2API"`},
		} {
			for _, enc := range []string{"br", "gzip"} {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, tc.path, nil)
				req.Header.Set("Accept-Encoding", enc)
				router.ServeHTTP(w, req)

				require.Equal(t, http.StatusOK, w.Code, "%s (%s)", tc.path, enc)
				assert.Equal(t, enc, w.Header().Get("Content-Encoding"), "%s (%s)", tc.path, enc)
				assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding", "%s (%s)", tc.path, enc)
				decoded := string(decompressEmbeddedBody(t, enc, w.Body.Bytes()))
				assert.Contains(t, decoded, tc.contains, "%s (%s)", tc.path, enc)
			}
		}
	})
}

type stubBlogFeedSettings struct{}

func (stubBlogFeedSettings) GetPublicSettings(context.Context) (*service.PublicSettings, error) {
	return &service.PublicSettings{SiteName: "Sub2API"}, nil
}

func (stubBlogFeedSettings) GetFrontendURL(context.Context) string {
	return "https://gateway.example"
}
