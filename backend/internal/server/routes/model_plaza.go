package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterModelPlazaRoutes 注册模型广场路由。
//
// 挂 OptionalJWT：匿名可访问（开关与 require_auth 由 handler fail-closed 判定），
// 带 token 则识别用户以展示专属分组与个人倍率。
// BackendModeUserGuard 保证 backend 模式下广场不对非管理员开放（匿名无 role → 403）。
func RegisterModelPlazaRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	optionalJWT middleware.OptionalJWTAuthMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	plaza := v1.Group("/model-plaza")
	plaza.Use(panelRateLimiter.PublicIP())
	plaza.Use(gin.HandlerFunc(optionalJWT))
	plaza.Use(middleware.BackendModeUserGuard(settingService))
	{
		plaza.GET("", h.ModelPlaza.Get)
		plaza.GET("/performance", h.ModelPlaza.Performance)
	}

	// 公开真实分组列表（首页费用计算器等场景）：与模型广场共享 OptionalJWT 与限流策略，
	// 但不受 model_plaza_enabled 开关限制，且包含尚无模型的活跃非专属分组。
	public := v1.Group("/public")
	public.Use(panelRateLimiter.PublicIP())
	public.Use(gin.HandlerFunc(optionalJWT))
	public.Use(middleware.BackendModeUserGuard(settingService))
	{
		public.GET("/groups", h.ModelPlaza.GetPublicGroups)
		if h.Payment != nil {
			public.GET("/subscription-plans", h.Payment.GetPublicPlans)
		}
		if h.ChannelMonitor != nil {
			public.GET("/channel-monitors", h.ChannelMonitor.PublicList)
			public.GET("/channel-monitors/:id/status", h.ChannelMonitor.PublicStatus)
		}
	}
}
