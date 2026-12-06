//go:build embed || unit

package web

import "net/http"

// applyHTMLNoCacheHeaders forces browser revalidation on normal navigations and
// forbids shared CDN/proxy caching of HTML documents carrying per-request CSP
// nonces, while intentionally omitting "no-store" from Cache-Control so browsers
// can keep pages eligible for instant 0ms Back/Forward cache (bfcache).
func applyHTMLNoCacheHeaders(header http.Header) {
	header.Set("Cache-Control", "private, no-cache, must-revalidate")
	header.Set("Pragma", "no-cache")
	header.Set("Expires", "0")
	header.Set("CDN-Cache-Control", "no-store")
	header.Set("Surrogate-Control", "no-store")
}
