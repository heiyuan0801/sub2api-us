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
		limit := int64(4096)
		if c.FullPath() == "/api/v1/mobile/apple/bind" {
			limit = 12288
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}

	oauth := r.Group("/oauth", mobileHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	oauth.POST("/token", mobileLimit("token", 60), mobile.Token)
	oauth.POST("/revoke", mobileLimit("revoke", 60), mobile.Revoke)

	mobileAPI := v1.Group("/mobile", mobileHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	mobileAPI.GET("/me", mobileLimit("me", 120), mobile.Me)
	mobileAPI.GET("/billing/summary", mobileLimit("billing", 60), mobile.BillingSummary)
	mobileAPI.GET("/billing/records", mobileLimit("billing-records", 60), mobile.BillingRecords)
	mobileAPI.GET("/account", mobileLimit("account", 60), mobile.Account)
	mobileAPI.POST("/apple/challenge", mobileLimit("apple-challenge", 10), mobile.AppleChallenge)
	mobileAPI.POST("/apple/bind", mobileLimit("apple-bind", 8), mobile.AppleBind)
	mobileAPI.POST("/apple/unbind", mobileLimit("apple-unbind", 5), mobile.AppleUnbind)
	mobileAPI.POST("/account/deletion/start", mobileLimit("delete-start", 5), mobile.StartDeletion)
	mobileAPI.POST("/account/deletion", mobileLimit("delete-confirm", 5), mobile.ConfirmDeletion)
	mobileAPI.GET("/account/deletion/:request_id", mobileLimit("delete-status", 15), mobile.DeletionStatus)

	reauth := v1.Group("/mobile/account/deletion", mobileHeaders, gin.HandlerFunc(jwtAuth), servermiddleware.BackendModeUserGuard(settingService))
	if panelRateLimiter != nil {
		reauth.Use(panelRateLimiter.Global())
	}
	reauth.POST("/reauth", mobileLimit("delete-reauth", 6), gin.HandlerFunc(auditLog), mobile.DeletionReauth)

	decision := v1.Group("/mobile/oauth")
	decision.Use(gin.HandlerFunc(jwtAuth))
	decision.Use(servermiddleware.BackendModeUserGuard(settingService))
	if panelRateLimiter != nil {
		decision.Use(panelRateLimiter.Global())
	}
	decision.POST("/decision", mobileHeaders, mobileLimit("decision", 30), gin.HandlerFunc(auditLog), mobile.Decision)
}
