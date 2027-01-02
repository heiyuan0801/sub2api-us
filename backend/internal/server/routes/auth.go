package routes

import (
	"net/http"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	"github.com/Wei-Shaw/sub2api/internal/relayticket"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func blockScriptedRegisterUA() gin.HandlerFunc {
	return func(c *gin.Context) {
		ua := strings.ToLower(strings.TrimSpace(c.GetHeader("User-Agent")))
		if strings.Contains(ua, "openmo-register") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":    http.StatusForbidden,
				"message": "Automated registration clients are not allowed",
				"reason":  "AUTOMATED_REGISTRATION_BLOCKED",
			})
			return
		}
		c.Next()
	}
}

// RegisterAuthRoutes 注册认证相关路由
func RegisterAuthRoutes(
	v1 *gin.RouterGroup,
	h *handler.Handlers,
	jwtAuth servermiddleware.JWTAuthMiddleware,
	auditLog servermiddleware.AuditLogMiddleware,
	redisClient *redis.Client,
	settingService *service.SettingService,
	panelRateLimiter *servermiddleware.PanelRateLimiter,
) {
	// 创建速率限制器
	rateLimiter := middleware.NewRateLimiter(redisClient)
	// 跨所有注册入口共享的 24 小时单 IP / IPv6 /64 限流（防止同一代理或机器批量刷号）
	dailyRegLimit := rateLimiter.LimitWithOptions("auth-register-daily", 3, 24*time.Hour, middleware.RateLimitOptions{
		FailureMode:    middleware.RateLimitFailClose,
		IPv6PrefixBits: 64,
	})
	blockBotRegUA := blockScriptedRegisterUA()

	desktop := h.DesktopAuth(desktopauth.NewStore(redisClient))
	desktopLimit := func(name string, limit int) gin.HandlerFunc {
		return rateLimiter.LimitWithOptions("desktop-"+name, limit, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose, IPv6PrefixBits: 64,
		})
	}
	desktopHeaders := func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2048)
		c.Next()
	}
	device := v1.Group("/auth/desktop", desktopHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	device.POST("/start", desktopLimit("start", 20), desktop.Start)
	device.POST("/exchange", desktopLimit("exchange", 240), desktop.Exchange)
	device.POST("/me", desktopLimit("me", 120), desktop.Me)
	device.POST("/logout", desktopLimit("logout", 30), desktop.Logout)

	relay := handler.NewRelayTicketHandler(relayticket.NewStore(redisClient), desktop, h.MobileAuth(mobileauth.NewStore(redisClient)))
	deviceRelay := v1.Group("/relay", desktopHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	deviceRelay.POST("/ticket", desktopLimit("relay-ticket", 120), relay.Issue)
	deviceRelay.POST("/redeem", desktopLimit("relay-redeem", 3000), relay.Redeem)

	skillHub := v1.Group("/skillhub", desktopHeaders, servermiddleware.BackendModeAuthGuard(settingService))
	skillHub.POST("/ticket", desktopLimit("skillhub-ticket", 30), desktop.IssueSkillHubTicket)
	skillHub.POST("/redeem", desktopLimit("skillhub-redeem", 3000), desktop.RedeemSkillHubTicket)

	// 公开接口
	auth := v1.Group("/auth")
	auth.Use(servermiddleware.BackendModeAuthGuard(settingService))
	// 认证事件（登录/注册/2FA/token 刷新失败）入审计
	auth.Use(gin.HandlerFunc(auditLog))
	{
		// 注册/登录/2FA/验证码发送均属于高风险入口，增加服务端兜底限流（Redis 故障时 fail-close）
		auth.POST("/register", blockBotRegUA, rateLimiter.LimitWithOptions("auth-register", 3, time.Minute, middleware.RateLimitOptions{
			FailureMode:    middleware.RateLimitFailClose,
			IPv6PrefixBits: 64,
		}), dailyRegLimit, h.Auth.Register)
		auth.POST("/login", rateLimiter.LimitWithOptions("auth-login", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.Login)
		auth.POST("/login/2fa", rateLimiter.LimitWithOptions("auth-login-2fa", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.Login2FA)
		auth.POST("/passkey/login/begin", rateLimiter.LimitWithOptions("passkey-login-begin", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Passkey.BeginLogin)
		auth.POST("/passkey/login/finish", rateLimiter.LimitWithOptions("passkey-login-finish", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Passkey.FinishLogin)
		auth.POST("/send-verify-code", rateLimiter.LimitWithOptions("auth-send-verify-code", 5, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.SendVerifyCode)
		// Token刷新接口添加速率限制：每分钟最多 30 次（Redis 故障时 fail-close）
		auth.POST("/refresh", rateLimiter.LimitWithOptions("refresh-token", 30, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.RefreshToken)
		// 登出接口（公开，允许未认证用户调用以撤销Refresh Token）
		auth.POST("/logout", h.Auth.Logout)
		// 优惠码验证接口添加速率限制：每分钟最多 10 次（Redis 故障时 fail-close）
		auth.POST("/validate-promo-code", rateLimiter.LimitWithOptions("validate-promo", 10, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.ValidatePromoCode)
		// 邀请码验证接口添加速率限制：每分钟最多 10 次（Redis 故障时 fail-close）
		auth.POST("/validate-invitation-code", rateLimiter.LimitWithOptions("validate-invitation", 10, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.ValidateInvitationCode)
		// 忘记密码接口添加速率限制：每分钟最多 5 次（Redis 故障时 fail-close）
		auth.POST("/forgot-password", rateLimiter.LimitWithOptions("forgot-password", 5, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.ForgotPassword)
		// 重置密码接口添加速率限制：每分钟最多 10 次（Redis 故障时 fail-close）
		auth.POST("/reset-password", rateLimiter.LimitWithOptions("reset-password", 10, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.ResetPassword)
		auth.GET("/oauth/linuxdo/start", h.Auth.LinuxDoOAuthStart)
		auth.POST("/oauth/linuxdo/start", rateLimiter.LimitWithOptions("oauth-linuxdo-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.LinuxDoOAuthStart)
		auth.GET("/oauth/github/start", h.Auth.GitHubOAuthStart)
		auth.POST("/oauth/github/start", rateLimiter.LimitWithOptions("oauth-github-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.GitHubOAuthStart)
		auth.GET("/oauth/github/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.GitHubOAuthStart(c)
		})
		auth.GET("/oauth/github/callback", h.Auth.GitHubOAuthCallback)
		auth.POST("/oauth/github/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-github-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteGitHubOAuthRegistration,
		)
		auth.GET("/oauth/google/start", h.Auth.GoogleOAuthStart)
		auth.POST("/oauth/google/start", rateLimiter.LimitWithOptions("oauth-google-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.GoogleOAuthStart)
		auth.GET("/oauth/google/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.GoogleOAuthStart(c)
		})
		auth.GET("/oauth/google/callback", h.Auth.GoogleOAuthCallback)
		auth.POST("/oauth/google/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-google-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteGoogleOAuthRegistration,
		)
		auth.GET("/oauth/linuxdo/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.LinuxDoOAuthStart(c)
		})
		auth.GET("/oauth/linuxdo/callback", h.Auth.LinuxDoOAuthCallback)
		auth.GET("/oauth/wechat/start", h.Auth.WeChatOAuthStart)
		auth.POST("/oauth/wechat/start", rateLimiter.LimitWithOptions("oauth-wechat-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.WeChatOAuthStart)
		auth.GET("/oauth/wechat/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.WeChatOAuthStart(c)
		})
		auth.GET("/oauth/wechat/callback", h.Auth.WeChatOAuthCallback)
		auth.GET("/oauth/wechat/payment/start", h.Auth.WeChatPaymentOAuthStart)
		auth.GET("/oauth/wechat/payment/callback", h.Auth.WeChatPaymentOAuthCallback)
		auth.POST("/oauth/pending/exchange",
			rateLimiter.LimitWithOptions("oauth-pending-exchange", 20, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.ExchangePendingOAuthCompletion,
		)
		auth.POST("/oauth/pending/send-verify-code",
			rateLimiter.LimitWithOptions("oauth-pending-send-verify-code", 5, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.SendPendingOAuthVerifyCode,
		)
		auth.POST("/oauth/pending/create-account",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-pending-create-account", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CreatePendingOAuthAccount,
		)
		auth.POST("/oauth/pending/bind-login",
			rateLimiter.LimitWithOptions("oauth-pending-bind-login", 10, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.BindPendingOAuthLogin,
		)
		auth.POST("/oauth/linuxdo/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-linuxdo-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteLinuxDoOAuthRegistration,
		)
		auth.POST("/oauth/linuxdo/bind-login",
			rateLimiter.LimitWithOptions("oauth-linuxdo-bind-login", 20, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.BindLinuxDoOAuthLogin,
		)
		auth.POST("/oauth/linuxdo/create-account",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-linuxdo-create-account", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CreateLinuxDoOAuthAccount,
		)
		auth.POST("/oauth/wechat/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-wechat-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteWeChatOAuthRegistration,
		)
		auth.POST("/oauth/wechat/bind-login",
			rateLimiter.LimitWithOptions("oauth-wechat-bind-login", 20, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.BindWeChatOAuthLogin,
		)
		auth.POST("/oauth/wechat/create-account",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-wechat-create-account", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CreateWeChatOAuthAccount,
		)
		auth.GET("/oauth/oidc/start", h.Auth.OIDCOAuthStart)
		auth.POST("/oauth/oidc/start", rateLimiter.LimitWithOptions("oauth-oidc-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.OIDCOAuthStart)
		auth.GET("/oauth/oidc/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.OIDCOAuthStart(c)
		})
		auth.GET("/oauth/oidc/callback", h.Auth.OIDCOAuthCallback)
		auth.POST("/oauth/oidc/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-oidc-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteOIDCOAuthRegistration,
		)
		auth.POST("/oauth/oidc/bind-login",
			rateLimiter.LimitWithOptions("oauth-oidc-bind-login", 20, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.BindOIDCOAuthLogin,
		)
		auth.POST("/oauth/oidc/create-account",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-oidc-create-account", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CreateOIDCOAuthAccount,
		)
		auth.GET("/oauth/dingtalk/start", h.Auth.DingTalkOAuthStart)
		auth.POST("/oauth/dingtalk/start", rateLimiter.LimitWithOptions("oauth-dingtalk-start", 20, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose,
		}), h.Auth.DingTalkOAuthStart)
		auth.GET("/oauth/dingtalk/bind/start", func(c *gin.Context) {
			query := c.Request.URL.Query()
			query.Set("intent", "bind_current_user")
			c.Request.URL.RawQuery = query.Encode()
			h.Auth.DingTalkOAuthStart(c)
		})
		auth.GET("/oauth/dingtalk/callback", h.Auth.DingTalkOAuthCallback)
		auth.POST("/oauth/dingtalk/complete-registration",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-dingtalk-complete", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CompleteDingTalkOAuthRegistration,
		)
		auth.POST("/oauth/dingtalk/bind-login",
			rateLimiter.LimitWithOptions("oauth-dingtalk-bind-login", 20, time.Minute, middleware.RateLimitOptions{
				FailureMode: middleware.RateLimitFailClose,
			}),
			h.Auth.BindDingTalkOAuthLogin,
		)
		auth.POST("/oauth/dingtalk/create-account",
			blockBotRegUA,
			rateLimiter.LimitWithOptions("oauth-dingtalk-create-account", 3, time.Minute, middleware.RateLimitOptions{
				FailureMode:    middleware.RateLimitFailClose,
				IPv6PrefixBits: 64,
			}),
			dailyRegLimit,
			h.Auth.CreateDingTalkOAuthAccount,
		)
	}

	// 公开设置（无需认证）：每次请求都会查询 DB，按客户端 IP 兜底限流，
	// 防止匿名高频刷接口打爆数据库（反代内部地址会被自动跳过，不会误伤）。
	settings := v1.Group("/settings")
	settings.Use(panelRateLimiter.PublicIP())
	{
		settings.GET("/public", h.Setting.GetPublicSettings)
		settings.GET("/website-status", newWebsiteStatusHandler())
		settings.GET("/email-unsubscribe", h.Setting.UnsubscribeNotificationEmail)
		if h.Admin != nil && h.Admin.EmailBroadcast != nil {
			settings.GET("/marketing-unsubscribe", h.Admin.EmailBroadcast.HandleMarketingUnsubscribe)
			settings.POST("/marketing-unsubscribe", h.Admin.EmailBroadcast.HandleMarketingUnsubscribe)
		}
	}

	// 需要认证的当前用户信息
	authenticated := v1.Group("")
	authenticated.Use(gin.HandlerFunc(jwtAuth))
	authenticated.Use(servermiddleware.BackendModeUserGuard(settingService))
	// 面板全局按用户限流
	authenticated.Use(panelRateLimiter.Global())
	{
		authenticated.GET("/auth/me", h.Auth.GetCurrentUser)
		authenticated.POST("/auth/desktop/info", desktopHeaders, desktopLimit("info", 120), desktop.Info)
		authenticated.POST("/auth/desktop/decision", desktopHeaders, desktopLimit("decision", 30), gin.HandlerFunc(auditLog), desktop.Decision)
		// 撤销所有会话（需要认证）
		authenticated.POST("/auth/revoke-all-sessions", h.Auth.RevokeAllSessions)
		authenticated.POST("/auth/oauth/bind-token", h.Auth.PrepareOAuthBindAccessTokenCookie)
	}
}
