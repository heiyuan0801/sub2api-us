package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterBlogRoutes(v1 *gin.RouterGroup, h *handler.BlogHandler, optionalJWT middleware.OptionalJWTAuthMiddleware, settings *service.SettingService, limiter *middleware.PanelRateLimiter) {
	if h == nil {
		return
	}
	blog := v1.Group("/blog", docsNoStore, limiter.PublicIP(), gin.HandlerFunc(optionalJWT), middleware.BackendModeUserGuard(settings))
	blog.GET("/posts", h.PublicList)
	blog.GET("/posts/:slug", h.Publication)
	blog.GET("/images/:image", h.Image)
}

func registerAdminBlogRoutes(admin *gin.RouterGroup, h *handler.BlogHandler) {
	if h == nil {
		return
	}
	posts := admin.Group("/blog/posts", docsNoStore)
	posts.GET("", h.AdminList)
	posts.POST("", h.SavePost)
	posts.POST("/import", h.ImportPosts)
	posts.GET("/:id", h.Post)
	posts.GET("/:id/translations", h.Translations)
	posts.POST("/:id/translations", h.QueueTranslations)
	posts.POST("/:id/images", h.UploadImage)
	posts.GET("/:id/images/:image", h.Image)
	posts.PUT("/:id", h.SavePost)
	posts.PUT("/:id/publication", h.ChangePublication)
	posts.DELETE("/:id", h.DeletePost)
}
