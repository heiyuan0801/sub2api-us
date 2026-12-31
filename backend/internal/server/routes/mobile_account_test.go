package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/stretchr/testify/require"
)

func TestMobileAccountNoAppleSetupAndRevokeAll(t *testing.T) {
	f := newMobileFixture(t)
	first := billingAccess(t, f, "profile offline_access devices")
	second := billingAccess(t, f, "profile offline_access devices")
	for _, path := range []string{"challenge", "bind", "unbind"} {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/mobile/apple/"+path, strings.NewReader("{}"))
		request.Header.Set("Authorization", "Bearer "+first)
		w := httptest.NewRecorder()
		f.router.ServeHTTP(w, request)
		require.Equal(t, 503, w.Code)
		require.Contains(t, w.Body.String(), "APPLE_AUTH_NOT_CONFIGURED")
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
	w, _ := f.getWithBearer(t, "/api/v1/mobile/account/deletion/"+strings.Repeat("1", 32), first)
	require.Equal(t, 401, w.Code)
	require.NoError(t, mobileauth.NewStore(f.client).RevokeAllForUser(context.Background(), 42))
	for _, access := range []string{first, second} {
		w, _ = f.getWithBearer(t, "/api/v1/mobile/me", access)
		require.Equal(t, 401, w.Code)
	}
}
