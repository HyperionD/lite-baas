package rbac

import "time"

// 系统表名常量。
const (
	TableOrganizations = "organizations"
	TableUsers         = "users"
	TableRoles         = "roles"
)

// ============================================================
// 组织模型
// ============================================================

// Organization 组织机构，用于多租户隔离。
type Organization struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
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
	ID             uint          `json:"id"`
	Username       string        `json:"username"`
	PasswordHash   string        `json:"-"`
	Email          string        `json:"email"`
	DisplayName    string        `json:"display_name"`
	OrganizationID *uint         `json:"organization_id"`
	Organization   *Organization `json:"organization,omitempty"`
	Status         string        `json:"status"` // active / disabled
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
	Username   string `json:"username" binding:"required,min=1,max=64"`
	Password   string `json:"password" binding:"required,min=1,max=128"`
	RememberMe bool   `json:"remember_me"`
}

// LoginResp 登录响应。
type LoginResp struct {
	Token     string `json:"token"`
	User      *User  `json:"user"`
	ExpiresIn int64  `json:"expires_in"` // 秒
}

// ============================================================
// 角色模型
// ============================================================

// Role 角色定义。
type Role struct {
	ID             uint          `json:"id"`
	Name           string        `json:"name"`
	Slug           string        `json:"slug"`
	Description    string        `json:"description"`
	IsSystem       bool          `json:"is_system"`
	OrganizationID *uint         `json:"organization_id"`
	Organization   *Organization `json:"organization,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// CreateRoleReq 创建角色请求。
type CreateRoleReq struct {
	Name           string `json:"name" binding:"required,min=1,max=128"`
	Slug           string `json:"slug" binding:"required,min=1,max=128"`
	Description    string `json:"description" binding:"max=2000"`
	OrganizationID *uint  `json:"organization_id"`
}

// UpdateRoleReq 更新角色请求。
type UpdateRoleReq struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}
