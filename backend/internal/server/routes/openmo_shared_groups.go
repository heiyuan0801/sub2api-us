package routes

import (
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/desktopauth"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/middleware"
	"github.com/Wei-Shaw/sub2api/internal/mobileauth"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func RegisterOpenMoSharedGroups(v1 *gin.RouterGroup, h *handler.Handlers, client *redis.Client, settings *service.SettingService) {
	api := h.SharedGroupAPI(desktopauth.NewStore(client), mobileauth.NewStore(client))
	limiter := middleware.NewRateLimiter(client)
	base := v1.Group("/openmo", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("Referrer-Policy", "no-referrer")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
		c.Next()
	}, servermiddleware.BackendModeAuthGuard(settings))
	limitFor := func(key string, limit int) gin.HandlerFunc {
		return limiter.LimitWithOptions("openmo-groups-"+key, limit, time.Minute, middleware.RateLimitOptions{
			FailureMode: middleware.RateLimitFailClose, IPv6PrefixBits: 64,
		})
	}
	base.POST("/group-invites/preview", limitFor("preview", 20), api.Endpoint(api.Preview, false))
	base.POST("/group-invites/accept", limitFor("join", 20), api.Endpoint(api.Accept, false))
	group := base.Group("/groups")
	register := func(method, path, key string, limit int, action handler.GroupAction) {
		group.Handle(method, path, limitFor(key, limit), api.Endpoint(action, key == "messages"))
	}
	register(http.MethodGet, "", "list", 180, api.List)
	register(http.MethodPost, "", "create", 10, api.Create)
	register(http.MethodGet, "/:group_id", "detail", 180, api.Detail)
	register(http.MethodPatch, "/:group_id", "rename", 30, api.Rename)
	register(http.MethodPost, "/:group_id/dissolve", "dissolve", 10, api.Dissolve)
	register(http.MethodPost, "/:group_id/invites", "invite", 20, api.Invite)
	register(http.MethodGet, "/:group_id/invites", "invites", 60, api.Invites)
	register(http.MethodDelete, "/:group_id/invites/:invite_id", "revoke", 30, api.Revoke)
	register(http.MethodDelete, "/:group_id/members/:user_id", "remove", 30, api.RemoveMember)
	register(http.MethodPost, "/:group_id/companions", "add-bot", 30, api.AddCompanion)
	register(http.MethodPatch, "/:group_id/companions/:companion_id", "edit-bot", 30, api.EditCompanion)
	register(http.MethodDelete, "/:group_id/companions/:companion_id", "remove-bot", 30, api.RemoveCompanion)
	register(http.MethodGet, "/:group_id/messages", "messages", 240, api.Messages)
	register(http.MethodPost, "/:group_id/messages", "post", 90, api.Post)
	register(http.MethodPost, "/:group_id/read", "read", 120, api.Read)
}
