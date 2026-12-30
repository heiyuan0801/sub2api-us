//go:build embed

package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	htmlpkg "html"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

const (
	// NonceHTMLPlaceholder is the placeholder for nonce in HTML script tags
	NonceHTMLPlaceholder = "__CSP_NONCE_VALUE__"
)

//go:embed all:dist
var frontendFS embed.FS

// PublicSettingsProvider is an interface to fetch public settings
type PublicSettingsProvider interface {
	GetPublicSettingsForInjection(ctx context.Context) (any, error)
}

// FrontendServer serves the embedded frontend with settings injection
type FrontendServer struct {
	distFS             fs.FS
	fileServer         http.Handler
	baseHTML           []byte
	cache              *HTMLCache
	staticCache        *compressedAssetCache
	routePreloads            map[string]string
	routeExtraModulePreloads map[string][]string
	routeStylePreloads       map[string]string
	routeExtraStylePreloads  map[string][]string
	localePreloads           map[string]string
	settings           PublicSettingsProvider
	overrideDir        string // local file override directory
}

// NewFrontendServer creates a new frontend server with settings injection
func NewFrontendServer(settingsProvider PublicSettingsProvider) (*FrontendServer, error) {
	distFS, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		return nil, err
	}

	// Read base HTML once
	file, err := distFS.Open("index.html")
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	baseHTML, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	cache := NewHTMLCache()
	cache.SetBaseHTML(baseHTML)

	return &FrontendServer{
		distFS:             distFS,
		fileServer:         http.FileServer(http.FS(distFS)),
		baseHTML:           baseHTML,
		cache:              cache,
		staticCache:        newCompressedAssetCache(),
		routePreloads:            scanRouteModulePreloads(distFS),
		routeExtraModulePreloads: scanRouteExtraModulePreloads(distFS),
		routeStylePreloads:       scanRouteStylePreloads(distFS),
		routeExtraStylePreloads:  scanRouteExtraStylePreloads(distFS),
		localePreloads:           scanLocaleModulePreloads(distFS),
		settings:           settingsProvider,
		overrideDir:        filepath.Join("data", "public"),
	}, nil
}

// InvalidateCache invalidates the HTML cache (call when settings change)
func (s *FrontendServer) InvalidateCache() {
	if s != nil && s.cache != nil {
		s.cache.Invalidate()
	}
}

// Middleware returns the Gin middleware handler
func (s *FrontendServer) Middleware(providers ...PageMetadataProvider) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Skip API routes (allow unauthenticated non-JSON GET/HEAD /models/:modelId through to SEO SPA when providers are active)
		if shouldBypassEmbeddedFrontendRequest(c.Request, len(providers) > 0) {
			c.Next()
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		serveSPA := func() {
			var meta *PageMetadata
			for _, provider := range providers {
				if value, ok := provider(c.Request); ok {
					meta = &value
					break
				}
			}
			if meta != nil && strings.HasPrefix(meta.RedirectURL, "/") && !strings.HasPrefix(meta.RedirectURL, "//") {
				status := meta.Status
				if status == 0 {
					status = http.StatusMovedPermanently
				}
				c.Redirect(status, meta.RedirectURL)
				c.Abort()
				return
			}
			s.serveIndexHTML(c, meta)
		}

		// For index.html, always serve with injected settings and SEO metadata
		if cleanPath == "index.html" {
			serveSPA()
			return
		}

		// Try local override first
		if s.tryServeOverride(c, cleanPath) {
			return
		}

		// Missing embedded files: return 404 + no-store for /assets/* so version
		// transitions never serve or cache index.html as a JS/CSS bundle.
		if !s.fileExists(cleanPath) {
			if isEmbeddedAssetPath(cleanPath) {
				serveMissingAsset(c)
				return
			}
			serveSPA()
			return
		}

		// Serve static files normally (compressible assets use in-memory br/gzip cache;
		// hashed assets get long-lived immutable cache headers).
		if s.staticCache.serve(c, s.distFS, cleanPath) {
			return
		}
		applyStaticAssetCacheHeaders(c.Writer.Header(), cleanPath)
		s.fileServer.ServeHTTP(c.Writer, c.Request)
		c.Abort()
	}
}

func (s *FrontendServer) fileExists(path string) bool {
	file, err := s.distFS.Open(path)
	if err != nil {
		return false
	}
	_ = file.Close()
	return true
}

