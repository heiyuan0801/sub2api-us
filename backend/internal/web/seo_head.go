//go:build embed

package web

import (
	"bytes"
	"fmt"
	"html"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

var htmlLangAttribute = regexp.MustCompile(`\blang="[^"]*"`)

var routePreloadChunkPrefixes = []struct {
	routeKey string
	prefix   string
}{
	{routeKey: "home", prefix: "HomeView"},
	{routeKey: "model-plaza", prefix: "ModelPlazaView"},
	{routeKey: "subscription-pricing", prefix: "SubscriptionPricingView"},
	{routeKey: "model-detail", prefix: "ModelDetailView"},
	{routeKey: "provider-pricing", prefix: "ProviderPricingView"},
	{routeKey: "quickstart", prefix: "QuickstartView"},
	{routeKey: "download", prefix: "DownloadView"},
	{routeKey: "docs", prefix: "DocsView"},
	{routeKey: "blog-index", prefix: "BlogIndexView"},
	{routeKey: "blog-article", prefix: "BlogArticleView"},
}

var localePreloadChunkPrefixes = []struct {
	langCode string
	prefix   string
}{
	{langCode: "en", prefix: "locale-public-en"},
	{langCode: "zh", prefix: "locale-public-zh"},
	{langCode: "zh-TW", prefix: "locale-public-zh-TW"},
	{langCode: "ja", prefix: "locale-public-ja"},
	{langCode: "ko", prefix: "locale-public-ko"},
	{langCode: "es", prefix: "locale-public-es"},
	{langCode: "fr", prefix: "locale-public-fr"},
	{langCode: "de", prefix: "locale-public-de"},
	{langCode: "pt-BR", prefix: "locale-public-pt-BR"},
}

var routeExtraStyleChunkPrefixes = map[string][]string{
	"docs":         {"DocsMarkdown"},
	"blog-index":   {"blogEditorial"},
	"blog-article": {"blogEditorial", "DocsMarkdown"},
	"model-detail": {"PlazaModelOverview"},
}

var routeExtraModuleChunkPrefixes = map[string][]string{
	"docs":         {"DocsMarkdown.vue_vue_type_style_index_0_lang"},
	"blog-article": {"DocsMarkdown.vue_vue_type_style_index_0_lang"},
}

var ssrPreloadImageAttrPattern = regexp.MustCompile(`\bdata-ssr-preload-image="([^"]+)"`)

// scanRouteModulePreloads scans dist/assets once on startup and maps public route
// keys to their fingerprinted JS chunk hrefs (e.g. "/assets/HomeView-xxxx.js").
func scanRouteModulePreloads(distFS fs.FS) map[string]string {
	return scanRouteAssetPreloads(distFS, ".js")
}

// scanRouteStylePreloads scans dist/assets once on startup and maps public route
// keys to their fingerprinted CSS chunk hrefs (e.g. "/assets/ModelPlazaView-xxxx.css").
func scanRouteStylePreloads(distFS fs.FS) map[string]string {
	return scanRouteAssetPreloads(distFS, ".css")
}

// scanRouteExtraStylePreloads scans dist/assets for secondary CSS chunks imported
// synchronously by public routes (e.g. blogEditorial.css, DocsMarkdown.css).
func scanRouteExtraStylePreloads(distFS fs.FS) map[string][]string {
	return scanRouteMultiAssetPreloads(distFS, routeExtraStyleChunkPrefixes, ".css")
}

// scanRouteExtraModulePreloads scans dist/assets for secondary JS chunks imported
// synchronously by public routes (e.g. DocsMarkdown JS chunk).
func scanRouteExtraModulePreloads(distFS fs.FS) map[string][]string {
	return scanRouteMultiAssetPreloads(distFS, routeExtraModuleChunkPrefixes, ".js")
}

func scanRouteMultiAssetPreloads(distFS fs.FS, routePrefixes map[string][]string, ext string) map[string][]string {
	if distFS == nil || len(routePrefixes) == 0 {
		return nil
	}
	entries, err := fs.ReadDir(distFS, "assets")
	if err != nil {
		return nil
	}
	byPrefix := make(map[string]string)
	for _, prefixes := range routePrefixes {
		for _, prefix := range prefixes {
			byPrefix[prefix] = ""
		}
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ext) {
			continue
		}
		for prefix, existing := range byPrefix {
			if existing != "" {
				continue
			}
			if isRouteAssetFilename(name, prefix, ext) {
				byPrefix[prefix] = "/assets/" + name
				break
			}
		}
	}
	result := make(map[string][]string, len(routePrefixes))
	for routeKey, prefixes := range routePrefixes {
		for _, prefix := range prefixes {
			if href := byPrefix[prefix]; href != "" {
				result[routeKey] = append(result[routeKey], href)
			}
		}
	}
	return result
}

func scanRouteAssetPreloads(distFS fs.FS, ext string) map[string]string {
	if distFS == nil {
		return nil
	}
	entries, err := fs.ReadDir(distFS, "assets")
	if err != nil {
		return nil
	}

	preloads := make(map[string]string, len(routePreloadChunkPrefixes))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ext) {
			continue
		}
		for _, spec := range routePreloadChunkPrefixes {
			if _, exists := preloads[spec.routeKey]; exists {
				continue
			}
			if isRouteAssetFilename(name, spec.prefix, ext) {
				preloads[spec.routeKey] = "/assets/" + name
				break
			}
		}
	}
	return preloads
}

// scanLocaleModulePreloads scans dist/assets once on startup and maps public locale
// codes (e.g. "en", "zh", "ja") to their fingerprinted public locale JS chunk hrefs.
func scanLocaleModulePreloads(distFS fs.FS) map[string]string {
	if distFS == nil {
		return nil
	}
	entries, err := fs.ReadDir(distFS, "assets")
	if err != nil {
		return nil
	}

	preloads := make(map[string]string, len(localePreloadChunkPrefixes))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".js") {
			continue
		}
		for _, spec := range localePreloadChunkPrefixes {
			if _, exists := preloads[spec.langCode]; exists {
				continue
			}
			if isRouteAssetFilename(name, spec.prefix, ".js") {
				preloads[spec.langCode] = "/assets/" + name
				break
			}
		}
	}
	return preloads
}

func isRouteChunkFilename(filename, prefix string) bool {
	return isRouteAssetFilename(filename, prefix, ".js")
}

func isRouteAssetFilename(filename, prefix, ext string) bool {
	if !strings.HasPrefix(filename, prefix+"-") || !strings.HasSuffix(filename, ext) {
		return false
	}
	hash := strings.TrimSuffix(strings.TrimPrefix(filename, prefix+"-"), ext)
	if len(hash) == 0 {
		return false
	}
	for _, char := range hash {
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '-' {
			continue
		}
		return false
	}
	return true
}

