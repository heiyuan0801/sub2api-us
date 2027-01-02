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

	// Streaming /content download succeeds and does NOT double-bill since already claimed.
	c, w = newContext(http.MethodGet, "/v1/videos/vtask-1/content", nil, "")
	h.VideoRelayContent(c)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "video/mp4", w.Header().Get("Content-Type"))
	require.Equal(t, "0123456789", w.Body.String())
	require.Len(t, bindings.billed, 1)
	slots.assertReleased(t)
}
