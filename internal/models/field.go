package models

import "time"

// Field 字段定义，对应集合（表）中的一个列。
type Field struct {
	ID           uint      `json:"id"`
	CollectionID uint      `json:"collection_id"`
	Name         string    `json:"name"`
	ColumnName   string    `json:"column_name"`
	FieldType    string    `json:"field_type"` // text | integer | real | boolean | time | blob
	Required     bool      `json:"required"`
	Unique       bool      `json:"unique"`
	DefaultValue *string   `json:"default_value"`
	MaxLength    *int      `json:"max_length"`
	SortOrder    int       `json:"sort_order"`
	IsIndexed    bool      `json:"is_indexed"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SQLiteType 返回该字段类型对应的 SQLite 列类型。
func (f *Field) SQLiteType() string {
	switch f.FieldType {
	case "text":
		return "TEXT"
	case "integer", "boolean", "time": // time 以 INTEGER 存储 Unix 时间戳
		return "INTEGER"
	case "real":
		return "REAL"
	case "blob":
		return "BLOB"
	default:
		return "TEXT"
	}
}

// CreateFieldReq 添加字段的请求体。
type CreateFieldReq struct {
	Name         string  `json:"name" binding:"required,min=1,max=128"`
	FieldType    string  `json:"field_type" binding:"required,oneof=text integer real boolean time blob"`
	Unique       bool    `json:"unique"`
	DefaultValue *string `json:"default_value"`
	MaxLength    *int    `json:"max_length"`
	SortOrder    int     `json:"sort_order"`
	IsIndexed    bool    `json:"is_indexed"`
}

type UpdateFieldReq struct {
	Name         *string `json:"name" binding:"omitempty,min=1,max=128"`
	Unique       *bool   `json:"unique"`
	DefaultValue *string `json:"default_value"`
	MaxLength    *int    `json:"max_length"`
	SortOrder    *int    `json:"sort_order"`
	IsIndexed    *bool   `json:"is_indexed"`
}
