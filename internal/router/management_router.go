package router

import (
	"lite-baas/internal/repository"

	"github.com/gin-gonic/gin"
)

// registerManagementRoutes 注册管理 API 路由（均需认证）。
func registerManagementRoutes(v1 *gin.RouterGroup, h *Handlers, userRepo *repository.UserRepo) {
	// 集合管理（独立，不再嵌套在项目下）
	collections := v1.Group("/collections")
	{
		collections.GET("", h.Collection.List)
		collections.POST("", h.Collection.Create)
		collections.GET("/:cid", h.Collection.Get)
		collections.PUT("/:cid", h.Collection.Update)
		collections.DELETE("/:cid", h.Collection.Delete)

		// 字段管理（嵌套在集合下）
		collections.POST("/:cid/fields", h.Field.Add)
		collections.GET("/:cid/fields/:fid", h.Field.Get)
		collections.PUT("/:cid/fields/:fid", h.Field.Update)
		collections.DELETE("/:cid/fields/:fid", h.Field.Delete)
	}

	// 页面管理
	pages := v1.Group("/pages")
	{
		pages.GET("", h.Page.List)
		pages.POST("", h.Page.Create)
		pages.GET("/:pageId", h.Page.Get)
		pages.PUT("/:pageId", h.Page.Update)
		pages.DELETE("/:pageId", h.Page.Delete)

		// DSL 编辑
		pages.GET("/:pageId/draft", h.Page.GetDraft)
		pages.PUT("/:pageId/draft", h.Page.SaveDraft)

		// 发布
		pages.POST("/:pageId/publish", h.Page.Publish)
	}

	// 用户管理
	users := v1.Group("/users")
	{
		users.GET("", h.User.List)
		users.POST("", h.User.Create)
		users.GET("/:uid", h.User.Get)
		users.PUT("/:uid", h.User.Update)
		users.DELETE("/:uid", h.User.Delete)
	}

	// 角色管理
	roles := v1.Group("/roles")
	{
		roles.GET("", h.Role.List)
		roles.POST("", h.Role.Create)
		roles.GET("/:rid", h.Role.Get)
		roles.PUT("/:rid", h.Role.Update)
		roles.DELETE("/:rid", h.Role.Delete)
	}

	// 组织管理
	orgs := v1.Group("/organizations")
	{
		orgs.GET("", h.Org.List)
		orgs.POST("", h.Org.Create)
		orgs.GET("/:oid", h.Org.Get)
		orgs.PUT("/:oid", h.Org.Update)
		orgs.DELETE("/:oid", h.Org.Delete)
	}

	// 菜单管理
	menus := v1.Group("/menus")
	{
		menus.GET("", h.Menu.List)
		menus.POST("", h.Menu.Create)
		menus.GET("/:mid", h.Menu.Get)
		menus.PUT("/:mid", h.Menu.Update)
		menus.DELETE("/:mid", h.Menu.Delete)
	}
}
