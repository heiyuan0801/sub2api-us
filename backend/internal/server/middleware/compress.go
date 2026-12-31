package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/andybalholm/brotli"
	"github.com/gin-gonic/gin"
)

const (
	// compressMinBytes avoids spending CPU or adding framing overhead on tiny payloads.
	compressMinBytes    = 512
	compressBrotliLevel = 4
	compressGzipLevel   = gzip.BestSpeed

	encodingBrotli = "br"
	encodingGzip   = "gzip"
)

var (
	brotliWriterPool = sync.Pool{
		New: func() any {
			return brotli.NewWriterLevel(io.Discard, compressBrotliLevel)
		},
	}
	gzipWriterPool = sync.Pool{
		New: func() any {
			w, _ := gzip.NewWriterLevel(io.Discard, compressGzipLevel)
			return w
		},
	}
)

// NegotiateContentEncoding parses an RFC 9110 Accept-Encoding header and picks
// the best supported encoding, preferring Brotli ("br") over Gzip ("gzip") on ties.
// Returns "", "br", or "gzip".
func NegotiateContentEncoding(acceptEncoding string) string {
	if strings.TrimSpace(acceptEncoding) == "" {
		return ""
	}

	var (
		brQ, gzipQ     float64
		hasBr, hasGzip bool
	)

	for _, part := range strings.Split(acceptEncoding, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		segments := strings.Split(part, ";")
		coding := strings.ToLower(strings.TrimSpace(segments[0]))
		if coding != encodingBrotli && coding != encodingGzip {
			continue
		}

		q := 1.0
		valid := true
		for _, param := range segments[1:] {
			param = strings.TrimSpace(param)
			if param == "" {
				continue
			}
			key, val, ok := strings.Cut(param, "=")
			if !ok {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(key), "q") {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
				if err != nil || parsed < 0 || parsed > 1 {
					valid = false
					break
				}
				q = parsed
			}
		}
		if !valid {
			continue
		}

		switch coding {
		case encodingBrotli:
			if !hasBr || q > brQ {
				brQ = q
				hasBr = true
			}
		case encodingGzip:
			if !hasGzip || q > gzipQ {
				gzipQ = q
				hasGzip = true
			}
		}
	}

	brAllowed := hasBr && brQ > 0
	gzipAllowed := hasGzip && gzipQ > 0
	switch {
	case brAllowed && (!gzipAllowed || brQ >= gzipQ):
		return encodingBrotli
	case gzipAllowed:
		return encodingGzip
	default:
		return ""
	}
}

// AppendVaryHeader adds token to the Vary response header if it is not already present,
// preserving existing Vary values such as Origin, Authorization, or Accept-Language.
func AppendVaryHeader(header http.Header, token string) {
	if header == nil || token == "" {
		return
	}
	for _, existing := range header.Values("Vary") {
		for _, item := range strings.Split(existing, ",") {
			if strings.EqualFold(strings.TrimSpace(item), token) {
				return
			}
		}
	}
	header.Add("Vary", token)
}

// Compress returns a lightweight HTTP compression middleware that negotiates
// Brotli (quality 4) over Gzip (BestSpeed) for compressible responses >= 512 bytes.
//
// All LLM gateway/proxy routes, WebSocket upgrades, SSE streams, HEAD requests,
// and already-compressed binary assets are strictly bypassed without buffering.
func Compress() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c == nil || c.Request == nil || shouldBypassCompression(c.Request) {
			c.Next()
			return
		}

		if hasUncompressibleAssetExtension(c.Request.URL.Path) {
			c.Next()
			return
		}

		encoding := NegotiateContentEncoding(c.GetHeader("Accept-Encoding"))
		if encoding == "" {
			AppendVaryHeader(c.Writer.Header(), "Accept-Encoding")
			c.Next()
			return
		}

		origWriter := c.Writer
		cw := &compressResponseWriter{
			ResponseWriter: origWriter,
			encoding:       encoding,
			status:         http.StatusOK,
		}
		c.Writer = cw

		finished := false
		defer func() {
			c.Writer = origWriter
			if !finished {
				cw.discard()
			}
		}()

		c.Next()
		cw.finalize()
		finished = true
	}
}

