//go:build embed

package web

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/andybalholm/brotli"
	"github.com/gin-gonic/gin"
)

const staticAssetBrotliQuality = 5

type compressedAssetEntry struct {
	data        []byte
	contentType string
	encoding    string
	compressed  bool
}

// compressedAssetCache lazily compresses embedded static assets on first request
// and caches them in memory keyed by asset path + encoding.
type compressedAssetCache struct {
	mu      sync.RWMutex
	entries map[string]*compressedAssetEntry
}

func newCompressedAssetCache() *compressedAssetCache {
	return &compressedAssetCache{
		entries: make(map[string]*compressedAssetEntry),
	}
}

func isCompressibleStaticAssetPath(cleanPath string) bool {
	switch strings.ToLower(path.Ext(cleanPath)) {
	case ".js", ".mjs", ".css", ".svg", ".json", ".xml", ".txt", ".map":
		return true
	default:
		return false
	}
}

func staticAssetContentType(cleanPath string, raw []byte) string {
	ext := strings.ToLower(path.Ext(cleanPath))
	switch ext {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".json", ".map":
		return "application/json; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".txt":
		return "text/plain; charset=utf-8"
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return http.DetectContentType(raw)
}

func (cache *compressedAssetCache) getOrBuild(distFS fs.FS, cleanPath, encoding string) (*compressedAssetEntry, bool) {
	key := cleanPath + "\x00" + encoding

	cache.mu.RLock()
	entry, ok := cache.entries[key]
	cache.mu.RUnlock()
	if ok {
		return entry, true
	}

	raw, err := fs.ReadFile(distFS, cleanPath)
	if err != nil {
		return nil, false
	}

	var buf bytes.Buffer
	switch encoding {
	case "br":
		bw := brotli.NewWriterLevel(&buf, staticAssetBrotliQuality)
		if _, err := bw.Write(raw); err != nil {
			return nil, false
		}
		if err := bw.Close(); err != nil {
			return nil, false
		}
	case "gzip":
		gw, err := gzip.NewWriterLevel(&buf, gzip.DefaultCompression)
		if err != nil {
			return nil, false
		}
		if _, err := gw.Write(raw); err != nil {
			return nil, false
		}
		if err := gw.Close(); err != nil {
			return nil, false
		}
	default:
		return nil, false
	}

	built := &compressedAssetEntry{
		contentType: staticAssetContentType(cleanPath, raw),
		encoding:    encoding,
	}
	if buf.Len() < len(raw) {
		built.data = bytes.Clone(buf.Bytes())
		built.compressed = true
	}

	cache.mu.Lock()
	if existing, exists := cache.entries[key]; exists {
		cache.mu.Unlock()
		return existing, true
	}
	cache.entries[key] = built
	cache.mu.Unlock()
	return built, true
}

// serve attempts to serve a compressible embedded static asset using the
// negotiated Brotli or Gzip encoding from the in-memory cache.
// Returns true if the response was written and aborted.
func (cache *compressedAssetCache) serve(c *gin.Context, distFS fs.FS, cleanPath string) bool {
	if cache == nil || c == nil || c.Request == nil {
		return false
	}
	if !isCompressibleStaticAssetPath(cleanPath) {
		return false
	}
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		return false
	}
	if strings.TrimSpace(c.GetHeader("Range")) != "" {
		return false
	}

	header := c.Writer.Header()
	applyStaticAssetCacheHeaders(header, cleanPath)
	middleware.AppendVaryHeader(header, "Accept-Encoding")

	encoding := middleware.NegotiateContentEncoding(c.GetHeader("Accept-Encoding"))
	if encoding == "" {
		return false
	}

	entry, ok := cache.getOrBuild(distFS, cleanPath, encoding)
	if !ok || !entry.compressed {
		return false
	}

	header.Set("Content-Type", entry.contentType)
	header.Set("Content-Encoding", entry.encoding)
	header.Set("Content-Length", strconv.Itoa(len(entry.data)))
	c.Writer.WriteHeader(http.StatusOK)
	if c.Request.Method == http.MethodHead {
		c.Writer.WriteHeaderNow()
	} else {
		_, _ = c.Writer.Write(entry.data)
	}
	c.Abort()
	return true
}
