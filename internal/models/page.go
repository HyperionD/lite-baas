package models

import "time"

// Page 表示一个应用页面，通过 DSL（DraftDSL / PublishedDSL）描述页面结构。
type Page struct {
	ID           uint       `json:"id"`
	Name         string     `json:"name"`
	Slug         string     `json:"slug"`
	Description  string     `json:"description"`
	Status       string     `json:"status"` // draft | published

	// ★ 编辑态 DSL — 编辑器实时修改的页面描述
	DraftDSL string `json:"draft_dsl"`

	// ★ 发布态 DSL — 发布时从 DraftDSL 拷贝的快照，线上只读
	PublishedDSL string `json:"published_dsl"`

	// 发布元数据
	PublishedAt *time.Time `json:"published_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---------- 请求体 ----------

// CreatePageReq 创建页面请求。
type CreatePageReq struct {
	Name        string `json:"name" binding:"required,min=1,max=128"`
	Slug        string `json:"slug" binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=2000"`
}

// UpdatePageReq 更新页面基本元数据请求（不包含 DSL）。
type UpdatePageReq struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}

// SaveDraftReq 保存编辑态 DSL 请求。
type SaveDraftReq struct {
	DraftDSL string `json:"draft_dsl" binding:"required"`
}
