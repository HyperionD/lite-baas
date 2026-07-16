package router

import (
	"lite-baas/internal/rbac"

	"github.com/gin-gonic/gin"
)

// registerManagementRoutes 注册管理 API 路由（均需认证）。
func registerManagementRoutes(v1 *gin.RouterGroup, h *Handlers, userRepo *rbac.UserRepo) {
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

	// 流程定义管理
	workflows := v1.Group("/workflows")
	{
		workflows.GET("", h.Workflow.ListDefs)
		workflows.POST("", h.Workflow.CreateDef)
		workflows.GET("/:wid", h.Workflow.GetDef)
		workflows.PUT("/:wid", h.Workflow.UpdateDef)
		workflows.DELETE("/:wid", h.Workflow.DeleteDef)
		workflows.GET("/:wid/definition", h.Workflow.GetDefinition)
		workflows.PUT("/:wid/definition", h.Workflow.SaveDefinition)
		workflows.POST("/:wid/publish", h.Workflow.PublishDef)
		// 启动实例
		workflows.POST("/:wid/instances", h.Workflow.StartInstance)
	}

	// 流程实例（独立路由组，避免与 :wid 冲突）
	workflowInstances := v1.Group("/workflow-instances")
	{
		workflowInstances.GET("", h.Workflow.ListInstances)
		workflowInstances.GET("/:iid", h.Workflow.GetInstance)
		workflowInstances.POST("/:iid/cancel", h.Workflow.CancelInstance)
	}

	// 流程任务
	workflowTasks := v1.Group("/workflow-tasks")
	{
		workflowTasks.GET("", h.Workflow.MyTasks)
		workflowTasks.GET("/:tid", h.Workflow.GetTask)
		workflowTasks.POST("/:tid/approve", h.Workflow.ApproveTask)
		workflowTasks.POST("/:tid/reject", h.Workflow.RejectTask)
	}

	// 授权管理
	licenseRoutes := v1.Group("/license")
	{
		licenseRoutes.GET("/status", h.License.Status)
		licenseRoutes.POST("/activate", h.License.Activate)
	}

	// 公告管理
	announcements := v1.Group("/announcements")
	{
		announcements.GET("", h.Announcement.List)
		announcements.POST("", h.Announcement.Create)
		announcements.PUT("/:id", h.Announcement.Update)
		announcements.DELETE("/:id", h.Announcement.Delete)
		announcements.GET("/latest", h.Announcement.GetLatest)
	}

	// 数据源管理
	ds := v1.Group("/datasources")
	{
		ds.GET("", h.DataSource.List)
		ds.POST("", h.DataSource.Create)
		ds.GET("/:id", h.DataSource.Get)
		ds.PUT("/:id", h.DataSource.Update)
		ds.DELETE("/:id", h.DataSource.Delete)
		ds.POST("/:id/test", h.DataSource.Test)
		ds.GET("/:id/tables", h.DataSource.Tables)
		ds.GET("/:id/tables/:tname/columns", h.DataSource.Columns)
	}
}
