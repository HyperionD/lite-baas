package router

import (
	"lite-baas/internal/middleware"
	"lite-baas/internal/repository"

	"github.com/gin-gonic/gin"
)

// registerManagementRoutes 注册管理 API 路由（均需认证）。
func registerManagementRoutes(v1 *gin.RouterGroup, h *Handlers, userRepo *repository.UserRepo, projectRepo *repository.ProjectRepo) {
	// 用户管理（需要 rbac:manage 权限）
	users := v1.Group("/users", middleware.RequireAnyPermission(userRepo, projectRepo, "rbac:manage"))
	{
		users.GET("", h.User.List)
		users.POST("", h.User.Create)
		users.GET("/:uid", h.User.Get)
		users.PUT("/:uid", h.User.Update)
		users.DELETE("/:uid", h.User.Delete)
		users.GET("/:uid/roles", h.User.GetRoles)
		users.PUT("/:uid/roles", h.User.SetRoles)
		users.DELETE("/:uid/roles", h.User.RemoveRole)
	}

	// 角色管理（需要 rbac:manage 权限）
	roles := v1.Group("/roles", middleware.RequireAnyPermission(userRepo, projectRepo, "rbac:manage"))
	{
		roles.GET("", h.Role.List)
		roles.POST("", h.Role.Create)
		roles.GET("/:rid", h.Role.Get)
		roles.PUT("/:rid", h.Role.Update)
		roles.DELETE("/:rid", h.Role.Delete)
		roles.PUT("/:rid/permissions", h.Role.SetPermissions)
	}

	// 组织管理（需要 rbac:manage 权限）
	orgs := v1.Group("/organizations", middleware.RequireAnyPermission(userRepo, projectRepo, "rbac:manage"))
	{
		orgs.GET("", h.Org.List)
		orgs.POST("", h.Org.Create)
		orgs.GET("/:oid", h.Org.Get)
		orgs.PUT("/:oid", h.Org.Update)
		orgs.DELETE("/:oid", h.Org.Delete)
	}

	// 项目 CRUD（需认证 + 项目级权限）
	projects := v1.Group("/projects")
	{
		projects.POST("", middleware.RequireAnyPermission(userRepo, projectRepo, "project:create"), h.Project.Create)
		projects.GET("", h.Project.List) // 列表由前端根据权限过滤
		projects.GET("/:pid", middleware.RequireAnyPermission(userRepo, projectRepo, "project:read"), h.Project.Get)
		projects.PUT("/:pid", middleware.RequireAnyPermission(userRepo, projectRepo, "project:update"), h.Project.Update)
		projects.DELETE("/:pid", middleware.RequireAnyPermission(userRepo, projectRepo, "project:delete"), h.Project.Delete)

		// 集合管理（嵌套在项目下）
		projects.POST("/:pid/collections", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:create"), h.Collection.Create)
		projects.GET("/:pid/collections", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:read"), h.Collection.List)
		projects.GET("/:pid/collections/:cid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:read"), h.Collection.Get)
		projects.PUT("/:pid/collections/:cid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:update"), h.Collection.Update)
		projects.DELETE("/:pid/collections/:cid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:delete"), h.Collection.Delete)

		// 字段管理（嵌套在集合下）
		projects.POST("/:pid/collections/:cid/fields", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:update"), h.Field.Add)
		projects.GET("/:pid/collections/:cid/fields/:fid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:read"), h.Field.Get)
		projects.PUT("/:pid/collections/:cid/fields/:fid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:update"), h.Field.Update)
		projects.DELETE("/:pid/collections/:cid/fields/:fid", middleware.RequireAnyPermission(userRepo, projectRepo, "collection:update"), h.Field.Delete)
	}
}
