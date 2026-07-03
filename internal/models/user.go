package models

import "time"

// ============================================================
// 组织模型
// ============================================================

// Organization 组织机构，用于多租户隔离。
type Organization struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;not null;uniqueIndex" json:"name"`
	Slug        string    `gorm:"size:128;not null;uniqueIndex" json:"slug"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateOrgReq 创建组织机构请求。
type CreateOrgReq struct {
	Name        string `json:"name" binding:"required,min=1,max=128"`
	Slug        string `json:"slug" binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=2000"`
}

// UpdateOrgReq 更新组织机构请求。
type UpdateOrgReq struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}

// ============================================================
// 用户模型
// ============================================================

// User 用户账号。
type User struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	Username       string        `gorm:"size:64;not null;uniqueIndex" json:"username"`
	PasswordHash   string        `gorm:"size:255;not null" json:"-"`
	Email          string        `gorm:"size:128" json:"email"`
	DisplayName    string        `gorm:"size:128" json:"display_name"`
	OrganizationID *uint         `gorm:"index" json:"organization_id"`
	Organization   *Organization `gorm:"foreignKey:OrganizationID" json:"organization,omitempty"`
	Status         string        `gorm:"size:16;default:active" json:"status"` // active / disabled
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// CreateUserReq 创建用户请求。
type CreateUserReq struct {
	Username       string `json:"username" binding:"required,min=1,max=64"`
	Password       string `json:"password" binding:"required,min=6,max=128"`
	Email          string `json:"email" binding:"max=128"`
	DisplayName    string `json:"display_name" binding:"max=128"`
	OrganizationID *uint  `json:"organization_id"`
}

// UpdateUserReq 更新用户请求。
type UpdateUserReq struct {
	Email          *string `json:"email" binding:"omitempty,max=128"`
	DisplayName    *string `json:"display_name" binding:"omitempty,max=128"`
	OrganizationID *uint   `json:"organization_id"`
	Status         *string `json:"status" binding:"omitempty,oneof=active disabled"`
	Password       *string `json:"password" binding:"omitempty,min=6,max=128"`
}

// LoginReq 登录请求。
type LoginReq struct {
	Username string `json:"username" binding:"required,min=1,max=64"`
	Password string `json:"password" binding:"required,min=1,max=128"`
}

// LoginResp 登录响应。
type LoginResp struct {
	Token        string `json:"token"`
	User         *User  `json:"user"`
	ExpiresIn    int64  `json:"expires_in"` // 秒
}

// ============================================================
// 角色模型
// ============================================================

// Role 角色定义。
// ProjectID 为 nil 表示全局角色（对所有项目生效）。
type Role struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	Name           string        `gorm:"size:128;not null" json:"name"`
	Slug           string        `gorm:"size:128;not null;uniqueIndex" json:"slug"`
	Description    string        `gorm:"type:text" json:"description"`
	IsSystem       bool          `gorm:"default:false" json:"is_system"`
	OrganizationID *uint         `gorm:"index" json:"organization_id"`
	Organization   *Organization `gorm:"foreignKey:OrganizationID" json:"organization,omitempty"`
	ProjectID      *uint         `gorm:"index" json:"project_id"`
	Project        *Project      `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`

	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

// CreateRoleReq 创建角色请求。
type CreateRoleReq struct {
	Name           string `json:"name" binding:"required,min=1,max=128"`
	Slug           string `json:"slug" binding:"required,min=1,max=128"`
	Description    string `json:"description" binding:"max=2000"`
	OrganizationID *uint  `json:"organization_id"`
	ProjectID      *uint  `json:"project_id"`
	PermissionIDs  []uint `json:"permission_ids"`
}

// UpdateRoleReq 更新角色请求。
type UpdateRoleReq struct {
	Name           *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug           *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description    *string `json:"description" binding:"omitempty,max=2000"`
	PermissionIDs  []uint  `json:"permission_ids"`
}

// ============================================================
// 权限模型
// ============================================================

// Permission 权限定义，如 "project:read"。
type Permission struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"size:128;not null;uniqueIndex" json:"code"`
	Name        string `gorm:"size:128;not null" json:"name"`
	Resource    string `gorm:"size:64;not null;index" json:"resource"`
	Action      string `gorm:"size:64;not null" json:"action"`
	Description string `gorm:"size:512" json:"description"`
}

// ============================================================
// 关联表模型
// ============================================================

// UserProjectRole 用户-角色绑定。
// 项目作用域由 Role.ProjectID 决定（nil = 全局角色）。
type UserProjectRole struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null;uniqueIndex:uk_user_role" json:"user_id"`
	RoleID    uint      `gorm:"index;not null;uniqueIndex:uk_user_role" json:"role_id"`
	CreatedAt time.Time `json:"created_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Role *Role `gorm:"foreignKey:RoleID" json:"role,omitempty"`
}

// RolePermission 角色-权限关联。
type RolePermission struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	RoleID       uint       `gorm:"index;not null;uniqueIndex:uk_role_permission" json:"role_id"`
	PermissionID uint       `gorm:"index;not null;uniqueIndex:uk_role_permission" json:"permission_id"`
	Role         *Role      `gorm:"foreignKey:RoleID" json:"-"`
	Permission   *Permission `gorm:"foreignKey:PermissionID" json:"permission,omitempty"`
}

// ============================================================
// 辅助请求体
// ============================================================

// SetUserRolesReq 为用户绑定角色的请求。
// 项目作用域由角色的 ProjectID 决定。
type SetUserRolesReq struct {
	RoleID uint `json:"role_id" binding:"required"`
}

// SetRolePermissionsReq 为角色设置权限的请求。
type SetRolePermissionsReq struct {
	PermissionIDs []uint `json:"permission_ids" binding:"required"`
}
