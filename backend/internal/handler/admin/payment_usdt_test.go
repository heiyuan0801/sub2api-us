package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLocalUSDTSettingsRequireAdminSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := new(PaymentHandler)
	for _, handler := range []gin.HandlerFunc{h.LocalUSDTReport, h.SaveLocalUSDT} {
		for _, tt := range []struct{ method, role string }{{"", ""}, {"jwt", "user"}, {"admin_api_key", "admin"}} {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Set("auth_method", tt.method)
			c.Set(string(middleware.ContextKeyUserRole), tt.role)
			handler(c)
			require.Equal(t, http.StatusForbidden, w.Code)
			require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
		}
	}
}

func TestSaveLocalUSDTRejectsMissingSubjectAndBadPayload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := new(PaymentHandler)

	// Missing auth subject -> 401
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/payment/bepusdt-local", strings.NewReader(`{}`))
	c.Set("auth_method", "jwt")
	c.Set(string(middleware.ContextKeyUserRole), "admin")
	h.SaveLocalUSDT(c)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))

	// Invalid JSON -> 400
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/admin/payment/bepusdt-local", strings.NewReader(`{bad`))
	c.Set("auth_method", "jwt")
	c.Set(string(middleware.ContextKeyUserRole), "admin")
	c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
	h.SaveLocalUSDT(c)
	require.Equal(t, http.StatusBadRequest, w.Code)
}
