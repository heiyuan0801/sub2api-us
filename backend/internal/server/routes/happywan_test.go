package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestHappyWanNativeRoutes(t *testing.T) {
	router := newGatewayRoutesTestRouter(service.PlatformQwen)
	for _, prefix := range []string{"/api/v1", "/v1", ""} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, prefix+"/services/aigc/video-generation/video-synthesis", strings.NewReader(`{"model":"happywan-prime","input":{"prompt":"waves"}}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		require.NotEqual(t, http.StatusNotFound, w.Code, "POST "+prefix+"/services/aigc/video-generation/video-synthesis")

		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, prefix+"/tasks/task-1", nil))
		require.NotEqual(t, http.StatusNotFound, w.Code, "GET "+prefix+"/tasks/task-1")

		w = httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, prefix+"/tasks/task-1/cancel", nil))
		require.NotEqual(t, http.StatusNotFound, w.Code, "POST "+prefix+"/tasks/task-1/cancel")
	}
}

func TestHappyWanRejectsOtherPlatforms(t *testing.T) {
	for _, platform := range []string{service.PlatformOpenAI, service.PlatformGrok, service.PlatformAnthropic, service.PlatformGemini} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/services/aigc/video-generation/video-synthesis", strings.NewReader(`{"model":"happywan","input":{"prompt":"waves"}}`))
		req.Header.Set("Content-Type", "application/json")
		newGatewayRoutesTestRouter(platform).ServeHTTP(w, req)
		require.Equal(t, http.StatusForbidden, w.Code, platform)
	}
}