func routePreloadKey(requestPath string) string {
	clean := strings.TrimRight(strings.TrimSpace(requestPath), "/")
	switch {
	case clean == "", clean == "/home", clean == "/index.html":
		return "home"
	case clean == "/model-plaza", clean == "/model-market", clean == "/pricing":
		return "model-plaza"
	case clean == "/plans", clean == "/subscription-pricing":
		return "subscription-pricing"
	case strings.HasPrefix(clean, "/pricing/") && len(clean) > len("/pricing/"):
		return "provider-pricing"
	case strings.HasPrefix(clean, "/models/") && len(clean) > len("/models/"):
		return "model-detail"
	case clean == seoDownloadPath:
		return "download"
	case clean == "/quickstart":
		return "quickstart"
	case clean == "/docs" || (strings.HasPrefix(clean, "/docs/") && clean != seoBatchImageDocPath):
		return "docs"
	case clean == "/blog":
		return "blog-index"
	case strings.HasPrefix(clean, "/blog/") && len(clean) > len("/blog/"):
		return "blog-article"
	default:
		return ""
	}
}

// matchRouteModulePreload resolves the preloaded JS chunk href for a public route path.
func matchRouteModulePreload(preloads map[string]string, requestPath string) string {
	if len(preloads) == 0 {
		return ""
	}
	return preloads[routePreloadKey(requestPath)]
}

// matchRouteStylePreload resolves the preloaded CSS chunk href for a public route path.
func matchRouteStylePreload(preloads map[string]string, requestPath string) string {
	if len(preloads) == 0 {
		return ""
	}
	return preloads[routePreloadKey(requestPath)]
}

// matchRouteExtraPreloads resolves additional preloaded chunk hrefs for a public route path.
func matchRouteExtraPreloads(preloads map[string][]string, requestPath string) []string {
	if len(preloads) == 0 {
		return nil
	}
	return preloads[routePreloadKey(requestPath)]
}

// matchLocaleModulePreloads resolves the public locale JS chunk href(s) needed by the
// URL-deterministic language on a public SEO route.
func matchLocaleModulePreloads(preloads map[string]string, rawQuery string) []string {
	return matchLocaleModulePreloadsForLanguage(preloads, rawQuery, "")
}

// matchLocaleModulePreloadsForLanguage resolves the public locale JS chunk href(s) needed by
// either the explicit ?lang= query parameter or the page's resolved content language tag.
func matchLocaleModulePreloadsForLanguage(preloads map[string]string, rawQuery, pageLangTag string) []string {
	if len(preloads) == 0 {
		return nil
	}
	lang, _ := seoRequestLanguage(rawQuery)
	if rawQuery == "" && pageLangTag != "" {
		for _, candidate := range seoLanguages {
			if candidate.tag == pageLangTag || candidate.code == pageLangTag {
				lang = candidate
				break
			}
		}
	}
	var hrefs []string
	if href := preloads[lang.code]; href != "" {
		hrefs = append(hrefs, href)
	}
	// Non-split locales (zh-TW, ja, ko, es, fr, de, pt-BR) load English fallback in parallel.
	if lang.code != "en" && lang.code != "zh" {
		if fallback := preloads["en"]; fallback != "" {
			hrefs = append(hrefs, fallback)
		}
	}
	return hrefs
}

func extractSSRPreloadImage(bodyHTML string) string {
	matches := ssrPreloadImageAttrPattern.FindStringSubmatch(bodyHTML)
	if len(matches) < 2 {
		return ""
	}
	raw := strings.TrimSpace(html.UnescapeString(matches[1]))
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return raw
	}
	return seoSiteURL(raw)
}

// injectModulePreload injects a <link rel="modulepreload"> hint into <head>
// so the browser downloads the route's JS chunk in parallel with index.js.
func injectModulePreload(page []byte, href string) []byte {
	if href == "" {
		return page
	}
	escaped := html.EscapeString(href)
	tag := `<link rel="modulepreload" href="` + escaped + `">`
	if bytes.Contains(page, []byte(tag)) {
		return page
	}
	return bytes.Replace(page, []byte("</head>"), []byte(tag+"</head>"), 1)
}

// injectModulePreloadCrossorigin injects a CORS-matched <link rel="modulepreload" ... crossorigin>
// hint into <head> for dynamically imported locale chunks.
func injectModulePreloadCrossorigin(page []byte, href string) []byte {
	if href == "" {
		return page
	}
	escaped := html.EscapeString(href)
	tag := `<link rel="modulepreload" href="` + escaped + `" crossorigin>`
	if bytes.Contains(page, []byte(tag)) {
		return page
	}
	return bytes.Replace(page, []byte("</head>"), []byte(tag+"</head>"), 1)
}

// injectStylePreload injects a <link rel="preload" as="style" ... crossorigin> hint into <head>
// so the browser downloads the route's CSS chunk in parallel with index.js and index.css.
func injectStylePreload(page []byte, href string) []byte {
	if href == "" {
		return page
	}
	escaped := html.EscapeString(href)
	tag := `<link rel="preload" as="style" href="` + escaped + `" crossorigin>`
	if bytes.Contains(page, []byte(tag)) {
		return page
	}
	return bytes.Replace(page, []byte("</head>"), []byte(tag+"</head>"), 1)
}

