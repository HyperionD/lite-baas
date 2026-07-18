package baas

import "time"

// Table name constants for BaaS data platform tables.
const (
	TableCollections = "collections"
	TableFields      = "fields"
)

// Collection 用户定义的数据表，对应一张物理 SQLite 表。
type Collection struct {
	ID           uint      `json:"id"`
	DbTableName  string    `json:"table_name"`
	APISlug      string    `json:"api_slug"`
	Description  string    `json:"description"`
	IsSystem     bool      `json:"is_system"`
	DataSourceID *uint     `json:"datasource_id"`
	Origin       string    `json:"origin"` // create | import
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Fields []Field `json:"fields,omitempty"` // 运行时手动填充，非 ORM 自动
}

// CreateCollectionReq 创建数据表的请求体。
type CreateCollectionReq struct {
	TableName    string           `json:"table_name" binding:"required,min=1,max=128"`
	APISlug      string           `json:"api_slug" binding:"max=128"`
	Description  string           `json:"description" binding:"max=2000"`
	DatasourceID *uint            `json:"datasource_id"`
	Mode         string           `json:"mode"`         // create(默认) | import
	SourceTable  string           `json:"source_table"` // import 模式必填
	Fields       []CreateFieldReq `json:"fields"`
	AutoAddID    bool             `json:"auto_add_id"` // 导入时若表无 id 列，自动添加
}

// UpdateCollectionReq 更新数据表的请求体。
type UpdateCollectionReq struct {
	APISlug     *string `json:"api_slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}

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