// tryServeOverride checks if a local override file exists and serves it.
// Files in overrideDir take precedence over embedded files.
func (s *FrontendServer) tryServeOverride(c *gin.Context, cleanPath string) bool {
	if s.overrideDir == "" {
		return false
	}
	filePath := filepath.Join(s.overrideDir, filepath.Clean("/"+cleanPath))
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return false
	}
	c.File(filePath)
	c.Abort()
	return true
}

func (s *FrontendServer) serveIndexHTML(c *gin.Context, metadata ...*PageMetadata) {
	var meta *PageMetadata
	if len(metadata) > 0 {
		meta = metadata[0]
	}
	// The CSP middleware supplies this request's nonce, including for JSON-LD.
	nonce := middleware.GetNonceFromContext(c)
	serve := func(content []byte) {
		status := http.StatusOK
		applyHTMLNoCacheHeaders(c.Writer.Header())
		if meta != nil {
			if meta.Status != 0 {
				status = meta.Status
			}
			if meta.NoIndex {
				c.Header("X-Robots-Tag", "noindex")
			}
			content = injectPageMetadata(content, *meta, nonce)
		}
		if status == http.StatusOK && c.Request != nil && c.Request.URL != nil {
			if preloadHref := matchRouteModulePreload(s.routePreloads, c.Request.URL.Path); preloadHref != "" {
				content = injectModulePreload(content, preloadHref)
			}
			for _, extraJS := range matchRouteExtraPreloads(s.routeExtraModulePreloads, c.Request.URL.Path) {
				content = injectModulePreload(content, extraJS)
			}
			if styleHref := matchRouteStylePreload(s.routeStylePreloads, c.Request.URL.Path); styleHref != "" {
				content = injectStylePreload(content, styleHref)
			}
			for _, extraCSS := range matchRouteExtraPreloads(s.routeExtraStylePreloads, c.Request.URL.Path) {
				content = injectStylePreload(content, extraCSS)
			}
			if meta != nil && !meta.NoIndex {
				for _, localeHref := range matchLocaleModulePreloadsForLanguage(s.localePreloads, c.Request.URL.RawQuery, meta.Language) {
					content = injectModulePreloadCrossorigin(content, localeHref)
				}
			}
		}
		c.Data(status, "text/html; charset=utf-8", content)
		c.Abort()
	}
	// Check cache first
	cached := s.cache.Get()
	if cached != nil {
		// A matching ETag is only enough for 304 when the response has no
		// per-request nonce. Otherwise the browser would reuse HTML carrying a
		// stale nonce that no longer matches the CSP header of this request.
		if meta == nil && nonce == "" {
			if match := c.GetHeader("If-None-Match"); match == cached.ETag {
				applyHTMLNoCacheHeaders(c.Writer.Header())
				c.Status(http.StatusNotModified)
				c.Abort()
				return
			}
		}

		// Replace nonce placeholder with actual nonce before serving
		content := replaceNoncePlaceholder(cached.Content, nonce)

		if meta == nil {
			c.Header("ETag", cached.ETag)
		}
		serve(content)
		return
	}

	// Cache miss - fetch settings and render
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	settings, err := s.settings.GetPublicSettingsForInjection(ctx)
	if err != nil {
		// Fallback: serve without injection
		serve(s.baseHTML)
		return
	}

	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		// Fallback: serve without injection
		serve(s.baseHTML)
		return
	}

	rendered := s.injectSettings(settingsJSON)
	s.cache.Set(rendered, settingsJSON)

	// Replace nonce placeholder with actual nonce before serving
	content := replaceNoncePlaceholder(rendered, nonce)

	cached = s.cache.Get()
	if cached != nil && meta == nil {
		c.Header("ETag", cached.ETag)
	}
	serve(content)
}

func (s *FrontendServer) injectSettings(settingsJSON []byte) []byte {
	// Create the script tag to inject with nonce placeholder
	// The placeholder will be replaced with actual nonce at request time
	script := []byte(`<script nonce="` + NonceHTMLPlaceholder + `">window.__APP_CONFIG__=` + string(settingsJSON) + `;</script>`)

	// Inject before </head>
	headClose := []byte("</head>")
	result := bytes.Replace(s.baseHTML, headClose, append(script, headClose...), 1)

	// Apply custom branding before the browser paints the static defaults.
	result = injectSiteTitle(result, settingsJSON)
	result = injectSiteFavicon(result, settingsJSON)

	return result
}

