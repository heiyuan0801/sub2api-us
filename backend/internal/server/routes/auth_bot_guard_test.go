package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBlockScriptedRegisterUA(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/register", blockScriptedRegisterUA(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	reqBot := httptest.NewRequest(http.MethodPost, "/register", nil)
	reqBot.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) openmo-register")
	wBot := httptest.NewRecorder()
	r.ServeHTTP(wBot, reqBot)
	require.Equal(t, http.StatusForbidden, wBot.Code)
	require.Contains(t, wBot.Body.String(), "AUTOMATED_REGISTRATION_BLOCKED")

	reqNormal := httptest.NewRequest(http.MethodPost, "/register", nil)
	reqNormal.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	wNormal := httptest.NewRecorder()
	r.ServeHTTP(wNormal, reqNormal)
	require.Equal(t, http.StatusOK, wNormal.Code)
}
