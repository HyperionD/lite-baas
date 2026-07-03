package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// Params 从查询字符串提取的分页参数。
type Params struct {
	Page     int
	PageSize int
}

// Meta 分页元数据，用于响应体。
type Meta struct {
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// 默认值和限制。
const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// FromQuery 从请求的 Query String 提取分页参数。
func FromQuery(c *gin.Context) Params {
	page, _ := strconv.Atoi(c.DefaultQuery("page", strconv.Itoa(DefaultPage)))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", strconv.Itoa(DefaultPageSize)))

	if page < 1 {
		page = DefaultPage
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		pageSize = DefaultPageSize
	}

	return Params{Page: page, PageSize: pageSize}
}

// Offset 计算 SQL 偏移量。
func (p Params) Offset() int {
	return (p.Page - 1) * p.PageSize
}
