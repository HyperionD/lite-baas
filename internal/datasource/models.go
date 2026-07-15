package datasource

import "time"

// TableDatasources 系统表名。
const TableDatasources = "datasources"

// DataSource 一条外部数据源配置（系统元数据，存本地 SQLite）。
type DataSource struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	Driver     string    `json:"driver"` // sqlite|mysql|postgres|dm
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	DBName     string    `json:"db_name"`
	Username   string    `json:"username"`
	Password   string    `json:"password,omitempty"` // 响应中应为空；内存中解密后的明文
	SSLMode    string    `json:"ssl_mode"`
	ConnParams string    `json:"conn_params"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CreateDataSourceReq 创建数据源请求体。
type CreateDataSourceReq struct {
	Name       string `json:"name" binding:"required,min=1,max=128"`
	Driver     string `json:"driver" binding:"required,oneof=sqlite mysql postgres dm"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	DBName     string `json:"db_name"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	SSLMode    string `json:"ssl_mode"`
	ConnParams string `json:"conn_params"`
}

// UpdateDataSourceReq 更新数据源请求体。
type UpdateDataSourceReq struct {
	Name       *string `json:"name" binding:"omitempty,min=1,max=128"`
	Host       *string `json:"host"`
	Port       *int    `json:"port"`
	DBName     *string `json:"db_name"`
	Username   *string `json:"username"`
	Password   *string `json:"password"` // 提供则更新
	SSLMode    *string `json:"ssl_mode"`
	ConnParams *string `json:"conn_params"`
	Status     *string `json:"status" binding:"omitempty,oneof=active error"`
}