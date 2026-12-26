package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes 注册用户相关路由（需要认证）
func RegisterUserRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth middleware.JWTAuthMiddleware,
	auditLog middleware.AuditLogMiddleware,
	settingService *service.SettingService,
	panelRateLimiter *middleware.PanelRateLimiter,
) {
	authenticated := v1.Group("")
	authenticated.Use(gin.HandlerFunc(jwtAuth))
	authenticated.Use(middleware.BackendModeUserGuard(settingService))
	// 面板全局按用户限流：防止单个账号高频刷接口打爆数据库
	authenticated.Use(panelRateLimiter.Global())
	// 用户管理面变更类操作入审计（含 TOTP 启用/禁用、step-up 验证、密码修改等安全事件）
	authenticated.Use(gin.HandlerFunc(auditLog))
	registerSupportTicketRoutes(authenticated, h.SupportTicket, false)
	{
		// 用户接口
		user := authenticated.Group("/user")
		{
			user.GET("/profile", h.User.GetProfile)
			user.GET("/billing-profile", h.User.GetBillingProfile)
			user.PUT("/billing-profile", h.User.UpdateBillingProfile)
			if h.GDPR != nil {
				user.GET("/trial-credit-status", h.GDPR.GetTrialCreditStatus)
				user.GET("/gdpr/export", h.GDPR.ExportData)
				user.POST("/gdpr/delete-account", h.GDPR.DeleteAccount)
			}
			if h.MCPOAuth != nil {
				user.GET("/mcp/config", h.MCPOAuth.ConnectionConfig)
				user.GET("/mcp/grants", h.MCPOAuth.ListGrants)
				user.DELETE("/mcp/grants/:id", h.MCPOAuth.RevokeGrant)
				user.GET("/mcp/authorize", h.MCPOAuth.Preview)
				user.POST("/mcp/authorize", h.MCPOAuth.Decide)
			}
			user.PUT("/password", h.User.ChangePassword)
			user.PUT("", h.User.UpdateProfile)
			user.GET("/aff", h.User.GetAffiliate)
			user.POST("/aff/transfer", h.User.TransferAffiliateQuota)
			user.POST("/account-bindings/email/send-code", h.User.SendEmailBindingCode)
			user.POST("/account-bindings/email", h.User.BindEmailIdentity)
			user.DELETE("/account-bindings/:provider", h.User.UnbindIdentity)
			user.POST("/auth-identities/bind/start", h.User.StartIdentityBinding)
			user.GET("/api-keys/:id/usage/daily", panelRateLimiter.Heavy(), h.Usage.GetMyAPIKeyDailyUsage)
			user.GET("/platform-quotas", h.User.GetMyPlatformQuotas)

			// 通知邮箱管理
			notifyEmail := user.Group("/notify-email")
			{
				notifyEmail.POST("/send-code", h.User.SendNotifyEmailCode)
				notifyEmail.POST("/verify", h.User.VerifyNotifyEmail)
				notifyEmail.PUT("/toggle", h.User.ToggleNotifyEmail)
				notifyEmail.DELETE("", h.User.RemoveNotifyEmail)
			}

			// 低余额告警状态与 Webhook 测试
			user.GET("/balance-notify/status", h.User.GetBalanceNotifyStatus)
			user.POST("/balance-notify/test-webhook", h.User.TestBalanceNotifyWebhook)

			// TOTP 双因素认证
			totp := user.Group("/totp")
			{
				totp.GET("/status", h.Totp.GetStatus)
				totp.GET("/verification-method", h.Totp.GetVerificationMethod)
				totp.POST("/send-code", h.Totp.SendVerifyCode)
				totp.POST("/setup", h.Totp.InitiateSetup)
				totp.POST("/enable", h.Totp.Enable)
				totp.POST("/disable", h.Totp.Disable)
				// 敏感操作二次验证：授予当前会话一段时间的 step-up 权限
				totp.POST("/step-up", h.Totp.StepUp)
			}

			passkeys := user.Group("/passkeys")
			{
				passkeys.GET("", h.Passkey.List)
				passkeys.POST("/register/begin", h.Passkey.BeginRegistration)
				passkeys.POST("/register/finish", h.Passkey.FinishRegistration)
				passkeys.PATCH("/:id", h.Passkey.Rename)
				passkeys.DELETE("/:id", h.Passkey.Delete)
			}
		}

		if h.RewardActivity != nil {
			v1.GET("/festival", h.RewardActivity.PublicFestival)
			authenticated.GET("/festival/me", h.RewardActivity.MyFestival)
			authenticated.GET("/festival/progress", h.RewardActivity.FestivalUser)
			authenticated.POST("/festival/actions", h.RewardActivity.FestivalActions)
			rewards := authenticated.Group("/reward-activities")
			rewards.GET("", h.RewardActivity.Status)
			rewards.POST("/check-in", h.RewardActivity.CheckIn)
			rewards.POST("/draw", h.RewardActivity.Draw)
		}

		// Stripe Auto Top-Up
		if h.AutoTopUp != nil {
			autoTopUp := authenticated.Group("/payment/auto-topup")
			{
				autoTopUp.GET("", h.AutoTopUp.GetConfig)
				autoTopUp.POST("/setup-intent", h.AutoTopUp.CreateSetupIntent)
				autoTopUp.PUT("", h.AutoTopUp.UpdateConfig)
				autoTopUp.DELETE("/payment-method", h.AutoTopUp.RemovePaymentMethod)
			}
		}

		// Team Workspaces
		if h.Team != nil {
			teams := authenticated.Group("/teams")
			{
				teams.GET("", h.Team.ListTeams)
				teams.POST("", h.Team.CreateTeam)
				teams.GET("/invites/:token", h.Team.PreviewInvite)
				teams.POST("/invites/:token/accept", h.Team.AcceptInvite)
				teams.GET("/:id", h.Team.GetTeam)
				teams.PUT("/:id", h.Team.UpdateTeam)
				teams.DELETE("/:id", h.Team.DeleteTeam)
				teams.POST("/:id/invites", h.Team.CreateInvite)
				teams.DELETE("/:id/invites/:inviteId", h.Team.RevokeInvite)
				teams.PUT("/:id/members/:userId", h.Team.UpdateMember)
				teams.DELETE("/:id/members/:userId", h.Team.RemoveMember)
				teams.GET("/:id/keys", h.Team.ListKeys)
				teams.POST("/:id/keys", h.Team.CreateKey)
				teams.DELETE("/:id/keys/:keyId", h.Team.RevokeKey)
				teams.GET("/:id/usage", h.Team.GetUsage)
			}
		}

		// API Key管理
		keys := authenticated.Group("/keys")
		{
			keys.GET("", h.APIKey.List)
			keys.GET("/:id", h.APIKey.GetByID)
			keys.POST("", h.APIKey.Create)
			keys.PUT("/:id", h.APIKey.Update)
			keys.DELETE("/:id", h.APIKey.Delete)
		}

		// 用户可用分组（非管理员接口）
		groups := authenticated.Group("/groups")
		{
			groups.GET("/available", h.APIKey.GetAvailableGroups)
			groups.GET("/rates", h.APIKey.GetUserGroupRates)
		}

		// 用户可用渠道（非管理员接口）
		channels := authenticated.Group("/channels")
		{
			channels.GET("/available", h.AvailableChannel.List)
		}

		// 使用记录（聚合统计属重查询，叠加更严格的按用户限流）
		usage := authenticated.Group("/usage")
		usage.Use(panelRateLimiter.Heavy())
		{
			usage.GET("", h.Usage.List)
			usage.GET("/errors", h.Usage.ListErrors)
			usage.GET("/errors/:id", h.Usage.GetErrorDetail)
			usage.GET("/:id", h.Usage.GetByID)
			usage.GET("/stats", h.Usage.Stats)
			// User dashboard endpoints
			usage.GET("/dashboard/stats", h.Usage.DashboardStats)
			usage.GET("/dashboard/trend", h.Usage.DashboardTrend)
			usage.GET("/dashboard/models", h.Usage.DashboardModels)
			usage.GET("/dashboard/snapshot-v2", h.Usage.DashboardSnapshotV2)
			usage.POST("/dashboard/api-keys-usage", h.Usage.DashboardAPIKeysUsage)
		}

		// 公告（用户可见）
		announcements := authenticated.Group("/announcements")
		{
			announcements.GET("", h.Announcement.List)
			announcements.GET("/history", h.Announcement.History)
			announcements.GET("/preferences", h.Announcement.Preferences)
			announcements.PUT("/preferences/:group_id", h.Announcement.UpdatePreference)
			announcements.GET("/:id", h.Announcement.GetByID)
			announcements.POST("/read-all", h.Announcement.MarkAllRead)
			announcements.POST("/:id/read", h.Announcement.MarkRead)
			announcements.POST("/:id/click", h.Announcement.Click)
		}

		// 卡密兑换
		redeem := authenticated.Group("/redeem")
		{
			redeem.POST("", h.Redeem.Redeem)
			redeem.GET("/history", h.Redeem.GetHistory)
		}

		// 用户订阅
		subscriptions := authenticated.Group("/subscriptions")
		{
			subscriptions.GET("", h.Subscription.List)
			subscriptions.GET("/active", h.Subscription.GetActive)
			subscriptions.GET("/progress", h.Subscription.GetProgress)
			subscriptions.GET("/summary", h.Subscription.GetSummary)
			subscriptions.PUT("/:id/overflow", h.Subscription.SetOverflow)
			subscriptions.PUT("/:id/auto-renew", h.Subscription.SetAutoRenew)
			subscriptions.POST("/:id/waffo-portal", h.Subscription.CreateWaffoPortal)
		}

		// 渠道监控（用户只读）
		monitors := authenticated.Group("/channel-monitors")
		{
			monitors.GET("", h.ChannelMonitor.List)
			monitors.GET("/:id/status", h.ChannelMonitor.GetStatus)
		}

		// V2 passive views require feature on + mode=v2.
		monitorV2 := authenticated.Group("/channel-monitor-v2")
		monitorV2.Use(panelRateLimiter.Heavy())
		monitorV2.Use(channelMonitorModeV2Guard(settingService))
		{
			monitorV2.GET("/dimensions", h.ChannelMonitorV2.Dimensions)
			monitorV2.GET("/snapshot", h.ChannelMonitorV2.Snapshot)
			monitorV2.GET("/models", h.ChannelMonitorV2.Models)
			monitorV2.GET("/matrix", h.ChannelMonitorV2.Matrix)
			monitorV2.GET("/errors", h.ChannelMonitorV2.Errors)
			monitorV2.GET("/users", h.ChannelMonitorV2.Users)
		}
	}
}