// injectSiteFavicon replaces the static favicon with a configured, browser-safe image URL.
func injectSiteFavicon(html, settingsJSON []byte) []byte {
	var cfg struct {
		SiteLogo string `json:"site_logo"`
	}
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil {
		return html
	}

	logoURL := safeImageURL(cfg.SiteLogo)
	if logoURL == "" {
		return html
	}

	linkStart := bytes.Index(html, []byte(`<link rel="icon"`))
	if linkStart == -1 {
		return html
	}
	linkEndOffset := bytes.IndexByte(html[linkStart:], '>')
	if linkEndOffset == -1 {
		return html
	}
	linkEnd := linkStart + linkEndOffset + 1
	replacement := []byte(`<link rel="icon" href="` + htmlpkg.EscapeString(logoURL) + `" />`)

	var buf bytes.Buffer
	buf.Write(html[:linkStart])
	buf.Write(replacement)
	buf.Write(html[linkEnd:])
	return buf.Bytes()
}

func safeImageURL(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "/") && !strings.HasPrefix(trimmed, "//") {
		return trimmed
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "data:image/") {
		return trimmed
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ""
	}
	return trimmed
}

// injectSiteTitle replaces the static <title> in HTML with the configured site name.
// This ensures the browser tab shows the correct title before JS executes.
func injectSiteTitle(html, settingsJSON []byte) []byte {
	var cfg struct {
		SiteName string `json:"site_name"`
	}
	if err := json.Unmarshal(settingsJSON, &cfg); err != nil || cfg.SiteName == "" {
		return html
	}

	// Find and replace the existing <title>...</title>
	titleStart := bytes.Index(html, []byte("<title>"))
	titleEnd := bytes.Index(html, []byte("</title>"))
	if titleStart == -1 || titleEnd == -1 || titleEnd <= titleStart {
		return html
	}

	newTitle := []byte("<title>" + htmlpkg.EscapeString(cfg.SiteName) + " - AI API Gateway</title>")
	var buf bytes.Buffer
	buf.Write(html[:titleStart])
	buf.Write(newTitle)
	buf.Write(html[titleEnd+len("</title>"):])
	return buf.Bytes()
}

// replaceNoncePlaceholder replaces the nonce placeholder with actual nonce value
func replaceNoncePlaceholder(html []byte, nonce string) []byte {
	return bytes.ReplaceAll(html, []byte(NonceHTMLPlaceholder), []byte(nonce))
}

// ServeEmbeddedFrontend returns a middleware for serving embedded frontend
// This is the legacy function for backward compatibility when no settings provider is available
func ServeEmbeddedFrontend() gin.HandlerFunc {
	distFS, err := fs.Sub(frontendFS, "dist")
	if err != nil {
		panic("failed to get dist subdirectory: " + err.Error())
	}
	fileServer := http.FileServer(http.FS(distFS))
	staticCache := newCompressedAssetCache()
	overrideDir := filepath.Join("data", "public")

	return func(c *gin.Context) {
		path := c.Request.URL.Path

		if shouldBypassEmbeddedFrontend(path) {
			c.Next()
			return
		}

		cleanPath := strings.TrimPrefix(path, "/")
		if cleanPath == "" {
			cleanPath = "index.html"
		}

		if cleanPath != "index.html" {
			if tryServeOverrideFile(c, overrideDir, cleanPath) {
				return
			}
			if staticCache.serve(c, distFS, cleanPath) {
				return
			}
			if file, err := distFS.Open(cleanPath); err == nil {
				_ = file.Close()
				applyStaticAssetCacheHeaders(c.Writer.Header(), cleanPath)
				fileServer.ServeHTTP(c.Writer, c.Request)
				c.Abort()
				return
			}
			if isEmbeddedAssetPath(cleanPath) {
				serveMissingAsset(c)
				return
			}
		}

		serveIndexHTML(c, distFS)
	}
}

func serveMissingAsset(c *gin.Context) {
	c.Header("Cache-Control", missingAssetCacheControl)
	c.String(http.StatusNotFound, "asset not found")
	c.Abort()
}

