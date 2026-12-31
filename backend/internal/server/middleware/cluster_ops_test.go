package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/clusterops"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestBillingRequestsBypassDrainingInferenceNode(t *testing.T) {
	cfg := &config.Config{}
	cfg.Cluster.Enabled = true
	mgr := clusterops.NewManager(nil, nil, cfg, "test")
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(string(ContextKeyAPIKey), &service.APIKey{ID: 1, UserID: 2})
	}, ClusterGatewayOperations(mgr))
	router.POST("/*path", func(c *gin.Context) { c.Status(http.StatusOK) })
	for _, path := range []string{"/v1/messages", BillingRequestsPath + "/extra", BillingRequestsPath} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
		if path == BillingRequestsPath {
			require.Equal(t, http.StatusOK, w.Code)
		} else {
			require.Equal(t, http.StatusServiceUnavailable, w.Code)
			require.Contains(t, w.Body.String(), "node_draining")
		}
	}
}
