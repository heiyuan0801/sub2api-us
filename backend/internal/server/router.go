package server

import (
	"context"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/drain"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/Wei-Shaw/sub2api/internal/web"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const frameSrcRefreshTimeout = 5 * time.Second

// SetupRouter 配置路由器中间件和路由
func SetupRouter(
	r *gin.Engine,
	handlers *handler.Handlers,
	jwtAuth middleware2.JWTAuthMiddleware,
	optionalJWTAuth middleware2.OptionalJWTAuthMiddleware,
	adminAuth middleware2.AdminAuthMiddleware,
	apiKeyAuth middleware2.APIKeyAuthMiddleware,
	auditLog middleware2.AuditLogMiddleware,
	stepUpAuth middleware2.StepUpAuthMiddleware,
	apiKeyService *service.APIKeyService,
	subscriptionService *service.SubscriptionService,
	opsService *service.OpsService,
	settingService *service.SettingService,
	compositeResolver *service.CompositeRouteResolver,
	cfg *config.Config,
	redisClient *redis.Client,
) *gin.Engine {
	middleware2.SetIngressRejectRecorder(opsService)
	// 缓存 iframe 页面的 origin 列表，用于动态注入 CSP frame-src
	var cachedFrameOrigins atomic.Pointer[[]string]
	emptyOrigins := []string{}
	cachedFrameOrigins.Store(&emptyOrigins)

	refreshFrameOrigins := func() {
		ctx, cancel := context.WithTimeout(context.Background(), frameSrcRefreshTimeout)
		defer cancel()
		origins, err := settingService.GetFrameSrcOrigins(ctx)
		if err != nil {
			// 获取失败时保留已有缓存，避免 frame-src 被意外清空
			return
		}
		cachedFrameOrigins.Store(&origins)
	}
	refreshFrameOrigins() // 启动时初始化

	// 应用中间件
	r.Use(drain.TrackWebSocketSessions())
	r.Use(middleware2.RequestLogger())
	// 将客户端 IP + UA 注入 request context，供 token 签发/会话绑定/审计日志统一读取。
	// 解析模式按请求快照：兼容开关开启时信任原始转发头，关闭时使用 server.trusted_proxies。
	r.Use(middleware2.SessionBindingContext(cfg))
	r.Use(middleware2.Logger())
	r.Use(middleware2.CORS(cfg.CORS))
	r.Use(middleware2.SecurityHeaders(cfg.Security.CSP, func() []string {
		if p := cachedFrameOrigins.Load(); p != nil {
			return *p
		}
		return nil
	}))
	r.Use(middleware2.ServerTiming(cfg.Server.EnableServerTiming))
	r.Use(middleware2.Compress())
	r.GET("/g", routes.OpenMoGroupInvitation)

	// Serve embedded frontend with settings injection if available
	if web.HasEmbeddedFrontend() {
		frontendServer, err := web.NewFrontendServer(settingService) //nolint:staticcheck // SA4023: the !embed stub always errors; embed builds can return nil
		if err != nil {                                              //nolint:staticcheck // SA4023: see above
			log.Printf("Warning: Failed to create frontend server with settings injection: %v, using legacy mode", err)
			r.Use(web.ServeEmbeddedFrontend())
			settingService.SetOnUpdateCallback(refreshFrameOrigins)
		} else {
			var docs web.DocsIndex
			if handlers.Docs != nil {
				docs = handlers.Docs
			}
			var blog web.BlogIndex
			if handlers.Blog != nil {
				blog = handlers.Blog
			}
			var models web.ModelCatalogIndex
			if handlers.ModelPlaza != nil {
				models = web.NewPlazaGroupsCatalogIndex(handlers.ModelPlaza.PublicGroups)
			}
			seo := web.NewPublicSEO(func(ctx context.Context) (web.PublicSEOSettings, error) {
				settings, err := settingService.GetPublicSettings(ctx)
				if err != nil {
					return web.PublicSEOSettings{}, err
				}
				return web.PublicSEOSettings{
					SiteName:          settings.SiteName,
					SiteLogo:          settings.SiteLogo,
					FrontendURL:       settingService.GetFrontendURL(ctx),
					APIBaseURL:        settings.APIBaseURL,
					BackendMode:       settings.BackendModeEnabled,
					MarketPublic:      settings.ModelPlazaEnabled && !settings.ModelPlazaRequireAuth,
					CustomHome:        strings.TrimSpace(settings.HomeContent) != "",
					SiteSubtitle:      settings.SiteSubtitle,
					SupportEmail:      settings.SupportEmail,
					SupportDiscordURL: settings.SupportDiscordURL,
					StatusPageURL:     settings.StatusPageURL,
				}, nil
			}, cfg.Server.FrontendURL, docs, blog).WithModels(models)

			// Revalidate cached settings and branding after admin changes.
			settingService.SetOnUpdateCallback(func() {
				frontendServer.InvalidateCache()
				seo.Invalidate()
				refreshFrameOrigins()
			})
			r.Use(frontendServer.Middleware(seo.PageMetadata))
			methods := []string{http.MethodGet, http.MethodHead}
			r.Match(methods, "/robots.txt", gin.WrapF(seo.Robots))
			r.Match(methods, "/sitemap.xml", gin.WrapF(seo.Sitemap))
			r.Match(methods, "/llms.txt", gin.WrapF(seo.LLMsTxt))
			r.Match(methods, "/llms-full.txt", gin.WrapF(seo.LLMsFullTxt))
		}
	} else {
		settingService.SetOnUpdateCallback(refreshFrameOrigins)
	}

	// 注册路由
	registerRoutes(r, handlers, jwtAuth, optionalJWTAuth, adminAuth, apiKeyAuth, auditLog, stepUpAuth, apiKeyService, subscriptionService, opsService, settingService, compositeResolver, cfg, redisClient)

	return r
}

// registerRoutes 注册所有 HTTP 路由
func registerRoutes(
	r *gin.Engine,
	h *handler.Handlers,
	jwtAuth middleware2.JWTAuthMiddleware,
	optionalJWTAuth middleware2.OptionalJWTAuthMiddleware,
	adminAuth middleware2.AdminAuthMiddleware,
	apiKeyAuth middleware2.APIKeyAuthMiddleware,
	auditLog middleware2.AuditLogMiddleware,
	stepUpAuth middleware2.StepUpAuthMiddleware,
	apiKeyService *service.APIKeyService,
	subscriptionService *service.SubscriptionService,
	opsService *service.OpsService,
	settingService *service.SettingService,
	compositeResolver *service.CompositeRouteResolver,
	cfg *config.Config,
	redisClient *redis.Client,
) {
	// 通用路由（健康检查、状态等）
	routes.RegisterCommonRoutes(r)

	// API v1
	v1 := r.Group("/api/v1")

	// 面板 API 限流器：认证接口按用户 ID、公开接口按安全客户端 IP，
	// 防止高频刷管理面接口打爆数据库（阈值可在系统设置中调整）。
	panelRateLimiter := middleware2.NewPanelRateLimiter(redisClient, settingService)
	if h.Blog != nil {
		r.Match([]string{http.MethodGet, http.MethodHead}, web.BlogRSSPath, panelRateLimiter.PublicIP(),
			gin.WrapF(web.BlogRSS(settingService, h.Blog.LatestPublicPosts)))
	}

	// 注册各模块路由
	routes.RegisterAuthRoutes(v1, h, jwtAuth, auditLog, redisClient, settingService, panelRateLimiter)
	routes.RegisterMobileAuthRoutes(r, v1, h, jwtAuth, auditLog, redisClient, settingService, panelRateLimiter)
	routes.RegisterOpenMoSharedGroups(v1, h, redisClient, settingService)
	routes.RegisterUserRoutes(v1, h, jwtAuth, auditLog, settingService, panelRateLimiter)
	routes.RegisterModelPlazaRoutes(v1, h, optionalJWTAuth, settingService, panelRateLimiter)
	routes.RegisterPublicDownloadRoutes(v1, optionalJWTAuth, settingService, panelRateLimiter)
	routes.RegisterDocsRoutes(v1, h.Docs, optionalJWTAuth, settingService, panelRateLimiter)
	routes.RegisterBlogRoutes(v1, h.Blog, optionalJWTAuth, settingService, panelRateLimiter)
	routes.RegisterAdminRoutes(v1, h, adminAuth, auditLog, stepUpAuth, settingService, panelRateLimiter)
	routes.RegisterMCPRoutes(v1, h, auditLog, stepUpAuth, settingService, panelRateLimiter, cfg.CORS.AllowedOrigins, redisClient)
	routes.RegisterMCPOAuthRoutes(r, v1, h, redisClient)
	routes.RegisterGatewayRoutes(r, h, apiKeyAuth, apiKeyService, subscriptionService, opsService, settingService, compositeResolver, cfg, redisClient)
	routes.RegisterPaymentRoutes(v1, h.Payment, h.PaymentWebhook, h.Admin.Payment, jwtAuth, adminAuth, auditLog, settingService, panelRateLimiter, redisClient)

	handler.RegisterPageRoutes(v1, cfg.Pricing.DataDir, gin.HandlerFunc(jwtAuth), gin.HandlerFunc(adminAuth), settingService)
}
