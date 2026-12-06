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
	{routeKey: "model-detail", prefix: "ModelDetailView"},
	{routeKey: "quickstart", prefix: "QuickstartView"},
	{routeKey: "docs", prefix: "DocsView"},
	{routeKey: "blog-index", prefix: "BlogIndexView"},
	{routeKey: "blog-article", prefix: "BlogArticleView"},
}

// scanRouteModulePreloads scans dist/assets once on startup and maps public route
// keys to their fingerprinted JS chunk hrefs (e.g. "/assets/HomeView-xxxx.js").
func scanRouteModulePreloads(distFS fs.FS) map[string]string {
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
		if !strings.HasSuffix(name, ".js") {
			continue
		}
		for _, spec := range routePreloadChunkPrefixes {
			if _, exists := preloads[spec.routeKey]; exists {
				continue
			}
			if isRouteChunkFilename(name, spec.prefix) {
				preloads[spec.routeKey] = "/assets/" + name
				break
			}
		}
	}
	return preloads
}

func isRouteChunkFilename(filename, prefix string) bool {
	if !strings.HasPrefix(filename, prefix+"-") || !strings.HasSuffix(filename, ".js") {
		return false
	}
	hash := strings.TrimSuffix(strings.TrimPrefix(filename, prefix+"-"), ".js")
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

// matchRouteModulePreload resolves the preloaded JS chunk href for a public route path.
func matchRouteModulePreload(preloads map[string]string, requestPath string) string {
	if len(preloads) == 0 {
		return ""
	}
	clean := strings.TrimRight(strings.TrimSpace(requestPath), "/")
	switch {
	case clean == "", clean == "/home", clean == "/index.html":
		return preloads["home"]
	case clean == "/model-plaza", clean == "/model-market":
		return preloads["model-plaza"]
	case strings.HasPrefix(clean, "/models/") && len(clean) > len("/models/"):
		return preloads["model-detail"]
	case clean == "/quickstart":
		return preloads["quickstart"]
	case clean == "/docs" || (strings.HasPrefix(clean, "/docs/") && clean != seoBatchImageDocPath):
		return preloads["docs"]
	case clean == "/blog":
		return preloads["blog-index"]
	case strings.HasPrefix(clean, "/blog/") && len(clean) > len("/blog/"):
		return preloads["blog-article"]
	default:
		return ""
	}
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
	if len(meta.Structured) > 0 {
		fmt.Fprintf(&tags, `<script id="public-seo-jsonld" type="application/ld+json" nonce="%s" data-public-seo>%s</script>`,
			html.EscapeString(nonce), meta.Structured)
	}
	page = bytes.Replace(page, []byte("</head>"), []byte(tags.String()+"</head>"), 1)
	if meta.BodyHTML != "" && !meta.NoIndex {
		page = bytes.Replace(page, []byte(`<div id="app"></div>`), []byte(`<div id="app">`+meta.BodyHTML+`</div>`), 1)
	}
	return page
}

func writeSEOMeta(tags *strings.Builder, attribute, name, value string) {
	if value != "" {
		fmt.Fprintf(tags, `<meta %s="%s" content="%s" data-public-seo>`, attribute, name, html.EscapeString(value))
	}
}
