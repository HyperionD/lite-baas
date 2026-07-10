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
	Collection *handler.CollectionHandler
	Field      *handler.FieldHandler
	Data       *handler.DataHandler
	Auth       *handler.AuthHandler
	User       *handler.UserHandler
	Role       *handler.RoleHandler
	Org        *handler.OrgHandler
	Page       *handler.PageHandler
	Menu       *handler.MenuHandler
}

// Setup 创建 Gin 引擎，注册中间件和路由。
func Setup(h *Handlers, cfg *config.Config, userRepo *repository.UserRepo) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/login", h.Auth.Login)
			auth.POST("/register", h.Auth.Register)
		}

		authed := v1.Group("")
		authed.Use(middleware.AuthMiddleware(userRepo, cfg))
		{
			authed.GET("/auth/me", h.Auth.Me)
			authed.POST("/auth/refresh", h.Auth.RefreshToken)
			authed.GET("/me/menus", h.Menu.GetMyMenus)
			registerManagementRoutes(authed, h, userRepo)
		}

		appAPI := v1.Group("/app")
		appAPI.Use(middleware.AuthMiddleware(userRepo, cfg))
		{
			appAPI.GET("/pages/:page_slug", h.Page.GetForRender)
			appAPI.GET("/pages/:page_slug/preview", h.Page.Preview)
		}

		data := v1.Group("/data/:collection_slug")
		data.Use(middleware.AuthMiddleware(userRepo, cfg))
		{
			data.GET("", h.Data.List)
			data.POST("", h.Data.Create)
			data.GET("/:id", h.Data.Get)
			data.PUT("/:id", h.Data.Update)
			data.DELETE("/:id", h.Data.Delete)
		}
	}

	serveFrontend(r)
	return r
}

func serveFrontend(r *gin.Engine) {
	h := frontend.Handler()
	if h == nil {
		return
	}
	indexHTML, err := fs.ReadFile(frontend.DistFS(), "dist/index.html")
	if err != nil {
		indexHTML = nil
	}
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	r.StaticFS("/assets", http.FS(frontend.AssetsFS()))
	for _, path := range []string{"/favicon.svg", "/favicon.ico", "/icons.svg"} {
		p := path
		r.GET(p, func(c *gin.Context) {
			c.FileFromFS(strings.TrimPrefix(p, "/"), http.FS(frontend.DistFS()))
		})
	}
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