// tryServeOverrideFile is a standalone version of tryServeOverride for legacy usage.
func tryServeOverrideFile(c *gin.Context, overrideDir, cleanPath string) bool {
	if overrideDir == "" {
		return false
	}
	filePath := filepath.Join(overrideDir, filepath.Clean("/"+cleanPath))
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return false
	}
	c.File(filePath)
	c.Abort()
	return true
}

func shouldBypassEmbeddedFrontendRequest(req *http.Request, hasSEOProvider bool) bool {
	if req == nil {
		return false
	}
	trimmed := strings.TrimSpace(req.URL.Path)
	if hasSEOProvider && strings.HasPrefix(trimmed, "/models/") && trimmed != "/models/" {
		// Authenticated gateway clients, non-GET/HEAD calls, and explicit JSON callers
		// must continue reaching the bare gateway API route GET /models/:model.
		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			return true
		}
		if hasGatewayAPIRequestMarkers(req) {
			return true
		}
		return false
	}
	return shouldBypassEmbeddedFrontend(trimmed)
}

func hasGatewayAPIRequestMarkers(req *http.Request) bool {
	if req.Header.Get("Authorization") != "" ||
		req.Header.Get("x-api-key") != "" ||
		req.Header.Get("x-goog-api-key") != "" ||
		req.Header.Get("api-key") != "" {
		return true
	}
	if q := req.URL.Query(); q.Has("key") || q.Has("client_version") {
		return true
	}
	accept := strings.ToLower(req.Header.Get("Accept"))
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func shouldBypassEmbeddedFrontend(path string) bool {
	trimmed := strings.TrimSpace(path)
	return strings.HasPrefix(trimmed, "/api/") ||
		trimmed == "/robots.txt" ||
		trimmed == "/sitemap.xml" ||
		trimmed == "/llms.txt" ||
		trimmed == "/llms-full.txt" ||
		trimmed == BlogRSSPath ||
		trimmed == "/.well-known/oauth-protected-resource" ||
		trimmed == "/.well-known/oauth-protected-resource/api/v1/mcp" ||
		trimmed == "/.well-known/oauth-authorization-server" ||
		trimmed == "/oauth/token" ||
		trimmed == "/oauth/revoke" ||
		strings.HasPrefix(trimmed, "/v1/") ||
		strings.HasPrefix(trimmed, "/v1beta/") ||
		strings.HasPrefix(trimmed, "/backend-api/") ||
		strings.HasPrefix(trimmed, "/antigravity/") ||
		strings.HasPrefix(trimmed, "/setup/") ||
		trimmed == "/health" ||
		trimmed == "/ingress-ready" ||
		trimmed == "/readyz" ||
		trimmed == "/models" ||
		strings.HasPrefix(trimmed, "/models/") ||
		trimmed == "/responses" ||
		strings.HasPrefix(trimmed, "/responses/") ||
		trimmed == "/chat/completions" ||
		trimmed == "/embeddings" ||
		trimmed == "/messages/count_tokens" ||
		trimmed == "/alpha/search" ||
		trimmed == "/web_search" ||
		trimmed == "/x_search" ||
		trimmed == "/tts" ||
		trimmed == "/stt" ||
		trimmed == "/realtime" ||
		trimmed == "/custom-voices" ||
		strings.HasPrefix(trimmed, "/custom-voices/") ||
		trimmed == "/contents/generations/tasks" ||
		strings.HasPrefix(trimmed, "/contents/generations/tasks/") ||
		trimmed == "/v3/contents/generations/tasks" ||
		strings.HasPrefix(trimmed, "/v3/contents/generations/tasks/") ||
		strings.HasPrefix(trimmed, "/images/") ||
		trimmed == "/videos" ||
		strings.HasPrefix(trimmed, "/videos/")
}

func serveIndexHTML(c *gin.Context, fsys fs.FS) {
	file, err := fsys.Open("index.html")
	if err != nil {
		c.String(http.StatusNotFound, "Frontend not found")
		c.Abort()
		return
	}
	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(file)
	if err != nil {
		c.String(http.StatusInternalServerError, "Failed to read index.html")
		c.Abort()
		return
	}

	applyHTMLNoCacheHeaders(c.Writer.Header())
	c.Data(http.StatusOK, "text/html; charset=utf-8", content)
	c.Abort()
}

func HasEmbeddedFrontend() bool {
	_, err := frontendFS.ReadFile("dist/index.html")
	return err == nil
}
