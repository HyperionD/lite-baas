package models

import "time"

// Collection 用户定义的数据表，对应一张物理 SQLite 表。
// 表名由用户直接指定，经校验后直接作为物理表名，同时也是 API 路径段。
type Collection struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ProjectID   uint      `gorm:"index;not null" json:"project_id"`
	DbTableName string    `gorm:"column:table_name;size:255;not null;uniqueIndex" json:"table_name"` // 表名（用户直接填写，支持中文）
	APISlug     string    `gorm:"size:128;not null" json:"api_slug"`                                 // API 路径段（默认同表名）
	Description string    `gorm:"type:text" json:"description"`
	IsSystem    bool      `gorm:"default:false" json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Fields  []Field  `gorm:"foreignKey:CollectionID" json:"fields,omitempty"`
	Project *Project `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
}

func (Collection) TableName() string {
	return "collections"
}

// CreateCollectionReq 创建数据表的请求体。
// 表名由用户直接填写，API 路径默认为表名（可选覆盖）。
type CreateCollectionReq struct {
	TableName   string           `json:"table_name" binding:"required,min=1,max=128"` // 表名（用户直接填写，支持中文）
	APISlug     string           `json:"api_slug" binding:"max=128"`                  // API 路径段（可选，默认同表名）
	Description string           `json:"description" binding:"max=2000"`
	Fields      []CreateFieldReq `json:"fields" binding:"required,min=1,dive"`
}

// UpdateCollectionReq 更新数据表的请求体。
type UpdateCollectionReq struct {
	APISlug     *string `json:"api_slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}
