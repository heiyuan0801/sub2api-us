package routes

import (
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RegisterMobileAuthRoutes(
	r *gin.Engine,
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth servermiddleware.JWTAuthMiddleware,
	auditLog servermiddleware.AuditLogMiddleware,
	redisClient *redis.Client,
	settingService *service.SettingService,
	panelRateLimiter *servermiddleware.PanelRateLimiter,
) {
	rateLimiter := middleware.NewRateLimiter(redisClient)
	mobile := h.MobileAuth(mobileauth.NewStore(redisClient))
	mobileLimit := func(name string, limit int) gin.HandlerFunc {
		return rateLimiter.LimitWithOptions("mobile-oauth-"+name, limit, time.Minute, middleware.RateLimitOptions{
			FailureMode:    middleware.RateLimitFailClose,
			IPv6PrefixBits: 64,
		})
	}
	mobileHeaders := func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		c.Next()
	}

	oauth := r.Group("/oauth", mobileHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	oauth.POST("/token", mobileLimit("token", 60), mobile.Token)
	oauth.POST("/revoke", mobileLimit("revoke", 60), mobile.Revoke)

	mobileAPI := v1.Group("/mobile", mobileHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	mobileAPI.GET("/me", mobileLimit("me", 120), mobile.Me)
	mobileAPI.GET("/billing/summary", mobileLimit("billing", 60), mobile.BillingSummary)

	decision := v1.Group("/mobile/oauth")
	decision.Use(gin.HandlerFunc(jwtAuth))
	decision.Use(servermiddleware.BackendModeUserGuard(settingService))
	if panelRateLimiter != nil {
		decision.Use(panelRateLimiter.Global())
	}
	decision.POST("/decision", mobileHeaders, mobileLimit("decision", 30), gin.HandlerFunc(auditLog), mobile.Decision)
}
