package router

import (
	"lite-baas/internal/rbac"

	"github.com/gin-gonic/gin"
)

// registerManagementRoutes 注册管理 API 路由（均需认证）。
func registerManagementRoutes(v1 *gin.RouterGroup, h *Handlers, userRepo *rbac.UserRepo) {
	// 权限管理
	permissions := v1.Group("/permissions")
	{
		permissions.GET("", rbac.RequirePermission("role:read"), h.Permission.ListPermissions)
	}

	// 角色权限
	v1.GET("/roles/:rid/permissions", rbac.RequirePermission("role:read"), h.Permission.GetRolePermissions)
	v1.PUT("/roles/:rid/permissions", rbac.RequirePermission("role:permission"), h.Permission.SetRolePermissions)
	v1.GET("/roles/:rid/object-permissions/:type", rbac.RequirePermission("role:read"), h.Permission.GetRoleObjectPermissions)
	v1.PUT("/roles/:rid/object-permissions/:type", rbac.RequirePermission("role:permission"), h.Permission.SetRoleObjectPermissions)

	// 用户角色
	v1.PUT("/users/:uid/roles", rbac.RequirePermission("user:write"), h.User.SetRoles)
	v1.GET("/users/:uid/roles", rbac.RequirePermission("user:read"), h.User.GetRoles)

	// 当前用户权限
	v1.GET("/me/permissions", h.Permission.GetUserPermissions)

	// 集合管理
	collections := v1.Group("/collections")
	{
		collections.GET("", rbac.RequirePermission("collection:read"), h.Collection.List)
		collections.POST("", rbac.RequirePermission("collection:write"), h.Collection.Create)
		collections.GET("/:cid", rbac.RequirePermission("collection:read"), h.Collection.Get)
		collections.PUT("/:cid", rbac.RequirePermission("collection:write"), h.Collection.Update)
		collections.DELETE("/:cid", rbac.RequirePermission("collection:write"), h.Collection.Delete)

		// 字段管理
		collections.POST("/:cid/fields", rbac.RequirePermission("collection:write"), h.Field.Add)
		collections.GET("/:cid/fields/:fid", rbac.RequirePermission("collection:read"), h.Field.Get)
		collections.PUT("/:cid/fields/:fid", rbac.RequirePermission("collection:write"), h.Field.Update)
		collections.DELETE("/:cid/fields/:fid", rbac.RequirePermission("collection:write"), h.Field.Delete)
	}

	// 页面管理
	pages := v1.Group("/pages")
	{
		pages.GET("", rbac.RequirePermission("page:read"), h.Page.List)
		pages.POST("", rbac.RequirePermission("page:write"), h.Page.Create)
		pages.GET("/:pageId", rbac.RequirePermission("page:read"), h.Page.Get)
		pages.PUT("/:pageId", rbac.RequirePermission("page:write"), h.Page.Update)
		pages.DELETE("/:pageId", rbac.RequirePermission("page:write"), h.Page.Delete)

		// DSL 编辑
		pages.GET("/:pageId/draft", rbac.RequirePermission("page:write"), h.Page.GetDraft)
		pages.PUT("/:pageId/draft", rbac.RequirePermission("page:write"), h.Page.SaveDraft)

		// 发布
		pages.POST("/:pageId/publish", rbac.RequirePermission("page:write"), h.Page.Publish)
	}

	// 用户管理
	users := v1.Group("/users")
	{
		users.GET("", rbac.RequirePermission("user:read"), h.User.List)
		users.POST("", rbac.RequirePermission("user:write"), h.User.Create)
		users.GET("/:uid", rbac.RequirePermission("user:read"), h.User.Get)
		users.PUT("/:uid", rbac.RequirePermission("user:write"), h.User.Update)
		users.DELETE("/:uid", rbac.RequirePermission("user:write"), h.User.Delete)
	}

	// 角色管理
	roles := v1.Group("/roles")
	{
		roles.GET("", rbac.RequirePermission("role:read"), h.Role.List)
		roles.POST("", rbac.RequirePermission("role:write"), h.Role.Create)
		roles.GET("/:rid", rbac.RequirePermission("role:read"), h.Role.Get)
		roles.PUT("/:rid", rbac.RequirePermission("role:write"), h.Role.Update)
		roles.DELETE("/:rid", rbac.RequirePermission("role:write"), h.Role.Delete)
	}

	// 组织管理
	orgs := v1.Group("/organizations")
	{
		orgs.GET("", rbac.RequirePermission("org:read"), h.Org.List)
		orgs.POST("", rbac.RequirePermission("org:write"), h.Org.Create)
		orgs.GET("/:oid", rbac.RequirePermission("org:read"), h.Org.Get)
		orgs.PUT("/:oid", rbac.RequirePermission("org:write"), h.Org.Update)
		orgs.DELETE("/:oid", rbac.RequirePermission("org:write"), h.Org.Delete)
	}

	// 菜单管理
	menus := v1.Group("/menus")
	{
		menus.GET("", rbac.RequirePermission("menu:read"), h.Menu.List)
		menus.POST("", rbac.RequirePermission("menu:write"), h.Menu.Create)
		menus.GET("/:mid", rbac.RequirePermission("menu:read"), h.Menu.Get)
		menus.PUT("/:mid", rbac.RequirePermission("menu:write"), h.Menu.Update)
		menus.DELETE("/:mid", rbac.RequirePermission("menu:write"), h.Menu.Delete)
	}

	// 流程定义管理
	workflows := v1.Group("/workflows")
	{
		workflows.GET("", rbac.RequirePermission("workflow:read"), h.Workflow.ListDefs)
		workflows.POST("", rbac.RequirePermission("workflow:write"), h.Workflow.CreateDef)
		workflows.GET("/:wid", rbac.RequirePermission("workflow:read"), h.Workflow.GetDef)
		workflows.PUT("/:wid", rbac.RequirePermission("workflow:write"), h.Workflow.UpdateDef)
		workflows.DELETE("/:wid", rbac.RequirePermission("workflow:write"), h.Workflow.DeleteDef)
		workflows.GET("/:wid/definition", rbac.RequirePermission("workflow:read"), h.Workflow.GetDefinition)
		workflows.PUT("/:wid/definition", rbac.RequirePermission("workflow:write"), h.Workflow.SaveDefinition)
		workflows.POST("/:wid/publish", rbac.RequirePermission("workflow:write"), h.Workflow.PublishDef)
		// 启动实例
		workflows.POST("/:wid/instances", rbac.RequirePermission("instance:write"), h.Workflow.StartInstance)
	}

	// 流程实例（独立路由组，避免与 :wid 冲突）
	workflowInstances := v1.Group("/workflow-instances")
	{
		workflowInstances.GET("", rbac.RequirePermission("instance:read"), h.Workflow.ListInstances)
		workflowInstances.GET("/:iid", rbac.RequirePermission("instance:read"), h.Workflow.GetInstance)
		workflowInstances.POST("/:iid/cancel", rbac.RequirePermission("instance:write"), h.Workflow.CancelInstance)
	}

	// 流程任务
	workflowTasks := v1.Group("/workflow-tasks")
	{
		workflowTasks.GET("", rbac.RequirePermission("task:read"), h.Workflow.MyTasks)
		workflowTasks.GET("/:tid", rbac.RequirePermission("task:read"), h.Workflow.GetTask)
		workflowTasks.POST("/:tid/approve", rbac.RequirePermission("task:approve"), h.Workflow.ApproveTask)
		workflowTasks.POST("/:tid/reject", rbac.RequirePermission("task:approve"), h.Workflow.RejectTask)
	}

	// 授权管理
	licenseRoutes := v1.Group("/license")
	{
		licenseRoutes.GET("/status", rbac.RequirePermission("role:read"), h.License.Status)
		licenseRoutes.POST("/activate", rbac.RequirePermission("role:write"), h.License.Activate)
	}

	// 公告管理
	announcements := v1.Group("/announcements")
	{
		announcements.GET("", rbac.RequirePermission("announcement:read"), h.Announcement.List)
		announcements.POST("", rbac.RequirePermission("announcement:write"), h.Announcement.Create)
		announcements.PUT("/:id", rbac.RequirePermission("announcement:write"), h.Announcement.Update)
		announcements.DELETE("/:id", rbac.RequirePermission("announcement:write"), h.Announcement.Delete)
		announcements.GET("/latest", rbac.RequirePermission("announcement:read"), h.Announcement.GetLatest)
	}

	// 数据源管理
	ds := v1.Group("/datasources")
	{
		ds.GET("", rbac.RequirePermission("datasource:read"), h.DataSource.List)
		ds.POST("", rbac.RequirePermission("datasource:write"), h.DataSource.Create)
		ds.GET("/:id", rbac.RequirePermission("datasource:read"), h.DataSource.Get)
		ds.PUT("/:id", rbac.RequirePermission("datasource:write"), h.DataSource.Update)
		ds.DELETE("/:id", rbac.RequirePermission("datasource:write"), h.DataSource.Delete)
		ds.POST("/:id/test", rbac.RequirePermission("datasource:write"), h.DataSource.Test)
		ds.GET("/:id/tables", rbac.RequirePermission("datasource:read"), h.DataSource.Tables)
		ds.GET("/:id/tables/:tname/columns", rbac.RequirePermission("datasource:read"), h.DataSource.Columns)
	}
}