func injectPageMetadata(page []byte, meta PageMetadata, nonce string) []byte {
	if meta.Title != "" {
		start, end := bytes.Index(page, []byte("<title>")), bytes.Index(page, []byte("</title>"))
		if start >= 0 && end > start {
			page = bytes.Join([][]byte{page[:start+len("<title>")], []byte(html.EscapeString(meta.Title)), page[end:]}, nil)
		}
	}

	if meta.Language != "" {
		start := bytes.Index(page, []byte("<html"))
		if start >= 0 {
			end := start + bytes.IndexByte(page[start:], '>')
			if end > start {
				tag := page[start:end]
				value := []byte(`lang="` + html.EscapeString(meta.Language) + `"`)
				if htmlLangAttribute.Match(tag) {
					tag = htmlLangAttribute.ReplaceAllLiteral(tag, value)
				} else {
					tag = append(append(bytes.Clone(tag), ' '), value...)
				}
				page = bytes.Join([][]byte{page[:start], tag, page[end:]}, nil)
			}
		}
	}

	var tags strings.Builder
	writeSEOMeta(&tags, "name", "public-site-origin", meta.SiteURL)
	writeSEOMeta(&tags, "name", "description", meta.Description)
	if meta.NoIndex {
		writeSEOMeta(&tags, "name", "robots", "noindex")
	}
	if meta.Canonical != "" {
		fmt.Fprintf(&tags, `<link rel="canonical" href="%s" data-public-seo>`, html.EscapeString(meta.Canonical))
	}
	for _, alternate := range meta.Alternates {
		fmt.Fprintf(&tags, `<link rel="alternate" hreflang="%s" href="%s" data-public-seo>`,
			html.EscapeString(alternate.Lang), html.EscapeString(alternate.URL))
	}
	if meta.RSSURL != "" {
		fmt.Fprintf(&tags, `<link rel="alternate" type="application/rss+xml" title="Blog RSS" href="%s" data-public-seo>`,
			html.EscapeString(meta.RSSURL))
	}
	if graph := meta.OpenGraph; graph != nil {
		writeSEOMeta(&tags, "property", "og:type", graph.Type)
		writeSEOMeta(&tags, "property", "og:title", meta.Title)
		writeSEOMeta(&tags, "property", "og:description", meta.Description)
		writeSEOMeta(&tags, "property", "og:url", meta.Canonical)
		writeSEOMeta(&tags, "property", "og:site_name", graph.SiteName)
		writeSEOMeta(&tags, "property", "og:locale", graph.Locale)
		writeSEOMeta(&tags, "property", "og:image", graph.Image)
		if graph.Image != "" && graph.ImageWidth > 0 && graph.ImageHeight > 0 {
			writeSEOMeta(&tags, "property", "og:image:width", strconv.Itoa(graph.ImageWidth))
			writeSEOMeta(&tags, "property", "og:image:height", strconv.Itoa(graph.ImageHeight))
		}
		card := "summary"
		if graph.LargeImage && graph.Image != "" {
			card = "summary_large_image"
		}
		writeSEOMeta(&tags, "name", "twitter:card", card)
		writeSEOMeta(&tags, "name", "twitter:title", meta.Title)
		writeSEOMeta(&tags, "name", "twitter:description", meta.Description)
		writeSEOMeta(&tags, "name", "twitter:image", graph.Image)
	}
	if meta.BodyHTML != "" && !meta.NoIndex {
		if preloadImg := extractSSRPreloadImage(meta.BodyHTML); preloadImg != "" {
			fmt.Fprintf(&tags, `<link rel="preload" as="image" href="%s" fetchpriority="high" data-public-seo>`,
				html.EscapeString(preloadImg))
		}
	}
	if len(meta.Structured) > 0 {
		fmt.Fprintf(&tags, `<script id="public-seo-jsonld" type="application/ld+json" nonce="%s" data-public-seo>%s</script>`,
			html.EscapeString(nonce), meta.Structured)
	}
	if meta.BodyHTML != "" && !meta.NoIndex {
		switch {
		case strings.Contains(meta.BodyHTML, `data-ssr-shell="model-plaza"`):
			// Render the pixel-matched /model-plaza app shell immediately visible so
			// First Paint locks mobile/desktop LCP with zero layout shift on Vue mount.
			tags.WriteString(ssrModelPlazaStyleTag)
		case strings.Contains(meta.BodyHTML, `data-ssr-shell="docs"`),
			strings.Contains(meta.BodyHTML, `data-ssr-shell="docs-detail"`):
			tags.WriteString(ssrDocsStyleTag)
		case strings.Contains(meta.BodyHTML, `data-ssr-shell="blog"`),
			strings.Contains(meta.BodyHTML, `data-ssr-shell="blog-post"`):
			tags.WriteString(ssrBlogStyleTag)
		case strings.Contains(meta.BodyHTML, `data-ssr-shell="model-detail"`):
			tags.WriteString(ssrModelDetailStyleTag)
		default:
			// Prevent a flash of unstyled SSR SEO text while the SPA bundle mounts,
			// while keeping the full semantic DOM intact for crawlers and revealing
			// cleanly styled content if JS is disabled or slow to boot.
			tags.WriteString(ssrSEOBodyStyleTag)
		}
	}
	page = bytes.Replace(page, []byte("</head>"), []byte(tags.String()+"</head>"), 1)
	if meta.BodyHTML != "" && !meta.NoIndex {
		page = bytes.Replace(page, []byte(`<div id="app"></div>`), []byte(`<div id="app">`+meta.BodyHTML+`</div>`), 1)
	}
	return page
}

const ssrSEOBodyStyleTag = `<style data-public-seo>` +
	`main[data-ssr-seo="true"]{opacity:0;animation:ssr-seo-reveal .2s ease 2s forwards;max-width:760px;margin:0 auto;padding:56px 24px;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif;line-height:1.65;color:#18181b}` +
	`main[data-ssr-seo="true"] h1{font-size:1.75rem;line-height:1.25;margin:0 0 12px}` +
	`main[data-ssr-seo="true"] h2{font-size:1.125rem;margin:28px 0 10px}` +
	`main[data-ssr-seo="true"] a{color:#059669;text-decoration:none}` +
	`main[data-ssr-seo="true"] nav ul{display:flex;flex-wrap:wrap;gap:8px 16px;list-style:none;padding:0;margin:24px 0 0;font-size:.875rem}` +
	`@keyframes ssr-seo-reveal{to{opacity:1}}` +
	`@media (prefers-color-scheme:dark){main[data-ssr-seo="true"]{color:#e4e4e7}main[data-ssr-seo="true"] a{color:#34d399}}` +
	`</style>` +
	`<noscript><style data-public-seo>main[data-ssr-seo="true"]{opacity:1!important;animation:none!important}</style></noscript>`

