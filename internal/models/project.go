package models

import "time"

// Project 项目/应用，低代码平台中的顶层组织单元。
type Project struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:128;not null;uniqueIndex" json:"name"`
	Slug        string    `gorm:"size:128;not null;uniqueIndex" json:"slug"` // URL 安全标识
	Description string    `gorm:"type:text" json:"description"`
	Status      string    `gorm:"size:16;default:active" json:"status"` // active | archived
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Project) TableName() string {
	return "projects"
}

// CreateProjectReq 创建项目的请求体。
type CreateProjectReq struct {
	Name        string `json:"name" binding:"required,min=1,max=128"`
	Slug        string `json:"slug" binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=2000"`
}

// UpdateProjectReq 更新项目的请求体，所有字段可选。
type UpdateProjectReq struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	Status      *string `json:"status" binding:"omitempty,oneof=active archived"`
}
