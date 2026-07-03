package models

import "time"

// Field 字段定义，对应集合（表）中的一个列。
type Field struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	CollectionID uint      `gorm:"index;not null" json:"collection_id"`
	Name         string    `gorm:"size:128;not null" json:"name"`
	ColumnName   string    `gorm:"size:128;not null" json:"column_name"`
	FieldType    string    `gorm:"size:32;not null" json:"field_type"` // string | text | integer | float | boolean | datetime | json
	Required     bool      `gorm:"default:false" json:"required"`
	Unique       bool      `gorm:"default:false" json:"unique"`
	DefaultValue *string   `gorm:"size:512" json:"default_value"`
	MaxLength    *int      `json:"max_length"`
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	IsIndexed    bool      `gorm:"default:false" json:"is_indexed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Field) TableName() string {
	return "fields"
}

// SQLiteType 返回该字段类型对应的 SQLite 列类型。
func (f *Field) SQLiteType() string {
	switch f.FieldType {
	case "string":
		return "TEXT"
	case "text":
		return "TEXT"
	case "integer":
		return "INTEGER"
	case "float":
		return "REAL"
	case "boolean":
		return "INTEGER"
	case "datetime":
		return "DATETIME"
	case "json":
		return "TEXT"
	default:
		return "TEXT"
	}
}

// CreateFieldReq 添加字段的请求体。
type CreateFieldReq struct {
	Name         string  `json:"name" binding:"required,min=1,max=128"`
	FieldType    string  `json:"field_type" binding:"required,oneof=string text integer float boolean datetime json"`
	Required     bool    `json:"required"`
	Unique       bool    `json:"unique"`
	DefaultValue *string `json:"default_value"`
	MaxLength    *int    `json:"max_length"`
	SortOrder    int     `json:"sort_order"`
	IsIndexed    bool    `json:"is_indexed"`
}

// UpdateFieldReq 更新字段的请求体。
type UpdateFieldReq struct {
	Name         *string `json:"name" binding:"omitempty,min=1,max=128"`
	Required     *bool   `json:"required"`
	Unique       *bool   `json:"unique"`
	DefaultValue *string `json:"default_value"`
	MaxLength    *int    `json:"max_length"`
	SortOrder    *int    `json:"sort_order"`
	IsIndexed    *bool   `json:"is_indexed"`
}