const ssrModelPlazaStyleTag = `<style data-public-seo>` +
	`main[data-ssr-seo="true"][data-ssr-shell="model-plaza"]{--surface:#ffffff;--ink:#1d2129;--muted:#4e5969;--line:#e5e8ef;--soft:#f2f5fa;--canvas:#f2f5fa;--accent:#165dff;opacity:1;min-height:100vh;margin:0;padding:0;background:var(--canvas);color:var(--ink);font-family:var(--font-body,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif)}` +
	`main[data-ssr-shell="model-plaza"],main[data-ssr-shell="model-plaza"] *{box-sizing:border-box}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-header{position:sticky;top:0;z-index:40;border-bottom:1px solid rgb(228 228 231 / 80%);background:rgb(255 255 255 / 80%);color:#09090b;backdrop-filter:blur(12px)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-header-inner{max-width:1280px;margin:0 auto;display:flex;height:56px;align-items:center;justify-content:space-between;gap:16px;padding:0 16px}` +
	`@media (min-width:640px){main[data-ssr-shell="model-plaza"] .ssr-plaza-header-inner{padding:0 24px}}` +
	`@media (min-width:1024px){main[data-ssr-shell="model-plaza"] .ssr-plaza-header-inner{padding:0 32px}}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-brand{display:inline-flex;min-width:0;align-items:center;gap:10px;font-size:15px;font-weight:600;letter-spacing:-.025em;color:#09090b;text-decoration:none}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-brand-mark{width:24px;height:24px;flex:none;border-radius:6px;background:var(--soft);border:1px solid var(--line)}` +
	`main[data-ssr-shell="model-plaza"] .model-catalog{color:var(--ink);background:var(--canvas)}` +
	`main[data-ssr-shell="model-plaza"] .catalog-page{max-width:1380px;margin:0 auto;padding:clamp(28px,4vw,52px) 32px 56px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-hero{margin-bottom:18px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-intro{display:flex;justify-content:space-between;align-items:flex-end;gap:20px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-hero h1{margin:0;font-size:clamp(30px,3.6vw,48px);font-weight:650;letter-spacing:-.035em;line-height:1.1;color:var(--ink)}` +
	`main[data-ssr-shell="model-plaza"] .catalog-intro p{max-width:58ch;margin:9px 0 0;color:var(--muted);font-size:15px;line-height:1.55}` +
	`main[data-ssr-shell="model-plaza"] .market-guide{flex:none;display:inline-flex;align-items:center;gap:7px;min-height:40px;padding:8px 16px;border:1px solid var(--accent);border-radius:24px;color:var(--accent);font-size:13px;font-weight:500;white-space:nowrap;text-decoration:none}` +
	`main[data-ssr-shell="model-plaza"] .catalog-discovery{display:flex;align-items:center;gap:10px;margin-top:22px;padding:12px;border:1px solid var(--line);border-radius:14px;background:var(--surface)}` +
	`main[data-ssr-shell="model-plaza"] .catalog-search{flex:1;min-width:0;min-height:40px;border-radius:8px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-facets{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));flex:0 1 490px;gap:8px;min-width:0}` +
	`main[data-ssr-shell="model-plaza"] .catalog-facet-skeleton{min-height:40px;border-radius:8px}` +
	`main[data-ssr-shell="model-plaza"] .provider-navigation{display:flex;align-items:center;flex-wrap:wrap;gap:8px;padding:4px;margin:12px -4px 0}` +
	`main[data-ssr-shell="model-plaza"] .provider-chip-skeleton{flex:none;width:96px;min-height:36px;border-radius:24px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-totals{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:10px;margin:0 0 18px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-stat{display:flex;flex-direction:column-reverse;justify-content:space-between;gap:4px;min-width:0;min-height:80px;padding:12px 16px;border:1px solid var(--line);border-radius:12px;background:var(--surface)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-stat-label{height:14px;width:80px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-stat-value{height:28px;width:48px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .market-results{min-width:0;min-height:560px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-toolbar{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:10px;padding:0 0 12px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-toolbar-title{height:24px;width:144px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .summary-actions{display:flex;flex-wrap:wrap;align-items:center;gap:8px}` +
	`main[data-ssr-shell="model-plaza"] .toolbar-sort-skeleton{width:175px;height:40px;border-radius:999px}` +
	`main[data-ssr-shell="model-plaza"] .toolbar-icon-skeleton{width:40px;height:40px;border-radius:999px}` +
	`main[data-ssr-shell="model-plaza"] .toolbar-btn-skeleton{width:68px;height:40px;border-radius:999px}` +
	`main[data-ssr-shell="model-plaza"] .toolbar-switch-skeleton{width:88px;height:40px;border-radius:999px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-loading-shell{min-height:560px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:18px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-card{display:flex;flex-direction:column;min-width:0;border:1px solid var(--line);border-radius:26px;padding:23px;background:var(--surface);box-shadow:0 3px 8px rgb(0 0 0 / 2%)}` +
	`main[data-ssr-shell="model-plaza"] .market-card-heading{display:flex;align-items:center;gap:8px}` +
	`main[data-ssr-shell="model-plaza"] .card-brand-skeleton{flex:none;width:48px;height:48px;border-radius:16px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-card-title-group{min-width:0;flex:1;display:flex;flex-direction:column;gap:8px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-card-title{height:20px;width:75%;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-card-sub{height:14px;width:50%;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .card-badges{display:flex;flex-wrap:wrap;gap:6px;margin:16px 0 10px}` +
	`main[data-ssr-shell="model-plaza"] .card-badge-skeleton{display:inline-block;width:64px;height:22px;border-radius:20px}` +
	`main[data-ssr-shell="model-plaza"] .card-badge-skeleton-wide{width:84px}` +
	`main[data-ssr-shell="model-plaza"] .card-desc-skeleton{width:100%;min-height:38px;margin-bottom:20px;border-radius:8px}` +
	`main[data-ssr-shell="model-plaza"] .market-metrics{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:20px 18px;border-radius:18px;padding:18px;margin-top:auto;background:var(--soft)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-metric-cell{display:flex;flex-direction:column;gap:8px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-metric-k{height:10px;width:48px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-metric-v{height:24px;width:80px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .card-footer{display:flex;align-items:center;justify-content:space-between;gap:9px;padding-top:18px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-footer-l{height:16px;width:96px;border-radius:4px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-footer-r{height:36px;width:96px;border-radius:999px}` +
	`main[data-ssr-shell="model-plaza"] .catalog-skeleton-box{background:var(--soft)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content{margin-top:40px;padding-top:24px;border-top:1px solid var(--line);font-size:13px;line-height:1.6;color:var(--muted)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content h2{font-size:16px;font-weight:600;color:var(--ink);margin:0 0 12px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-desc{margin:0 0 14px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-table-wrap{overflow-x:auto;border:1px solid var(--line);border-radius:14px;background:var(--surface);margin-bottom:14px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content table{width:100%;border-collapse:collapse;text-align:left;font-size:13px}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content th,main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content td{padding:10px 12px;border-bottom:1px solid var(--line)}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content a{color:var(--accent);text-decoration:none}` +
	`main[data-ssr-shell="model-plaza"] .ssr-plaza-seo-content nav ul{display:flex;flex-wrap:wrap;gap:8px 16px;list-style:none;padding:0;margin:16px 0 0}` +
	`@media (max-width:1024px){main[data-ssr-shell="model-plaza"] .catalog-grid{grid-template-columns:repeat(2,minmax(0,1fr))}main[data-ssr-shell="model-plaza"] .catalog-page{padding-inline:28px}}` +
	`@media (max-width:800px){main[data-ssr-shell="model-plaza"] .catalog-page{padding:28px 18px 44px}main[data-ssr-shell="model-plaza"] .catalog-discovery{flex-wrap:wrap}main[data-ssr-shell="model-plaza"] .catalog-search{flex:1 1 100%}main[data-ssr-shell="model-plaza"] .catalog-facets{flex:1}main[data-ssr-shell="model-plaza"] .catalog-card{padding:20px;border-radius:23px}main[data-ssr-shell="model-plaza"] .market-metrics{padding:15px;gap:18px 12px}}` +
	`@media (max-width:600px){main[data-ssr-shell="model-plaza"] .catalog-page{padding-inline:16px}main[data-ssr-shell="model-plaza"] .catalog-intro{flex-wrap:wrap;gap:12px}main[data-ssr-shell="model-plaza"] .catalog-intro p{margin-top:10px}main[data-ssr-shell="model-plaza"] .catalog-discovery{margin-top:16px;gap:8px;padding:9px}main[data-ssr-shell="model-plaza"] .catalog-facets{flex-basis:100%}main[data-ssr-shell="model-plaza"] .catalog-search,main[data-ssr-shell="model-plaza"] .catalog-facet-skeleton{min-height:44px}main[data-ssr-shell="model-plaza"] .market-guide{min-height:44px}main[data-ssr-shell="model-plaza"] .provider-navigation{flex-wrap:nowrap;overflow-x:auto}main[data-ssr-shell="model-plaza"] .provider-chip-skeleton{min-height:44px}main[data-ssr-shell="model-plaza"] .catalog-totals{gap:7px}main[data-ssr-shell="model-plaza"] .catalog-stat{min-height:78px;padding:13px 10px;border-radius:14px}main[data-ssr-shell="model-plaza"] .catalog-toolbar{align-items:flex-start;flex-direction:column}main[data-ssr-shell="model-plaza"] .toolbar-sort-skeleton{width:130px;height:44px}main[data-ssr-shell="model-plaza"] .toolbar-icon-skeleton{width:44px;height:44px}main[data-ssr-shell="model-plaza"] .toolbar-btn-skeleton,main[data-ssr-shell="model-plaza"] .toolbar-switch-skeleton{height:44px}main[data-ssr-shell="model-plaza"] .summary-actions{gap:5px}main[data-ssr-shell="model-plaza"] .catalog-grid{grid-template-columns:minmax(0,1fr)}main[data-ssr-shell="model-plaza"] .catalog-card{padding:22px}main[data-ssr-shell="model-plaza"] .market-metrics{padding:19px;gap:22px 18px}}` +
	`html.dark main[data-ssr-seo="true"][data-ssr-shell="model-plaza"]{--surface:#171f2e;--ink:#edf2fa;--muted:#9aa7bd;--line:#253147;--soft:#1e283a;--canvas:#101520;--accent:#4080ff}` +
	`html.dark main[data-ssr-shell="model-plaza"] .ssr-plaza-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}` +
	`html.dark main[data-ssr-shell="model-plaza"] .ssr-plaza-brand{color:#fafafa}` +
	`@media (prefers-color-scheme:dark){main[data-ssr-seo="true"][data-ssr-shell="model-plaza"]{--surface:#171f2e;--ink:#edf2fa;--muted:#9aa7bd;--line:#253147;--soft:#1e283a;--canvas:#101520;--accent:#4080ff}main[data-ssr-shell="model-plaza"] .ssr-plaza-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}main[data-ssr-shell="model-plaza"] .ssr-plaza-brand{color:#fafafa}}` +
	`</style>`

