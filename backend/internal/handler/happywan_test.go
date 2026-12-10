//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestHappyWanHandlerLifecycleOwnershipAndOneShotBilling(t *testing.T) {
	h, slots, bindings, upstream := newGrokMediaSlotHandler(t, false, false, service.PlatformQwen)
	var owner int64
	upstream.call = func(req *http.Request, id int64) (*http.Response, error) {
		var body string
		switch {
		case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/video-synthesis"):
			require.Equal(t, "enable", req.Header.Get("X-DashScope-Async"))
			owner = id
			body = `{"output":{"task_status":"PENDING","task_id":"hw-task-1"},"request_id":"req-create"}`
		case req.Method == http.MethodGet:
			require.Equal(t, owner, id)
			body = `{"request_id":"req-status","output":{"task_id":"hw-task-1","task_status":"RUNNING"}}`
		case req.Method == http.MethodPost && strings.HasSuffix(req.URL.Path, "/cancel"):
			require.Equal(t, owner, id)
			body = `{"request_id":"req-cancel","output":{"task_id":"hw-task-1","task_status":"CANCELED"}}`
		}
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}

	newContext := func(method, path, body string) (*gin.Context, *httptest.ResponseRecorder) {
		c, w := grokMediaSlotContext(context.Background(), method == http.MethodPost && strings.Contains(path, "video-synthesis"))
		key, _ := middleware.GetAPIKeyFromContext(c)
		key.Group.Platform = service.PlatformQwen
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		c.Request = req
		c.Params = gin.Params{{Key: "task_id", Value: "hw-task-1"}}
		return c, w
	}

	// Reject non-JSON Content-Type on create.
	badC, badW := newContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", `{"model":"happywan","input":{"prompt":"hi"}}`)
	badC.Request.Header.Set("Content-Type", "text/plain")
	h.HappyWanVideoSynthesis(badC)
	require.Equal(t, http.StatusUnsupportedMediaType, badW.Code)

	// Create task -> sticky ownership & pending snapshot persisted.
	c, w := newContext(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", `{"model":"happywan-prime","input":{"prompt":"a cat running"},"parameters":{"resolution":"720P","duration":10}}`)
	h.HappyWanVideoSynthesis(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Positive(t, owner)
	require.Len(t, bindings.pending, 1)
	slots.assertReleased(t)

	// Poll status & cancel route to sticky owner.
	c, w = newContext(http.MethodGet, "/api/v1/tasks/hw-task-1", "")
	h.HappyWanTask(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	slots.assertReleased(t)

	c, w = newContext(http.MethodPost, "/api/v1/tasks/hw-task-1/cancel", "")
	h.HappyWanTask(c)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	slots.assertReleased(t)

	// Cross-user / cross-key / cross-group / wrong-task / cross-provider lookups return 404 without upstream call.
	for _, other := range []string{"user", "key", "group", "task", "provider"} {
		c, w = newContext(http.MethodGet, "/api/v1/tasks/hw-task-1", "")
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
			c.Params = gin.Params{{Key: "task_id", Value: "other"}}
		case "provider":
			c.Params = gin.Params{{Key: "request_id", Value: "hw-task-1"}}
		}
		before := upstream.calls
		if other == "provider" {
			h.GrokVideoStatus(c)
		} else {
			h.HappyWanTask(c)
		}
		require.Equal(t, http.StatusNotFound, w.Code, other+": "+w.Body.String())
		require.Equal(t, before, upstream.calls)
		slots.assertReleased(t)
	}

	// One-shot idempotent completion billing prefers status usage.SR & usage.duration (including >15s) and recovers model from pending.
	c, _ = newContext(http.MethodGet, "/api/v1/tasks/hw-task-1", "")
	key, _ := middleware.GetAPIKeyFromContext(c)
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	statusResult := &service.OpenAIForwardResult{
		ResponseID:           "happywan:hw-task-1",
		VideoCount:           1,
		VideoResolution:      service.VideoBillingResolution1080P,
		VideoDurationSeconds: 45,
	}
	for i := range 20 {
		billed := prepareHappyWanCompletionBilling(context.Background(), h, requestLogger(c, "test"), key, subject, statusResult.ResponseID, statusResult)
		if i == 0 {
			require.NotNil(t, billed)
			require.Equal(t, "happywan-prime", billed.BillingModel)
			require.Equal(t, 1, billed.VideoCount)
			require.Equal(t, service.VideoBillingResolution1080P, billed.VideoResolution)
			require.Equal(t, 45, billed.VideoDurationSeconds)
			require.Equal(t, service.StableGrokVideoBillingRequestID("happywan:hw-task-1"), billed.RequestID)
		} else {
			require.Nil(t, billed)
		}
	}
	require.Len(t, bindings.billed, 1)
}
