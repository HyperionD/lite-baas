package models

import "time"

// Collection 用户定义的数据表，对应一张物理 SQLite 表。
type Collection struct {
	ID          uint      `json:"id"`
	DbTableName string    `json:"table_name"`
	APISlug     string    `json:"api_slug"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Fields []Field `json:"fields,omitempty"` // 运行时手动填充，非 ORM 自动
}

// CreateCollectionReq 创建数据表的请求体。
type CreateCollectionReq struct {
	TableName   string           `json:"table_name" binding:"required,min=1,max=128"`
	APISlug     string           `json:"api_slug" binding:"max=128"`
	Description string           `json:"description" binding:"max=2000"`
	Fields      []CreateFieldReq `json:"fields" binding:"required,min=1,dive"`
}

// UpdateCollectionReq 更新数据表的请求体。
type UpdateCollectionReq struct {
	APISlug     *string `json:"api_slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}
