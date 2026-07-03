package router

import (
	"io/fs"
	"net/http"
	"strings"

	"lite-baas/internal/config"
	"lite-baas/internal/frontend"
	"lite-baas/internal/handler"
	"lite-baas/internal/middleware"
	"lite-baas/internal/repository"

	"github.com/gin-gonic/gin"
)

// Handlers 聚合所有 HTTP 处理器。
type Handlers struct {
	Project    *handler.ProjectHandler
	Collection *handler.CollectionHandler
	Field      *handler.FieldHandler
	Data       *handler.DataHandler
	Auth       *handler.AuthHandler
	User       *handler.UserHandler
	Role       *handler.RoleHandler
	Org        *handler.OrgHandler
}

// Setup 创建 Gin 引擎，注册中间件和路由。
func Setup(h *Handlers, cfg *config.Config, userRepo *repository.UserRepo, projectRepo *repository.ProjectRepo) *gin.Engine {
	r := gin.New()

	// 全局中间件
	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 认证路由（无需登录）
		auth := v1.Group("/auth")
		{
			auth.POST("/login", h.Auth.Login)
			auth.POST("/register", h.Auth.Register)
		}

		// 需要认证的路由组
		authed := v1.Group("")
		authed.Use(middleware.AuthMiddleware(userRepo, cfg))
		{
			// 认证相关（需登录）
			authed.GET("/auth/me", h.Auth.Me)
			authed.POST("/auth/refresh", h.Auth.RefreshToken)

			// 权限列表（需登录，只读）
			authed.GET("/permissions", h.Auth.GetPermissions)

			// 管理路由（需要认证，再在具体路由上加权限中间件）
			registerManagementRoutes(authed, h, userRepo, projectRepo)
		}

		// 数据 API（需要认证）
		data := v1.Group("/data/:project_slug/:collection_slug")
		data.Use(middleware.AuthMiddleware(userRepo, cfg))
		{
			data.GET("", middleware.RequireAnyPermission(userRepo, projectRepo, "data:read"), h.Data.List)
			data.POST("", middleware.RequireAnyPermission(userRepo, projectRepo, "data:create"), h.Data.Create)
			data.GET("/:id", middleware.RequireAnyPermission(userRepo, projectRepo, "data:read"), h.Data.Get)
			data.PUT("/:id", middleware.RequireAnyPermission(userRepo, projectRepo, "data:update"), h.Data.Update)
			data.DELETE("/:id", middleware.RequireAnyPermission(userRepo, projectRepo, "data:delete"), h.Data.Delete)
		}
	}

	// 前端静态文件（嵌入到二进制中）
	serveFrontend(r)

	return r
}

// serveFrontend 注册前端静态文件路由。
func serveFrontend(r *gin.Engine) {
	h := frontend.Handler()
	if h == nil {
		return
	}

	// 尝试读取 index.html 以用于 SPA fallback
	indexHTML, err := fs.ReadFile(frontend.DistFS(), "dist/index.html")
	if err != nil {
		indexHTML = nil
	}

	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	// 静态资源（JS / CSS / 图片 / 字体等）
	r.StaticFS("/assets", http.FS(frontend.AssetsFS()))

	// 其他常见静态文件
	for _, path := range []string{"/favicon.svg", "/favicon.ico", "/icons.svg"} {
		p := path
		r.GET(p, func(c *gin.Context) {
			c.FileFromFS(strings.TrimPrefix(p, "/"), http.FS(frontend.DistFS()))
		})
	}

	// SPA fallback: 非 API 路径均返回 index.html
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		if indexHTML != nil {
			c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
		}
	})
}
