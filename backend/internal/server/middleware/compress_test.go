package middleware

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func decodeBody(t *testing.T, encoding string, raw []byte) []byte {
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

func TestNegotiateContentEncoding(t *testing.T) {
	tests := []struct {
		header string
		want   string
	}{
		{"", ""},
		{"identity", ""},
		{"gzip", "gzip"},
		{"br", "br"},
		{"gzip, deflate, br, zstd", "br"},
		{"br, gzip", "br"},
		{"gzip;q=0.8, br;q=0.8", "br"},
		{"br;q=0.5, gzip;q=0.9", "gzip"},
		{"br;q=0, gzip;q=1.0", "gzip"},
		{"br;q=0, gzip;q=0", ""},
		{"BR, GZIP", "br"},
		{"br;q=invalid, gzip", "gzip"},
		{"deflate", ""},
	}

	for _, tc := range tests {
		t.Run(tc.header, func(t *testing.T) {
			assert.Equal(t, tc.want, NegotiateContentEncoding(tc.header))
		})
	}
}

func TestAppendVaryHeader(t *testing.T) {
	h := http.Header{}
	AppendVaryHeader(h, "Accept-Encoding")
	assert.Equal(t, []string{"Accept-Encoding"}, h.Values("Vary"))

	// Deduplicates case-insensitively.
	AppendVaryHeader(h, "accept-encoding")
	assert.Equal(t, []string{"Accept-Encoding"}, h.Values("Vary"))

	// Preserves pre-existing Vary values like Origin.
	h2 := http.Header{}
	h2.Add("Vary", "Origin")
	AppendVaryHeader(h2, "Accept-Encoding")
	assert.Equal(t, []string{"Origin", "Accept-Encoding"}, h2.Values("Vary"))

	// Detects token inside comma-separated header value.
	h3 := http.Header{}
	h3.Set("Vary", "Origin, Accept-Encoding")
	AppendVaryHeader(h3, "Accept-Encoding")
	assert.Equal(t, []string{"Origin, Accept-Encoding"}, h3.Values("Vary"))
}

func TestCompressMiddleware_BrotliAndGzipNegotiation(t *testing.T) {
	largeJSON := `{"site_name":"Sub2API","description":"` + strings.Repeat("unified-ai-api-gateway-", 60) + `"}`
	largeHTML := `<!doctype html><html><head><title>Home</title></head><body>` + strings.Repeat("<p>Fast public landing page content.</p>", 30) + `</body></html>`
	largeXML := `<?xml version="1.0" encoding="UTF-8"?><urlset>` + strings.Repeat("<url><loc>https://example.com/models/claude-sonnet-4-5</loc></url>", 25) + `</urlset>`
	largeText := "# Site Overview\n" + strings.Repeat("- Claude, GPT, Gemini unified pricing endpoint.\n", 25)
	largeRSS := `<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel>` + strings.Repeat("<item><title>Post</title></item>", 30) + `</channel></rss>`

	router := gin.New()
	router.Use(Compress())
	router.GET("/api/v1/settings/public", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(largeJSON))
	})
	router.GET("/home", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(largeHTML))
	})
	router.GET("/sitemap.xml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(largeXML))
	})
	router.GET("/llms.txt", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(largeText))
	})
	router.GET("/llms-full.txt", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(largeText))
	})
	router.GET("/blog/rss.xml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/rss+xml; charset=utf-8", []byte(largeRSS))
	})
	router.GET("/models/claude-sonnet-4-5", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(largeHTML))
	})

	routes := []struct {
		path string
		body string
	}{
		{"/api/v1/settings/public", largeJSON},
		{"/home", largeHTML},
		{"/sitemap.xml", largeXML},
		{"/llms.txt", largeText},
		{"/llms-full.txt", largeText},
		{"/blog/rss.xml", largeRSS},
		{"/models/claude-sonnet-4-5", largeHTML},
	}

	for _, rt := range routes {
		t.Run("br_"+rt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, rt.path, nil)
			req.Header.Set("Accept-Encoding", "gzip, deflate, br")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "br", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Less(t, w.Body.Len(), len(rt.body))
			assert.Equal(t, rt.body, string(decodeBody(t, "br", w.Body.Bytes())))
		})

		t.Run("gzip_"+rt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, rt.path, nil)
			req.Header.Set("Accept-Encoding", "gzip")
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Equal(t, "gzip", w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Less(t, w.Body.Len(), len(rt.body))
			assert.Equal(t, rt.body, string(decodeBody(t, "gzip", w.Body.Bytes())))
		})

		t.Run("identity_"+rt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, rt.path, nil)
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Empty(t, w.Header().Get("Content-Encoding"))
			assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
			assert.Equal(t, rt.body, w.Body.String())
		})
	}
}

