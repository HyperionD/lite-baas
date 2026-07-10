package models

import "time"

// Menu 动态侧边栏菜单项。支持层级嵌套。
type Menu struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"` // 显示名称
	Path      string    `json:"path"` // 前端路由路径，空表示不可跳转
	Icon      string    `json:"icon"` // Element Plus 图标名称
	ParentID  *uint     `json:"parent_id"` // null=顶级菜单
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Children []Menu `json:"children,omitempty"` // 仅运行时构建树
}

// CreateMenuReq 创建菜单请求。
type CreateMenuReq struct {
	Name      string `json:"name" binding:"required,min=1,max=128"`
	Path      string `json:"path" binding:"max=256"`
	Icon      string `json:"icon" binding:"max=64"`
	ParentID  *uint  `json:"parent_id"`
	SortOrder int    `json:"sort_order"`
}

// UpdateMenuReq 更新菜单请求，所有字段可选。
type UpdateMenuReq struct {
	Name      *string `json:"name" binding:"omitempty,min=1,max=128"`
	Path      *string `json:"path" binding:"omitempty,max=256"`
	Icon      *string `json:"icon" binding:"omitempty,max=64"`
	ParentID  *uint   `json:"parent_id"`
	SortOrder *int    `json:"sort_order"`
}
