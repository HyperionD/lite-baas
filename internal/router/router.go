package router

import (
	"io/fs"
	"net/http"
	"strings"

	"lite-baas/internal/appdev"
	"lite-baas/internal/baas"
	"lite-baas/internal/datasource"
	"lite-baas/internal/rbac"
	"lite-baas/internal/workflow"

	"github.com/gin-gonic/gin"
)

// Handlers 聚合所有 HTTP 处理器。
type Handlers struct {
	Collection   *baas.CollectionHandler
	Field        *baas.FieldHandler
	Data         *baas.DataHandler
	DataSource   *datasource.DataSourceHandler
	Auth         *rbac.AuthHandler
	User         *rbac.UserHandler
	Role         *rbac.RoleHandler
	Org          *rbac.OrgHandler
	Page         *appdev.PageHandler
	Menu         *appdev.MenuHandler
	Workflow     *workflow.WorkflowHandler
	License      *baas.LicenseHandler
	Announcement *baas.AnnouncementHandler
	Permission   *rbac.PermissionHandler
}

// Setup 创建 Gin 引擎，注册中间件和路由。
func Setup(h *Handlers, cfg *baas.Config, userRepo *rbac.UserRepo, permRepo *rbac.PermissionRepo) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	r.Use(baas.Logger())
	r.Use(baas.CORS())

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
		authed.Use(rbac.AuthMiddleware(userRepo, permRepo, cfg))
		{
			authed.GET("/auth/me", h.Auth.Me)
			authed.POST("/auth/refresh", h.Auth.RefreshToken)
			authed.GET("/me/menus", h.Menu.GetMyMenus)
			registerManagementRoutes(authed, h, userRepo)
		}

		appAPI := v1.Group("/app")
		appAPI.Use(rbac.AuthMiddleware(userRepo, permRepo, cfg))
		{
			appAPI.GET("/pages/:page_slug", h.Page.GetForRender)
			appAPI.GET("/pages/:page_slug/preview", h.Page.Preview)
		}

		data := v1.Group("/data/:collection_slug")
		data.Use(rbac.AuthMiddleware(userRepo, permRepo, cfg))
		{
			data.GET("", rbac.RequireDataPermission(permRepo, "read"), h.Data.List)
			data.POST("", rbac.RequireDataPermission(permRepo, "write"), h.Data.Create)
			data.GET("/:id", rbac.RequireDataPermission(permRepo, "read"), h.Data.Get)
			data.PUT("/:id", rbac.RequireDataPermission(permRepo, "write"), h.Data.Update)
			data.DELETE("/:id", rbac.RequireDataPermission(permRepo, "write"), h.Data.Delete)
		}
	}

	serveFrontend(r)
	return r
}

func serveFrontend(r *gin.Engine) {
	h := baas.Handler()
	if h == nil {
		return
	}
	indexHTML, err := fs.ReadFile(baas.DistFS(), "dist/index.html")
	if err != nil {
		indexHTML = nil
	}
	r.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})
	r.StaticFS("/assets", http.FS(baas.AssetsFS()))
	for _, path := range []string{"/favicon.svg", "/favicon.ico", "/icons.svg"} {
		p := path
		r.GET(p, func(c *gin.Context) {
			c.FileFromFS(strings.TrimPrefix(p, "/"), http.FS(baas.DistFS()))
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