func TestCompressMiddleware_ThresholdAndSkips(t *testing.T) {
	router := gin.New()
	router.Use(Compress())

	smallJSON := `{"ok":true}`
	router.GET("/api/v1/small", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(smallJSON))
	})
	router.GET("/api/v1/no-content", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	router.GET("/api/v1/not-modified", func(c *gin.Context) {
		c.Status(http.StatusNotModified)
	})
	router.GET("/api/v1/pre-encoded", func(c *gin.Context) {
		var buf bytes.Buffer
		bw := brotli.NewWriter(&buf)
		_, _ = bw.Write([]byte(strings.Repeat("already-compressed-", 100)))
		_ = bw.Close()
		c.Header("Content-Encoding", "br")
		c.Data(http.StatusOK, "application/json", buf.Bytes())
	})
	router.GET("/api/v1/binary-image", func(c *gin.Context) {
		c.Data(http.StatusOK, "image/png", bytes.Repeat([]byte{0x89, 0x50, 0x4e, 0x47}, 400))
	})
	router.GET("/assets/font.woff2", func(c *gin.Context) {
		c.Data(http.StatusOK, "font/woff2", bytes.Repeat([]byte("woff2data"), 200))
	})
	router.HEAD("/api/v1/settings/public", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.Status(http.StatusOK)
	})

	t.Run("below_512_bytes_not_compressed_but_varies", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/small", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, w.Header().Get("Content-Encoding"))
		assert.Contains(t, w.Header().Values("Vary"), "Accept-Encoding")
		assert.Equal(t, smallJSON, w.Body.String())
	})

	t.Run("204_and_304_not_compressed", func(t *testing.T) {
		for _, tc := range []struct {
			path string
			code int
		}{
			{"/api/v1/no-content", http.StatusNoContent},
			{"/api/v1/not-modified", http.StatusNotModified},
		} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Accept-Encoding", "br, gzip")
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.code, w.Code)
			assert.Empty(t, w.Header().Get("Content-Encoding"))
			assert.Empty(t, w.Body.Bytes())
		}
	})

	t.Run("pre_encoded_not_double_compressed", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/pre-encoded", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "br", w.Header().Get("Content-Encoding"))
		// Single brotli decode recovers original plaintext (proving no double compression).
		assert.Equal(t, strings.Repeat("already-compressed-", 100), string(decodeBody(t, "br", w.Body.Bytes())))
	})

	t.Run("binary_png_and_woff2_not_compressed", func(t *testing.T) {
		for _, p := range []string{"/api/v1/binary-image", "/assets/font.woff2"} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, p, nil)
			req.Header.Set("Accept-Encoding", "br, gzip")
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
			assert.Empty(t, w.Header().Get("Content-Encoding"), p)
		}
	})

	t.Run("head_request_bypassed", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodHead, "/api/v1/settings/public", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Empty(t, w.Header().Get("Content-Encoding"))
		assert.Empty(t, w.Body.Bytes())
	})
}