const ssrSharedHeaderCSS = `.ssr-site-header{position:sticky;top:0;z-index:40;border-bottom:1px solid rgb(228 228 231 / 80%);background:rgb(255 255 255 / 80%);color:#09090b;backdrop-filter:blur(12px)}` +
	`.ssr-site-header-inner{max-width:1280px;margin:0 auto;display:flex;height:56px;align-items:center;justify-content:space-between;gap:16px;padding:0 16px}` +
	`@media (min-width:640px){.ssr-site-header-inner{padding:0 24px}}` +
	`@media (min-width:1024px){.ssr-site-header-inner{padding:0 32px}}` +
	`.ssr-site-brand{display:inline-flex;min-width:0;align-items:center;gap:10px;font-size:15px;font-weight:600;letter-spacing:-.025em;color:#09090b;text-decoration:none}` +
	`.ssr-site-brand-mark{width:24px;height:24px;flex:none;border-radius:6px;background:#f2f5fa;border:1px solid #e5e8ef}`

const ssrDocsStyleTag = `<style data-public-seo>` +
	`main[data-ssr-seo="true"][data-ssr-shell^="docs"]{--bg:#ffffff;--fg:#09090b;--muted:#71717a;--border:#e4e4e7;--soft:#f4f4f5;--accent:#165dff;opacity:1;min-height:100vh;margin:0;padding:0;background:var(--bg);color:var(--fg);font-family:var(--font-body,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif)}` +
	`main[data-ssr-shell^="docs"],main[data-ssr-shell^="docs"] *{box-sizing:border-box}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-header{position:sticky;top:0;z-index:30;border-bottom:1px solid var(--border);background:rgb(255 255 255 / 95%);backdrop-filter:blur(12px)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-header-inner{max-width:1500px;margin:0 auto;display:flex;height:64px;align-items:center;gap:8px;padding:0 16px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-brand{display:inline-flex;align-items:center;gap:10px;text-decoration:none;color:var(--fg);font-size:14px;font-weight:600}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-brand-mark{width:32px;height:32px;border-radius:8px;background:var(--soft);border:1px solid var(--border);flex:none}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-brand-name{display:none}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-sep{color:var(--muted)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-section-link{font-size:14px;font-weight:600;color:var(--fg);text-decoration:none}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-subbar{max-width:1500px;margin:0 auto;display:flex;align-items:center;height:45px;padding:6px 16px;border-top:1px solid var(--border)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-subbar-pill{font-size:13px;font-weight:500;color:var(--fg)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-grid{max-width:1500px;margin:0 auto;display:grid;grid-template-columns:minmax(0,1fr);padding:0 16px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-left,main[data-ssr-shell^="docs"] .ssr-docs-right{display:none}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-main{width:100%;min-width:0;max-width:800px;margin:0 auto;padding:32px 0}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-hero{border-bottom:1px solid var(--border);padding-bottom:28px;margin-bottom:40px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-eyebrow,main[data-ssr-shell^="docs"] .ssr-docs-crumb{font-size:12px;font-weight:500;color:var(--muted)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-crumb a{color:var(--muted);text-decoration:none}` +
	`main[data-ssr-shell^="docs"] h1{margin:12px 0 0;font-size:2rem;font-weight:600;line-height:1.25;letter-spacing:-.025em;color:var(--fg)}` +
	`main[data-ssr-shell="docs-detail"] h1{margin-top:16px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-lead{margin:12px 0 0;font-size:1rem;line-height:1.75;color:var(--muted)}` +
	`main[data-ssr-shell="docs-detail"] .ssr-docs-lead{margin-top:16px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-meta{margin:10px 0 0;font-size:12px;color:var(--muted)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-divider{margin:28px 0;border-top:1px solid var(--border)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-actions{display:flex;flex-wrap:wrap;gap:8px;margin-top:20px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-btn-outline,main[data-ssr-shell^="docs"] .ssr-docs-btn-ghost{display:inline-flex;align-items:center;height:32px;padding:0 12px;border-radius:6px;font-size:13px;font-weight:500;text-decoration:none;color:var(--fg)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-btn-outline{border:1px solid var(--border)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-section h2{margin:0 0 14px;font-size:12px;font-weight:600;letter-spacing:.05em;text-transform:uppercase;color:var(--muted)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-cards{display:grid;gap:14px;grid-template-columns:minmax(0,1fr)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-card{display:flex;flex-direction:column;justify-content:space-between;min-width:0;border:1px solid var(--border);border-radius:14px;padding:17px 18px;background:var(--bg);color:var(--fg);text-decoration:none}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-card h3{margin:0;font-size:15px;font-weight:600;line-height:1.35}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-card p{margin:8px 0 0;font-size:14px;line-height:1.5;color:var(--muted);display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}` +
	`main[data-ssr-shell^="docs"] .docs-markdown{overflow-wrap:anywhere;font-size:.9375rem;line-height:1.8;color:var(--fg)}` +
	`main[data-ssr-shell^="docs"] .docs-markdown p,main[data-ssr-shell^="docs"] .docs-markdown ul,main[data-ssr-shell^="docs"] .docs-markdown ol,main[data-ssr-shell^="docs"] .docs-markdown pre{margin:16px 0}` +
	`main[data-ssr-shell^="docs"] .docs-markdown h2{margin:28px 0 8px;font-size:1.48rem;font-weight:650;line-height:1.3;letter-spacing:-.025em}` +
	`main[data-ssr-shell^="docs"] .docs-markdown h3{margin:22px 0 8px;font-size:1.2rem;font-weight:650;line-height:1.3}` +
	`main[data-ssr-shell^="docs"] .docs-markdown pre{overflow-x:auto;padding:14px;border-radius:11px;background:#131820;color:#dde5ef;font-size:13px;line-height:1.65}` +
	`main[data-ssr-shell^="docs"] .docs-markdown code{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace}` +
	`main[data-ssr-shell^="docs"] .docs-markdown :not(pre)>code{background:var(--soft);padding:2px 6px;border-radius:5px;font-size:.875em}` +
	`main[data-ssr-shell^="docs"] .docs-markdown a{color:var(--fg);text-decoration:underline;text-underline-offset:3px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-section+.ssr-docs-section{margin-top:32px}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-alternates{display:flex;flex-wrap:wrap;align-items:center;gap:8px 14px;margin-top:28px;padding-top:20px;border-top:1px solid var(--border);font-size:13px;color:var(--muted)}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-alternates ul{display:flex;flex-wrap:wrap;gap:6px 10px;list-style:none;margin:0;padding:0}` +
	`main[data-ssr-shell^="docs"] .ssr-docs-alternates a{display:inline-flex;align-items:center;padding:2px 10px;border:1px solid var(--border);border-radius:999px;color:var(--fg);text-decoration:none}` +
	`main[data-ssr-shell^="docs"] .ssr-shell-nav ul,main[data-ssr-shell^="docs"] .ssr-shell-footer-nav ul{display:flex;flex-wrap:wrap;gap:8px 16px;list-style:none;padding:0;margin:32px 0 0;font-size:13px}` +
	`main[data-ssr-shell^="docs"] .ssr-shell-nav a,main[data-ssr-shell^="docs"] .ssr-shell-footer-nav a{color:var(--muted);text-decoration:none}` +
	`@media (min-width:640px){main[data-ssr-shell^="docs"] .ssr-docs-header-inner{gap:16px;padding:0 28px}main[data-ssr-shell^="docs"] .ssr-docs-brand-name{display:inline}main[data-ssr-shell^="docs"] .ssr-docs-grid{padding:0 28px}main[data-ssr-shell^="docs"] h1{font-size:2.5rem}main[data-ssr-shell="docs-detail"] h1{font-size:2.65rem}main[data-ssr-shell^="docs"] .ssr-docs-cards{grid-template-columns:repeat(2,minmax(0,1fr))}}` +
	`@media (min-width:768px){main[data-ssr-shell^="docs"] .ssr-docs-main{padding:48px 0}}` +
	`@media (min-width:1024px){main[data-ssr-shell^="docs"] .ssr-docs-subbar{display:none}main[data-ssr-shell^="docs"] .ssr-docs-grid{grid-template-columns:225px minmax(0,1fr)}main[data-ssr-shell^="docs"] .ssr-docs-left{display:block;border-right:1px solid var(--border);padding:32px 20px 32px 0;min-height:calc(100dvh - 64px)}main[data-ssr-shell^="docs"] .ssr-docs-nav-skel{display:flex;flex-direction:column;gap:12px}main[data-ssr-shell^="docs"] .ssr-docs-nav-skel span{height:14px;border-radius:4px;background:var(--soft);width:78%}main[data-ssr-shell^="docs"] .ssr-docs-main{padding:48px 40px}}` +
	`@media (min-width:1280px){main[data-ssr-shell^="docs"] .ssr-docs-grid{grid-template-columns:225px minmax(0,1fr) 205px}main[data-ssr-shell^="docs"] .ssr-docs-right{display:block;padding:32px 0 32px 20px}}` +
	`html.dark main[data-ssr-seo="true"][data-ssr-shell^="docs"]{--bg:#09090b;--fg:#fafafa;--muted:#a1a1aa;--border:#27272a;--soft:#18181b}html.dark main[data-ssr-shell^="docs"] .ssr-docs-header{background:rgb(9 9 11 / 95%)}` +
	`@media (prefers-color-scheme:dark){main[data-ssr-seo="true"][data-ssr-shell^="docs"]{--bg:#09090b;--fg:#fafafa;--muted:#a1a1aa;--border:#27272a;--soft:#18181b}main[data-ssr-shell^="docs"] .ssr-docs-header{background:rgb(9 9 11 / 95%)}}` +
	`</style>`