// shouldBypassCompression strictly excludes LLM gateway routes, WebSockets,
// SSE/streaming routes, HEAD/OPTIONS, and Range requests so they are never buffered.
func shouldBypassCompression(r *http.Request) bool {
	if r == nil || r.URL == nil {
		return true
	}

	if r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return true
	}

	// Never touch WebSocket / protocol upgrade connections.
	if strings.TrimSpace(r.Header.Get("Upgrade")) != "" || headerContainsToken(r.Header.Get("Connection"), "upgrade") {
		return true
	}

	// Never buffer SSE clients.
	if strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/event-stream") {
		return true
	}

	// Never re-encode partial range requests.
	if strings.TrimSpace(r.Header.Get("Range")) != "" {
		return true
	}

	reqPath := strings.TrimSpace(r.URL.Path)
	if reqPath == "" {
		return false
	}

	// Strictly bypass all LLM gateway & proxy paths.
	if isGatewayCompressionBypassPath(r, reqPath) {
		return true
	}

	// Strictly bypass management MCP transport (supports Streamable HTTP SSE),
	// WebSocket endpoints (e.g. /api/v1/admin/ops/ws/qps), and streaming/SSE routes.
	trimmed := strings.TrimRight(reqPath, "/")
	if trimmed == "/api/v1/mcp" ||
		trimmed == "/api/v1/admin/ops/ws" ||
		strings.HasPrefix(reqPath, "/api/v1/admin/ops/ws/") ||
		hasPathSegment(reqPath, "ws") ||
		hasPathSegment(reqPath, "sse") ||
		hasPathSegment(reqPath, "stream") ||
		trimmed == "/events" ||
		strings.HasSuffix(trimmed, "/events") {
		return true
	}

	return false
}

func isGatewayCompressionBypassPath(r *http.Request, reqPath string) bool {
	// Bare /models/:model serves public SSR HTML to unauthenticated browser GETs,
	// whereas authenticated / JSON / non-GET calls hit the LLM gateway route.
	if strings.HasPrefix(reqPath, "/models/") && reqPath != "/models/" {
		return isBareModelGatewayRequest(r)
	}

	return reqPath == "/v1" || strings.HasPrefix(reqPath, "/v1/") ||
		reqPath == "/v1beta" || strings.HasPrefix(reqPath, "/v1beta/") ||
		reqPath == "/antigravity" || strings.HasPrefix(reqPath, "/antigravity/") ||
		reqPath == "/backend-api" || strings.HasPrefix(reqPath, "/backend-api/") ||
		reqPath == "/responses" || strings.HasPrefix(reqPath, "/responses/") ||
		reqPath == "/messages" || strings.HasPrefix(reqPath, "/messages/") ||
		reqPath == "/chat/completions" ||
		reqPath == "/embeddings" ||
		reqPath == "/models" ||
		reqPath == "/alpha/search" ||
		reqPath == "/web_search" ||
		reqPath == "/x_search" ||
		reqPath == "/tts" ||
		reqPath == "/stt" ||
		reqPath == "/realtime" ||
		reqPath == "/custom-voices" || strings.HasPrefix(reqPath, "/custom-voices/") ||
		reqPath == "/contents/generations/tasks" || strings.HasPrefix(reqPath, "/contents/generations/tasks/") ||
		reqPath == "/v3/contents/generations/tasks" || strings.HasPrefix(reqPath, "/v3/contents/generations/tasks/") ||
		reqPath == "/api/v3/contents/generations/tasks" || strings.HasPrefix(reqPath, "/api/v3/contents/generations/tasks/") ||
		reqPath == "/services/aigc/video-generation/video-synthesis" ||
		reqPath == "/api/v1/services/aigc/video-generation/video-synthesis" ||
		strings.HasPrefix(reqPath, "/tasks/") || strings.HasPrefix(reqPath, "/api/v1/tasks/") ||
		strings.HasPrefix(reqPath, "/images/") ||
		reqPath == "/videos" || strings.HasPrefix(reqPath, "/videos/")
}

func isBareModelGatewayRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if r.Method != http.MethodGet {
		return true
	}
	if r.Header.Get("Authorization") != "" ||
		r.Header.Get("x-api-key") != "" ||
		r.Header.Get("x-goog-api-key") != "" ||
		r.Header.Get("api-key") != "" {
		return true
	}
	if q := r.URL.Query(); q.Has("key") || q.Has("client_version") {
		return true
	}
	accept := strings.ToLower(r.Header.Get("Accept"))
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func headerContainsToken(headerVal, token string) bool {
	if headerVal == "" {
		return false
	}
	for _, part := range strings.Split(headerVal, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

func hasPathSegment(reqPath, segment string) bool {
	for _, part := range strings.Split(reqPath, "/") {
		if strings.EqualFold(part, segment) {
			return true
		}
	}
	return false
}

func hasUncompressibleAssetExtension(reqPath string) bool {
	ext := strings.ToLower(path.Ext(reqPath))
	switch ext {
	case ".png", ".webp", ".woff2", ".woff", ".jpg", ".jpeg", ".gif", ".ico",
		".avif", ".mp4", ".webm", ".mp3", ".ogg", ".pdf", ".zip", ".gz", ".br", ".wasm":
		return true
	default:
		return false
	}
}

func isEventStreamContentType(contentType string) bool {
	return normalizeMediaType(contentType) == "text/event-stream"
}

func isCompressibleContentType(contentType string) bool {
	mediaType := normalizeMediaType(contentType)
	if mediaType == "" || mediaType == "text/event-stream" {
		return false
	}
	switch mediaType {
	case "text/html",
		"application/json",
		"application/xml",
		"text/xml",
		"text/plain",
		"application/rss+xml",
		"application/atom+xml",
		"application/javascript",
		"text/javascript",
		"text/css",
		"image/svg+xml":
		return true
	default:
		return strings.HasSuffix(mediaType, "+json") || strings.HasSuffix(mediaType, "+xml")
	}
}

func normalizeMediaType(contentType string) string {
	if contentType == "" {
		return ""
	}
	if idx := strings.IndexByte(contentType, ';'); idx >= 0 {
		contentType = contentType[:idx]
	}
	return strings.ToLower(strings.TrimSpace(contentType))
}

func statusDisallowsCompression(code int) bool {
	return code < 200 || code == http.StatusNoContent || code == http.StatusNotModified
}

type compressState uint8

const (
	compressStatePending compressState = iota
	compressStateCompressing
	compressStatePassthrough
)

type flushCloser interface {
	io.WriteCloser
	Flush() error
}

type compressResponseWriter struct {
	gin.ResponseWriter
	encoding    string
	state       compressState
	status      int
	wroteHeader bool
	pending     []byte
	compressor  flushCloser
}

func (w *compressResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *compressResponseWriter) Status() int {
	if w.state == compressStatePending && w.wroteHeader {
		return w.status
	}
	return w.ResponseWriter.Status()
}

func (w *compressResponseWriter) Size() int {
	if w.state == compressStatePending {
		if !w.wroteHeader && len(w.pending) == 0 {
			return w.ResponseWriter.Size()
		}
		return len(w.pending)
	}
	return w.ResponseWriter.Size()
}

func (w *compressResponseWriter) Written() bool {
	if w.state == compressStatePending {
		return w.wroteHeader || len(w.pending) > 0 || w.ResponseWriter.Written()
	}
	return w.ResponseWriter.Written()
}

func (w *compressResponseWriter) WriteHeader(code int) {
	if w.state == compressStatePassthrough {
		w.ResponseWriter.WriteHeader(code)
		return
	}
	if w.state == compressStateCompressing {
		return
	}

	w.status = code
	w.wroteHeader = true

	if w.mustPassthroughFromHeaders(code) {
		w.switchToPassthrough(false)
	}
}

func (w *compressResponseWriter) WriteHeaderNow() {
	if w.state == compressStatePending {
		w.switchToPassthrough(true)
		return
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *compressResponseWriter) Write(p []byte) (int, error) {
	if w.state == compressStatePassthrough {
		return w.ResponseWriter.Write(p)
	}
	if w.state == compressStateCompressing {
		return w.compressor.Write(p)
	}

	// Defense in depth: immediately passthrough on disallowed status, existing
	// Content-Encoding, SSE, or non-compressible Content-Type.
	if w.mustPassthroughFromHeaders(w.status) {
		if err := w.switchToPassthroughWithData(p); err != nil {
			return 0, err
		}
		return len(p), nil
	}

	if len(p) == 0 {
		return 0, nil
	}

	// Keep sniffing in pending buffer until the minimum threshold is reached.
	if len(w.pending)+len(p) < compressMinBytes {
		w.pending = append(w.pending, p...)
		return len(p), nil
	}

	// Determine Content-Type before deciding to compress.
	ct := w.Header().Get("Content-Type")
	if ct == "" {
		sample := w.pending
		if len(sample) < compressMinBytes {
			need := compressMinBytes - len(sample)
			if need > len(p) {
				need = len(p)
			}
			sniffBuf := make([]byte, 0, len(sample)+need)
			sniffBuf = append(sniffBuf, sample...)
			sniffBuf = append(sniffBuf, p[:need]...)
			sample = sniffBuf
		}
		ct = http.DetectContentType(sample)
		w.Header().Set("Content-Type", ct)
	}

	if !isCompressibleContentType(ct) {
		if err := w.switchToPassthroughWithData(p); err != nil {
			return 0, err
		}
		return len(p), nil
	}

	if err := w.startCompression(); err != nil {
		if passthroughErr := w.switchToPassthroughWithData(p); passthroughErr != nil {
			return 0, passthroughErr
		}
		return len(p), nil
	}

	if len(w.pending) > 0 {
		if _, err := w.compressor.Write(w.pending); err != nil {
			w.pending = nil
			return 0, err
		}
		w.pending = nil
	}
	return w.compressor.Write(p)
}

func (w *compressResponseWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *compressResponseWriter) Flush() {
	switch w.state {
	case compressStatePending:
		// Explicit Flush() indicates streaming/SSE; never hold back buffered bytes.
		w.switchToPassthrough(true)
		w.ResponseWriter.Flush()
	case compressStateCompressing:
		if w.compressor != nil {
			_ = w.compressor.Flush()
		}
		w.ResponseWriter.Flush()
	default:
		w.ResponseWriter.Flush()
	}
}

func (w *compressResponseWriter) mustPassthroughFromHeaders(statusCode int) bool {
	if statusDisallowsCompression(statusCode) {
		return true
	}
	if strings.TrimSpace(w.Header().Get("Content-Encoding")) != "" {
		return true
	}
	if ct := w.Header().Get("Content-Type"); ct != "" {
		if isEventStreamContentType(ct) || !isCompressibleContentType(ct) {
			return true
		}
	}
	return false
}

func (w *compressResponseWriter) switchToPassthrough(writeNow bool) {
	w.state = compressStatePassthrough
	if w.wroteHeader || len(w.pending) > 0 || writeNow {
		w.ResponseWriter.WriteHeader(w.status)
	}
	if len(w.pending) > 0 {
		_, _ = w.ResponseWriter.Write(w.pending)
		w.pending = nil
	} else if writeNow {
		w.ResponseWriter.WriteHeaderNow()
	}
}

func (w *compressResponseWriter) switchToPassthroughWithData(p []byte) error {
	w.state = compressStatePassthrough
	w.ResponseWriter.WriteHeader(w.status)
	if len(w.pending) > 0 {
		if _, err := w.ResponseWriter.Write(w.pending); err != nil {
			w.pending = nil
			return err
		}
		w.pending = nil
	}
	if len(p) > 0 {
		_, err := w.ResponseWriter.Write(p)
		return err
	}
	return nil
}

func (w *compressResponseWriter) startCompression() error {
	w.Header().Del("Content-Length")
	w.Header().Set("Content-Encoding", w.encoding)
	AppendVaryHeader(w.Header(), "Accept-Encoding")
	w.ResponseWriter.WriteHeader(w.status)

	switch w.encoding {
	case encodingBrotli:
		bw, ok := brotliWriterPool.Get().(*brotli.Writer)
		if !ok || bw == nil {
			bw = brotli.NewWriterLevel(io.Discard, compressBrotliLevel)
		}
		bw.Reset(w.ResponseWriter)
		w.compressor = bw
	case encodingGzip:
		gw, ok := gzipWriterPool.Get().(*gzip.Writer)
		if !ok || gw == nil {
			var err error
			gw, err = gzip.NewWriterLevel(io.Discard, compressGzipLevel)
			if err != nil {
				return err
			}
		}
		gw.Reset(w.ResponseWriter)
		w.compressor = gw
	default:
		return io.ErrUnexpectedEOF
	}
	w.state = compressStateCompressing
	return nil
}

func (w *compressResponseWriter) finalize() {
	switch w.state {
	case compressStateCompressing:
		if w.compressor != nil {
			_ = w.compressor.Close()
			w.releaseCompressor()
		}
	case compressStatePending:
		if len(w.pending) > 0 {
			ct := w.Header().Get("Content-Type")
			if ct == "" {
				ct = http.DetectContentType(w.pending)
			}
			if isCompressibleContentType(ct) && strings.TrimSpace(w.Header().Get("Content-Encoding")) == "" {
				AppendVaryHeader(w.Header(), "Accept-Encoding")
			}
			w.ResponseWriter.WriteHeader(w.status)
			_, _ = w.ResponseWriter.Write(w.pending)
			w.pending = nil
		} else if w.wroteHeader {
			w.ResponseWriter.WriteHeader(w.status)
		}
	}
}

func (w *compressResponseWriter) discard() {
	w.pending = nil
	if w.compressor != nil {
		w.releaseCompressor()
	}
}

func (w *compressResponseWriter) releaseCompressor() {
	switch c := w.compressor.(type) {
	case *brotli.Writer:
		c.Reset(io.Discard)
		brotliWriterPool.Put(c)
	case *gzip.Writer:
		c.Reset(io.Discard)
		gzipWriterPool.Put(c)
	}
	w.compressor = nil
}