func TestCompressMiddleware_StrictlyBypassesGatewaySSEAndWebSockets(t *testing.T) {
	payload := `{"data":"` + strings.Repeat("streaming-gateway-payload-", 40) + `"}`

	router := gin.New()
	router.Use(Compress())

	bypassHandler := func(c *gin.Context) {
		// Verify writer was NOT wrapped by compressResponseWriter.
		_, wrapped := c.Writer.(*compressResponseWriter)
		assert.False(t, wrapped, "bypassed route must never wrap ResponseWriter: %s", c.Request.URL.Path)
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(payload))
	}

	router.POST("/v1/messages", bypassHandler)
	router.POST("/v1/chat/completions", bypassHandler)
	router.POST("/v1/responses", bypassHandler)
	router.GET("/v1/models", bypassHandler)
	router.POST("/v1beta/models/gemini-2.5-pro:streamGenerateContent", bypassHandler)
	router.POST("/antigravity/v1/messages", bypassHandler)
	router.POST("/backend-api/codex/responses", bypassHandler)
	router.POST("/responses", bypassHandler)
	router.POST("/messages/count_tokens", bypassHandler)
	router.POST("/chat/completions", bypassHandler)
	router.GET("/models", bypassHandler)
	router.GET("/models/:model", bypassHandler)
	router.GET("/api/v1/admin/ops/ws/qps", bypassHandler)
	router.POST("/api/v1/mcp", bypassHandler)
	router.GET("/events", bypassHandler)
	router.GET("/api/v1/admin/stream", bypassHandler)

	// Runtime SSE safety test on an arbitrary non-bypassed path:
	// ensures Flush() and text/event-stream are NEVER buffered.
	var flushedBeforeReturn bool
	router.GET("/api/v1/custom-sse", func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Writer.WriteHeader(http.StatusOK)
		_, _ = c.Writer.Write([]byte("data: event-1\n\n"))
		c.Writer.Flush()
		// Underlying recorder must already have the flushed event before handler returns.
		if rec, ok := c.Writer.(*compressResponseWriter); ok {
			flushedBeforeReturn = rec.state == compressStatePassthrough
		}
		_, _ = c.Writer.Write([]byte("data: " + strings.Repeat("chunk-", 120) + "\n\n"))
		c.Writer.Flush()
	})

	cases := []struct {
		name    string
		method  string
		path    string
		headers map[string]string
	}{
		{"v1_messages", http.MethodPost, "/v1/messages", nil},
		{"v1_chat_completions", http.MethodPost, "/v1/chat/completions", nil},
		{"v1_responses", http.MethodPost, "/v1/responses", nil},
		{"v1_models", http.MethodGet, "/v1/models", nil},
		{"v1beta_gemini", http.MethodPost, "/v1beta/models/gemini-2.5-pro:streamGenerateContent", nil},
		{"antigravity", http.MethodPost, "/antigravity/v1/messages", nil},
		{"backend_api_codex", http.MethodPost, "/backend-api/codex/responses", nil},
		{"root_responses", http.MethodPost, "/responses", nil},
		{"root_messages_count_tokens", http.MethodPost, "/messages/count_tokens", nil},
		{"root_chat_completions", http.MethodPost, "/chat/completions", nil},
		{"root_models", http.MethodGet, "/models", nil},
		{"root_model_with_auth", http.MethodGet, "/models/gpt-5", map[string]string{"Authorization": "Bearer sk-test"}},
		{"root_model_with_api_key", http.MethodGet, "/models/gpt-5", map[string]string{"x-api-key": "sk-test"}},
		{"root_model_accept_json", http.MethodGet, "/models/gpt-5", map[string]string{"Accept": "application/json"}},
		{"admin_ops_ws", http.MethodGet, "/api/v1/admin/ops/ws/qps", nil},
		{"mcp_transport", http.MethodPost, "/api/v1/mcp", nil},
		{"events_endpoint", http.MethodGet, "/events", nil},
		{"stream_endpoint", http.MethodGet, "/api/v1/admin/stream", nil},
		{"ws_upgrade_header", http.MethodGet, "/models/gpt-5", map[string]string{"Upgrade": "websocket", "Connection": "Upgrade"}},
		{"accept_sse_header", http.MethodGet, "/models/gpt-5", map[string]string{"Accept": "text/event-stream"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Accept-Encoding", "br, gzip")
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			router.ServeHTTP(w, req)

			require.Equal(t, http.StatusOK, w.Code)
			assert.Empty(t, w.Header().Get("Content-Encoding"))
			assert.Equal(t, payload, w.Body.String())
		})
	}

	t.Run("runtime_sse_zero_buffering", func(t *testing.T) {
		flushedBeforeReturn = false
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/custom-sse", nil)
		req.Header.Set("Accept-Encoding", "br, gzip")
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		assert.True(t, flushedBeforeReturn, "SSE must immediately switch to passthrough before return")
		assert.True(t, w.Flushed, "underlying writer must have been flushed")
		assert.Empty(t, w.Header().Get("Content-Encoding"))
		assert.Contains(t, w.Body.String(), "data: event-1\n\n")
	})
}