const ssrBlogStyleTag = `<style data-public-seo>` +
	`main[data-ssr-seo="true"][data-ssr-shell^="blog"]{--blog-bg:#ffffff;--blog-fg:#0d1117;--blog-body:#363d48;--blog-muted:#5d6778;--blog-line:#e5e8ef;--blog-surface:#f4f6fa;opacity:1;min-height:100vh;margin:0;padding:0;background:var(--blog-bg);color:var(--blog-fg);font-family:var(--font-body,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif)}` +
	`main[data-ssr-shell^="blog"],main[data-ssr-shell^="blog"] *{box-sizing:border-box}` +
	ssrSharedHeaderCSS +
	`main[data-ssr-shell^="blog"] .ssr-blog-container{width:100%;max-width:90rem;margin:0 auto;padding:0 20px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead{padding-top:32px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-article-header{padding-top:24px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-eyebrow{display:flex;flex-wrap:wrap;align-items:center;gap:8px 24px;padding-bottom:12px;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;text-transform:uppercase;letter-spacing:.08em;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-eyebrow>span:first-child{color:var(--blog-fg);font-weight:500}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-eyebrow-date{margin-left:auto}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead-rule{border-top:3px double var(--blog-fg);border-bottom:3px double var(--blog-fg);padding:20px 0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead-h1{margin:0;font-size:clamp(2.65rem,9.2vw,9.5rem);font-weight:600;line-height:.9;letter-spacing:-.058em;color:var(--blog-fg);text-wrap:balance}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead-h1.is-cjk{font-size:clamp(2.25rem,7.4vw,6.5rem);line-height:1.06;letter-spacing:-.025em}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead-sub{display:flex;flex-wrap:wrap;align-items:center;gap:10px 24px;border-bottom:1px solid var(--blog-line);padding:12px 0;font-size:14px;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-masthead-sub p{margin:0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-rss-link{margin-left:auto;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12.5px;color:var(--blog-fg);text-decoration:underline;text-underline-offset:4px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead{margin-top:40px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-link{display:grid;gap:32px;text-decoration:none;color:inherit}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-cover{aspect-ratio:4/3;border-radius:22px;overflow:hidden;background:var(--blog-surface)}` +
	`main[data-ssr-shell^="blog"] .ssr-cover-img{display:block;width:100%;height:100%;object-fit:cover}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-copy{display:flex;min-width:0;flex-direction:column}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-kicker{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;text-transform:uppercase;letter-spacing:.08em;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-copy h2{margin:16px 0 0;font-size:32px;font-weight:600;line-height:1.03;letter-spacing:-.04em;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-desc{margin:16px 0 0;font-size:17px;line-height:1.58;color:var(--blog-body)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-lead-date{margin-top:24px;padding-top:16px;border-top:1px solid var(--blog-line);font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12px;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-read-more{margin-top:16px;font-size:15px;font-weight:500;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-more{margin-top:64px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-section-rule{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;text-transform:uppercase;letter-spacing:.08em;padding-bottom:12px;border-bottom:1px solid var(--blog-line)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-grid{display:grid;gap:32px;list-style:none;padding:0;margin:28px 0 0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-card a{display:block;text-decoration:none;color:inherit}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-card time{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-card h3{margin:8px 0 0;font-size:21px;font-weight:600;line-height:1.18;letter-spacing:-.025em;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-card p{margin:8px 0 0;font-size:15px;line-height:1.6;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-backbar{display:flex;align-items:center;justify-content:space-between;gap:16px;border-bottom:1px solid var(--blog-fg);padding-bottom:12px;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;text-transform:uppercase;letter-spacing:.08em;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-backbar a{color:var(--blog-fg);text-decoration:none}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-article-h1{margin:20px 0 0;max-width:18ch;font-size:clamp(2.25rem,6.2vw,6.25rem);font-weight:600;line-height:.97;letter-spacing:-.048em;color:var(--blog-fg);text-wrap:balance;overflow-wrap:anywhere}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-article-h1.is-cjk{max-width:none;font-size:clamp(2rem,4.8vw,4.5rem);line-height:1.14;letter-spacing:-.02em}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-article-meta-grid{display:grid;gap:12px;margin-top:20px;padding-top:16px;border-top:1px solid var(--blog-line)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-excerpt{margin:0;font-size:19px;line-height:1.52;color:var(--blog-body)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-meta{margin:0;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:11.5px;text-transform:uppercase;letter-spacing:.06em;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-panoramic-wrap{width:100%;max-width:1440px;margin:0 auto;padding:24px 6px 0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-panoramic{height:264px;width:100%;border-radius:22px;overflow:hidden;background:var(--blog-surface)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-reading-column{width:100%;max-width:740px;margin:0 auto;padding:48px 20px 0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-prose{color:var(--blog-body);font-size:1.0625rem;line-height:1.78}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-prose p,main[data-ssr-shell^="blog"] .ssr-blog-prose ul,main[data-ssr-shell^="blog"] .ssr-blog-prose ol{margin:18px 0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-prose h2{margin:36px 0 10px;font-size:1.625rem;font-weight:600;line-height:1.2;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-prose h3{margin:28px 0 8px;font-size:1.25rem;font-weight:600;line-height:1.32;color:var(--blog-fg)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-prose pre{overflow-x:auto;padding:14px;border-radius:12px;background:#131820;color:#dde5ef;font-size:13px}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-alternates{display:flex;flex-wrap:wrap;align-items:center;gap:10px 16px;margin-top:40px;padding-top:20px;border-top:1px solid var(--blog-line);font-size:13px;color:var(--blog-muted)}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-alternates ul{display:flex;flex-wrap:wrap;gap:8px;list-style:none;padding:0;margin:0}` +
	`main[data-ssr-shell^="blog"] .ssr-blog-alternates a{display:inline-flex;align-items:center;padding:4px 12px;border:1px solid var(--blog-line);border-radius:999px;color:var(--blog-fg);text-decoration:none;font-size:13px}` +
	`main[data-ssr-shell^="blog"] .ssr-shell-nav ul,main[data-ssr-shell^="blog"] .ssr-shell-footer-nav ul{display:flex;flex-wrap:wrap;gap:8px 16px;list-style:none;padding:24px 0 48px;margin:0;font-size:13px}` +
	`main[data-ssr-shell^="blog"] .ssr-shell-nav a,main[data-ssr-shell^="blog"] .ssr-shell-footer-nav a{color:var(--blog-muted);text-decoration:none}` +
	`@media (min-width:640px){main[data-ssr-shell^="blog"] .ssr-blog-masthead-rule{padding:24px 0}main[data-ssr-shell^="blog"] .ssr-blog-lead-cover{aspect-ratio:16/10}main[data-ssr-shell^="blog"] .ssr-blog-lead-copy h2{font-size:42px}main[data-ssr-shell^="blog"] .ssr-blog-panoramic{height:404px}}` +
	`@media (min-width:768px){main[data-ssr-shell^="blog"] .ssr-blog-container{padding:0 40px}main[data-ssr-shell^="blog"] .ssr-blog-masthead,main[data-ssr-shell^="blog"] .ssr-blog-article-header{padding-top:48px}main[data-ssr-shell^="blog"] .ssr-blog-masthead-rule{padding:32px 0}main[data-ssr-shell^="blog"] .ssr-blog-lead{margin-top:56px}main[data-ssr-shell^="blog"] .ssr-blog-lead-cover{border-radius:28px}main[data-ssr-shell^="blog"] .ssr-blog-lead-copy h2{font-size:50px}main[data-ssr-shell^="blog"] .ssr-blog-grid{grid-template-columns:repeat(2,minmax(0,1fr))}main[data-ssr-shell^="blog"] .ssr-blog-article-h1{margin-top:56px}main[data-ssr-shell^="blog"] .ssr-blog-article-meta-grid{grid-template-columns:2fr 1fr;margin-top:40px}main[data-ssr-shell^="blog"] .ssr-blog-excerpt{font-size:23px}main[data-ssr-shell^="blog"] .ssr-blog-panoramic-wrap{padding:56px 10px 0}main[data-ssr-shell^="blog"] .ssr-blog-panoramic{height:564px;border-radius:28px}main[data-ssr-shell^="blog"] .ssr-blog-reading-column{padding:64px 40px 0}}` +
	`@media (min-width:1024px){main[data-ssr-shell^="blog"] .ssr-blog-lead-link{grid-template-columns:2fr 1fr;gap:48px}main[data-ssr-shell^="blog"] .ssr-blog-grid{grid-template-columns:repeat(3,minmax(0,1fr))}}` +
	`html.dark main[data-ssr-seo="true"][data-ssr-shell^="blog"]{--blog-bg:#101520;--blog-fg:#edf2fa;--blog-body:#cbd5e4;--blog-muted:#93a1b8;--blog-line:#253147;--blog-surface:#171f2e}html.dark main[data-ssr-shell^="blog"] .ssr-site-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}html.dark main[data-ssr-shell^="blog"] .ssr-site-brand{color:#fafafa}` +
	`@media (prefers-color-scheme:dark){main[data-ssr-seo="true"][data-ssr-shell^="blog"]{--blog-bg:#101520;--blog-fg:#edf2fa;--blog-body:#cbd5e4;--blog-muted:#93a1b8;--blog-line:#253147;--blog-surface:#171f2e}main[data-ssr-shell^="blog"] .ssr-site-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}main[data-ssr-shell^="blog"] .ssr-site-brand{color:#fafafa}}` +
	`</style>`

