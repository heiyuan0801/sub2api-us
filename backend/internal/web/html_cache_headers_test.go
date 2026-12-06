//go:build unit

package web

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApplyHTMLNoCacheHeaders(t *testing.T) {
	header := http.Header{}

	applyHTMLNoCacheHeaders(header)

	// Browser Cache-Control omits no-store to unlock instant 0ms bfcache
	// while private + no-cache + CDN/Surrogate no-store still prevent shared
	// caching of per-request CSP nonces and stale settings.
	assert.Equal(t, "private, no-cache, must-revalidate", header.Get("Cache-Control"))
	assert.NotContains(t, header.Get("Cache-Control"), "no-store")
	assert.Equal(t, "no-cache", header.Get("Pragma"))
	assert.Equal(t, "0", header.Get("Expires"))
	assert.Equal(t, "no-store", header.Get("CDN-Cache-Control"))
	assert.Equal(t, "no-store", header.Get("Surrogate-Control"))
}

func TestApplyHTMLNoCacheHeadersReplacesExistingValues(t *testing.T) {
	header := http.Header{
		"Cache-Control":     {"public, max-age=3600"},
		"Pragma":            {"cache"},
		"Expires":           {"Thu, 01 Jan 2099 00:00:00 GMT"},
		"CDN-Cache-Control": {"max-age=3600"},
		"Surrogate-Control": {"max-age=3600"},
	}

	applyHTMLNoCacheHeaders(header)

	assert.Equal(t, "private, no-cache, must-revalidate", header.Get("Cache-Control"))
	assert.NotContains(t, header.Get("Cache-Control"), "no-store")
	assert.Equal(t, "no-cache", header.Get("Pragma"))
	assert.Equal(t, "0", header.Get("Expires"))
	assert.Equal(t, "no-store", header.Get("CDN-Cache-Control"))
	assert.Equal(t, "no-store", header.Get("Surrogate-Control"))
}
