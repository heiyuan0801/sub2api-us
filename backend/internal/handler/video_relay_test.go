//go:build unit

package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/requestmodel"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestVideoRelayHandlerLifecycleMultipartOwnershipAndOneShotBilling(t *testing.T) {
	h, slots, bindings, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformVideo)
	var owner int64
	upstream.call = func(req *http.Request, id int64) (*http.Response, error) {
		switch {
		case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/v1/videos"):
			owner = id
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"id":"vtask-1","object":"video","status":"queued","progress":0}`)),
			}, nil
		case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/vtask-1"):
			require.Equal(t, owner, id)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(`{"id":"vtask-1","status":"in_progress","progress":40}`)),
			}, nil
		case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/vtask-1/content"):
			require.Equal(t, owner, id)
			return &http.Response{
				StatusCode:    http.StatusOK,
				ContentLength: 10,
				Header:        http.Header{"Content-Type": []string{"video/mp4"}},
				Body:          io.NopCloser(strings.NewReader("0123456789")),
			}, nil
		default:
			t.Fatalf("unexpected upstream call: %s %s", req.Method, req.URL.String())
			return nil, nil
		}
	}

	newContext := func(method, path string, body []byte, contentType string) (*gin.Context, *httptest.ResponseRecorder) {
		c, w := grokMediaSlotContext(context.Background(), method == http.MethodPost)
		key, _ := middleware.GetAPIKeyFromContext(c)
		key.Group.Platform = service.PlatformVideo
		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		c.Request = req
		c.Params = gin.Params{{Key: "request_id", Value: "vtask-1"}}
		return c, w
	}

	// Multipart create with repeated reference_images + reference_videos must pass field conflict check & create task.
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	require.NoError(t, mw.WriteField("model", "seedance2.6"))
	require.NoError(t, mw.WriteField("prompt", "cinematic drone shot"))
	require.NoError(t, mw.WriteField("seconds", "15"))
	require.NoError(t, mw.WriteField("resolution", "4k"))
	f1, err := mw.CreateFormFile("reference_images", "a.jpg")
	require.NoError(t, err)
	_, _ = f1.Write([]byte("img1"))
	f2, err := mw.CreateFormFile("reference_images", "b.jpg")
	require.NoError(t, err)
	_, _ = f2.Write([]byte("img2"))
	v1, err := mw.CreateFormFile("reference_videos", "ref.mp4")
	require.NoError(t, err)
	_, _ = v1.Write([]byte("mp4bytes"))
	require.NoError(t, mw.Close())

	_, conflict := requestmodel.ConflictingField(mw.FormDataContentType(), mpBuf.Bytes())
	require.False(t, conflict, "repeated reference_images multipart fields must be permitted")

	c, w := newContext(http.MethodPost, "/v1/videos", mpBuf.Bytes(), mw.FormDataContentType())
	h.VideoRelayGeneration(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Positive(t, owner)
	require.Len(t, bindings.pending, 1)
	slots.assertReleased(t)

	// Poll status routes to sticky owner.
	c, w = newContext(http.MethodGet, "/v1/videos/vtask-1", nil, "")
	h.VideoRelayStatus(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	slots.assertReleased(t)

	// Cross-user / cross-key / cross-group / wrong-task / cross-provider lookups return 404 without upstream call.
	for _, other := range []string{"user", "key", "group", "task", "provider"} {
		c, w = newContext(http.MethodGet, "/v1/videos/vtask-1", nil, "")
		key, _ := middleware.GetAPIKeyFromContext(c)
		switch other {
		case "user":
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 11, Concurrency: 5})
		case "key":
			key.ID = 21
		case "group":
			group := int64(25)
			key.GroupID = &group
		case "task":
			c.Params = gin.Params{{Key: "request_id", Value: "other"}}
		case "provider":
			c.Params = gin.Params{{Key: "request_id", Value: "vtask-1"}}
		}
		before := upstream.calls
		if other == "provider" {
			h.GrokVideoStatus(c)
		} else {
			h.VideoRelayStatus(c)
		}
		require.Equal(t, http.StatusNotFound, w.Code, other+": "+w.Body.String())
		require.Equal(t, before, upstream.calls)
		slots.assertReleased(t)
	}

	// One-shot idempotent completion billing preserves HasReferenceVideo, ReferenceVideoSeconds, and 4K tier.
	c, _ = newContext(http.MethodGet, "/v1/videos/vtask-1", nil, "")
	key, _ := middleware.GetAPIKeyFromContext(c)
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	statusResult := &service.OpenAIForwardResult{
		ResponseID:            "video:vtask-1",
		VideoCount:            1,
		VideoResolution:       service.VideoBillingResolution4K,
		VideoDurationSeconds:  15,
		VideoReferenceSeconds: 8,
	}
	for i := range 20 {
		billed := prepareVideoRelayCompletionBilling(context.Background(), h, requestLogger(c, "test"), key, subject, statusResult.ResponseID, statusResult)
		if i == 0 {
			require.NotNil(t, billed)
			require.Equal(t, "seedance2.6", billed.BillingModel)
			require.Equal(t, 1, billed.VideoCount)
			require.Equal(t, service.VideoBillingResolution4K, billed.VideoResolution)
			require.Equal(t, 15, billed.VideoDurationSeconds)
			require.Equal(t, 8, billed.VideoReferenceSeconds)
			require.True(t, billed.VideoHasReferenceVideo)
			require.Equal(t, service.StableGrokVideoBillingRequestID("video:vtask-1"), billed.RequestID)
		} else {
			require.Nil(t, billed)
		}
	}
	require.Len(t, bindings.billed, 1)

	// Streaming /content download succeeds and does NOT double-bill since already claimed
	// (and skips redundant upstream status lookup when already claimed).
	callsBeforeContent := upstream.calls
	c, w = newContext(http.MethodGet, "/v1/videos/vtask-1/content", nil, "")
	h.VideoRelayContent(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "video/mp4", w.Header().Get("Content-Type"))
	require.Equal(t, "0123456789", w.Body.String())
	require.Len(t, bindings.billed, 1)
	require.Equal(t, callsBeforeContent+1, upstream.calls, "already-claimed /content must not issue extra status call")
	slots.assertReleased(t)
}

func TestVideoRelayDownloadFirstWaitsForFinalReferenceVideoUsage(t *testing.T) {
	t.Run("content download while provisional defers billing until final status carries reference_video_seconds", func(t *testing.T) {
		h, slots, bindings, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformVideo)
		statusCalls := 0
		upstream.call = func(req *http.Request, _ int64) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/v1/videos"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"pix-1","status":"queued"}`)),
				}, nil
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/pix-1/content"):
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: 6,
					Header:        http.Header{"Content-Type": []string{"video/mp4"}},
					Body:          io.NopCloser(strings.NewReader("MP4BIN")),
				}, nil
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/pix-1"):
				statusCalls++
				if statusCalls == 1 {
					// First status check (triggered by /content) is still provisional (missing 10s ref video).
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(`{"id":"pix-1","model":"pixverse-v7","status":"completed","usage":{"state":"provisional","seconds":60,"resolution":"2k"}}`)),
					}, nil
				}
				// Subsequent status poll returns final usage including 10s reference video.
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"pix-1","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`)),
				}, nil
			default:
				t.Fatalf("unexpected upstream call: %s %s", req.Method, req.URL.String())
				return nil, nil
			}
		}

		newCtx := func(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
			c, w := grokMediaSlotContext(context.Background(), method == http.MethodPost)
			key, _ := middleware.GetAPIKeyFromContext(c)
			key.Group.Platform = service.PlatformVideo
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			if body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			c.Request = req
			c.Params = gin.Params{{Key: "request_id", Value: "pix-1"}}
			return c, w
		}

		// 1) Create PixVerse 60s @ 2K with a reference video -> enqueues reconcile task.
		c, w := newCtx(http.MethodPost, "/v1/videos", `{"model":"pixverse-v7","prompt":"ocean","seconds":60,"resolution":"2k","reference_videos":["https://example.com/ref.mp4"]}`)
		h.VideoRelayGeneration(c)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Len(t, bindings.reconcile, 1)
		slots.assertReleased(t)

		// 2) User downloads /content BEFORE final usage is confirmed -> delivers video, MUST NOT claim or underbill $10.20!
		c, w = newCtx(http.MethodGet, "/v1/videos/pix-1/content", "")
		h.VideoRelayContent(c)
		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, "MP4BIN", w.Body.String())
		require.Equal(t, 1, statusCalls)
		require.Empty(t, bindings.billed, "provisional /content download must not burn one-shot claim")
		require.Len(t, bindings.reconcile, 1, "unsettled task must remain in background reconcile index")
		slots.assertReleased(t)

		// 3) User polls /status when upstream returns final usage -> claims once with full 60s + 10s ref video!
		c, _ = newCtx(http.MethodGet, "/v1/videos/pix-1", "")
		key, _ := middleware.GetAPIKeyFromContext(c)
		subject, _ := middleware.GetAuthSubjectFromContext(c)
		finalStatus := &service.OpenAIForwardResult{
			ResponseID:            "video:pix-1",
			Model:                 "pixverse-v7",
			VideoCount:            1,
			VideoCompleted:        true,
			VideoUsageState:       "final",
			VideoHasUsage:         true,
			VideoResolution:       service.VideoBillingResolution2K,
			VideoDurationSeconds:  60,
			VideoReferenceSeconds: 10,
		}
		billed := prepareVideoRelayCompletionBilling(context.Background(), h, requestLogger(c, "test"), key, subject, "video:pix-1", finalStatus)
		require.NotNil(t, billed)
		require.Equal(t, 60, billed.VideoDurationSeconds)
		require.Equal(t, 10, billed.VideoReferenceSeconds)
		require.True(t, billed.VideoHasReferenceVideo)
		require.Equal(t, service.VideoBillingResolution2K, billed.VideoResolution)
		require.Len(t, bindings.billed, 1)
	})

	t.Run("content download when upstream is already final settles once and subsequent downloads skip status lookup", func(t *testing.T) {
		h, slots, bindings, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformVideo)
		statusCalls := 0
		upstream.call = func(req *http.Request, _ int64) (*http.Response, error) {
			switch {
			case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/v1/videos"):
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"pix-2","status":"queued"}`)),
				}, nil
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/pix-2/content"):
				return &http.Response{
					StatusCode:    http.StatusOK,
					ContentLength: 6,
					Header:        http.Header{"Content-Type": []string{"video/mp4"}},
					Body:          io.NopCloser(strings.NewReader("MP4BIN")),
				}, nil
			case req.Method == http.MethodGet && strings.HasSuffix(req.URL.Path, "/v1/videos/pix-2"):
				statusCalls++
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(strings.NewReader(`{"id":"pix-2","model":"pixverse-v7","status":"completed","usage":{"state":"final","seconds":60,"resolution":"2k","reference_video_seconds":10}}`)),
				}, nil
			default:
				t.Fatalf("unexpected upstream call: %s %s", req.Method, req.URL.String())
				return nil, nil
			}
		}

		newCtx := func(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
			c, w := grokMediaSlotContext(context.Background(), method == http.MethodPost)
			key, _ := middleware.GetAPIKeyFromContext(c)
			key.Group.Platform = service.PlatformVideo
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			if body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			c.Request = req
			c.Params = gin.Params{{Key: "request_id", Value: "pix-2"}}
			return c, w
		}

		c, w := newCtx(http.MethodPost, "/v1/videos", `{"model":"pixverse-v7","prompt":"ocean","seconds":60,"resolution":"2k","reference_videos":["https://example.com/ref.mp4"]}`)
		h.VideoRelayGeneration(c)
		require.Equal(t, http.StatusOK, w.Code)
		slots.assertReleased(t)

		// Direct /content download fetches upstream status once, confirms final usage, claims once, and clears reconcile index.
		c, w = newCtx(http.MethodGet, "/v1/videos/pix-2/content", "")
		h.VideoRelayContent(c)
		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, 1, statusCalls)
		require.Len(t, bindings.billed, 1)
		require.Empty(t, bindings.reconcile)
		slots.assertReleased(t)

		// Second /content download (e.g. video player Range seek) does NOT hit upstream status again.
		c, w = newCtx(http.MethodGet, "/v1/videos/pix-2/content", "")
		h.VideoRelayContent(c)
		require.Equal(t, http.StatusOK, w.Code)
		require.Equal(t, 1, statusCalls)
		require.Len(t, bindings.billed, 1)
		slots.assertReleased(t)
	})
}
