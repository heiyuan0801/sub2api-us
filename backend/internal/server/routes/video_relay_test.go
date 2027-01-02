package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestVideoRelayRoutesAdmitVideoPlatform(t *testing.T) {
	router := newGatewayRoutesTestRouter(service.PlatformVideo)
	for _, path := range []string{"/v1/videos", "/v1/videos/generations", "/videos", "/videos/generations"} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{"model":"seedance2.6","prompt":"waves"}`))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)
		require.NotEqual(t, http.StatusNotFound, w.Code, "POST "+path)
	}
	for _, path := range []string{"/v1/videos/task-1", "/v1/videos/task-1/content", "/videos/task-1", "/videos/task-1/content"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		// Unbound task returns 404 from VideoRelay handler ("Video request not found"), NOT platform-unsupported 404.
		require.NotContains(t, w.Body.String(), "Videos API is not supported for this platform", "GET "+path)
	}
}

func TestVideoRelayRoutesRejectUnsupportedPlatforms(t *testing.T) {
	for _, platform := range []string{service.PlatformOpenAI, service.PlatformAnthropic, service.PlatformGemini} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/v1/videos", strings.NewReader(`{"model":"seedance2.6","prompt":"waves"}`))
		req.Header.Set("Content-Type", "application/json")
		newGatewayRoutesTestRouter(platform).ServeHTTP(w, req)
		require.Equal(t, http.StatusNotFound, w.Code, platform)
		require.Contains(t, w.Body.String(), "Videos API is not supported for this platform")
	}
}