const ssrModelDetailStyleTag = `<style data-public-seo>` +
	`main[data-ssr-seo="true"][data-ssr-shell="model-detail"]{--detail-bg:#f2f5fa;--detail-card:#ffffff;--detail-ink:#1d2129;--detail-muted:#4e5969;--detail-border:#e5e8ef;--detail-subtle:#f7f8fa;--detail-accent:#165dff;--detail-accent-soft:#e8f3ff;--detail-success:#15803d;opacity:1;min-height:100vh;margin:0;padding:0;background:var(--detail-bg);color:var(--detail-ink);font-family:var(--font-body,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif);overflow-x:hidden}` +
	`main[data-ssr-shell="model-detail"],main[data-ssr-shell="model-detail"] *{box-sizing:border-box}` +
	ssrSharedHeaderCSS +
	`main[data-ssr-shell="model-detail"] .ssr-model-shell{width:100%;max-width:1180px;margin:0 auto;padding:clamp(20px,3.5vw,40px) 20px 64px;display:grid;grid-template-columns:minmax(0,1fr);gap:20px}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-breadcrumb ol{display:flex;flex-wrap:wrap;align-items:center;gap:6px;margin:0;padding:0;list-style:none;font-size:13px;color:var(--detail-muted)}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-breadcrumb a{color:var(--detail-muted);text-decoration:none}` +
	`main[data-ssr-shell="model-detail"] .ssr-crumb-current{color:var(--detail-ink);font-weight:500;overflow-wrap:anywhere}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-hero,main[data-ssr-shell="model-detail"] .ssr-model-card{min-width:0;max-width:100%;border:1px solid var(--detail-border);border-radius:20px;background:var(--detail-card);padding:clamp(20px,3vw,32px)}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-hero-top{display:flex;align-items:flex-start;gap:18px}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-brand{width:60px;height:60px;flex:none;border:1px solid var(--detail-border);border-radius:18px;background:var(--detail-subtle)}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-hero-copy{min-width:0;flex:1}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-badges{display:flex;flex-wrap:wrap;align-items:center;gap:8px}` +
	`main[data-ssr-shell="model-detail"] .ssr-badge{display:inline-flex;align-items:center;padding:3px 10px;border-radius:999px;font-size:12px;font-weight:600;line-height:1.4}` +
	`main[data-ssr-shell="model-detail"] .ssr-badge-provider{background:var(--detail-accent-soft);color:var(--detail-accent)}` +
	`main[data-ssr-shell="model-detail"] .ssr-badge-billing{background:var(--detail-subtle);color:var(--detail-muted)}` +
	`main[data-ssr-shell="model-detail"] .ssr-badge-savings{background:rgb(22 163 74 / 14%);color:var(--detail-success)}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-title-row{display:flex;flex-wrap:wrap;align-items:center;gap:12px;margin-top:12px}` +
	`main[data-ssr-shell="model-detail"] h1{margin:0;font-size:clamp(1.55rem,3vw,2.35rem);font-weight:700;line-height:1.18;letter-spacing:-.03em;overflow-wrap:anywhere}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-id-chip{display:inline-flex;align-items:center;padding:5px 10px;border:1px solid var(--detail-border);border-radius:999px;background:var(--detail-subtle);color:var(--detail-muted);font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12px;word-break:break-all}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-subtitle{margin:12px 0 0;max-width:72ch;color:var(--detail-muted);font-size:14.5px;line-height:1.65}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-ctas{display:flex;flex-wrap:wrap;gap:10px;margin-top:22px;padding-top:20px;border-top:1px solid var(--detail-border)}` +
	`main[data-ssr-shell="model-detail"] .ssr-cta{display:inline-flex;align-items:center;justify-content:center;min-height:42px;padding:9px 18px;border:1px solid transparent;border-radius:10px;font-size:14px;font-weight:600;text-decoration:none}` +
	`main[data-ssr-shell="model-detail"] .ssr-cta-primary{background:var(--detail-accent);color:#ffffff}` +
	`main[data-ssr-shell="model-detail"] .ssr-cta-secondary{border-color:var(--detail-accent);background:var(--detail-accent-soft);color:var(--detail-accent)}` +
	`main[data-ssr-shell="model-detail"] .ssr-cta-outline{border-color:var(--detail-border);background:var(--detail-card);color:var(--detail-ink)}` +
	`main[data-ssr-shell="model-detail"] .ssr-model-card h2{margin:0 0 18px;font-size:1.25rem;font-weight:650;letter-spacing:-.02em}` +
	`main[data-ssr-shell="model-detail"] .ssr-price-grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:12px;margin:0}` +
	`main[data-ssr-shell="model-detail"] .ssr-price-tile{padding:14px 16px;border:1px solid var(--detail-border);border-radius:14px;background:var(--detail-subtle)}` +
	`main[data-ssr-shell="model-detail"] .ssr-price-tile dt{font-size:12px;font-weight:500;color:var(--detail-muted)}` +
	`main[data-ssr-shell="model-detail"] .ssr-price-tile dd{margin:6px 0 0;font-size:14px;font-weight:600;color:var(--detail-ink);overflow-wrap:anywhere}` +
	`main[data-ssr-shell="model-detail"] .ssr-offers-wrap{margin-top:24px;padding-top:20px;border-top:1px solid var(--detail-border)}` +
	`main[data-ssr-shell="model-detail"] .ssr-table-scroll{width:100%;overflow-x:auto;border:1px solid var(--detail-border);border-radius:14px}` +
	`main[data-ssr-shell="model-detail"] table{width:100%;min-width:520px;border-collapse:collapse;text-align:left;font-size:13px}` +
	`main[data-ssr-shell="model-detail"] th,main[data-ssr-shell="model-detail"] td{padding:11px 14px;border-top:1px solid var(--detail-border)}` +
	`main[data-ssr-shell="model-detail"] thead{background:var(--detail-subtle);color:var(--detail-muted)}main[data-ssr-shell="model-detail"] thead th{border-top:0}` +
	`main[data-ssr-shell="model-detail"] .ssr-code-scroll{width:100%;overflow-x:auto;border-radius:14px;background:#0f1624;color:#e2e8f0;padding:14px 16px;margin-bottom:14px}` +
	`main[data-ssr-shell="model-detail"] .ssr-code-scroll pre{margin:0;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:12.5px;line-height:1.6}` +
	`main[data-ssr-shell="model-detail"] .ssr-shell-nav ul{display:flex;flex-wrap:wrap;gap:8px 16px;list-style:none;padding:0;margin:4px 0 0;font-size:13px}` +
	`main[data-ssr-shell="model-detail"] .ssr-shell-nav a{color:var(--detail-accent);text-decoration:none}` +
	`@media (max-width:680px){main[data-ssr-shell="model-detail"] .ssr-model-shell{padding:18px 14px 48px}main[data-ssr-shell="model-detail"] .ssr-model-hero,main[data-ssr-shell="model-detail"] .ssr-model-card{padding:18px 16px;border-radius:16px}main[data-ssr-shell="model-detail"] .ssr-model-hero-top{flex-direction:column;gap:12px}main[data-ssr-shell="model-detail"] .ssr-price-grid{grid-template-columns:repeat(2,minmax(0,1fr))}}` +
	`html.dark main[data-ssr-seo="true"][data-ssr-shell="model-detail"]{--detail-bg:#101520;--detail-card:#171f2e;--detail-ink:#edf2fa;--detail-muted:#9aa7bd;--detail-border:#253147;--detail-subtle:#1e283a;--detail-accent:#4080ff;--detail-accent-soft:#182a4a;--detail-success:#34d399}html.dark main[data-ssr-shell="model-detail"] .ssr-site-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}html.dark main[data-ssr-shell="model-detail"] .ssr-site-brand{color:#fafafa}` +
	`@media (prefers-color-scheme:dark){main[data-ssr-seo="true"][data-ssr-shell="model-detail"]{--detail-bg:#101520;--detail-card:#171f2e;--detail-ink:#edf2fa;--detail-muted:#9aa7bd;--detail-border:#253147;--detail-subtle:#1e283a;--detail-accent:#4080ff;--detail-accent-soft:#182a4a;--detail-success:#34d399}main[data-ssr-shell="model-detail"] .ssr-site-header{border-bottom-color:rgb(255 255 255 / 10%);background:rgb(9 9 11 / 80%);color:#fafafa}main[data-ssr-shell="model-detail"] .ssr-site-brand{color:#fafafa}}` +
	`</style>`

func writeSEOMeta(tags *strings.Builder, attribute, name, value string) {
	if value != "" {
		fmt.Fprintf(tags, `<meta %s="%s" content="%s" data-public-seo>`, attribute, name, html.EscapeString(value))
	}
}
