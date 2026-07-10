package handler

import (
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

func isValidSlug(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)
	var result strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			result.WriteRune(r)
		} else if r == ' ' || r == '_' {
			result.WriteRune('-')
		}
	}
	return result.String()
}

type PageHandler struct {
	repo *repository.PageRepo
	db   *sql.DB
}

func NewPageHandler(db *sql.DB, repo *repository.PageRepo) *PageHandler {
	return &PageHandler{repo: repo, db: db}
}

func (h *PageHandler) getPageID(c *gin.Context) (uint, error) {
	id, err := strconv.ParseUint(c.Param("pageId"), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func (h *PageHandler) findPage(c *gin.Context, pageID uint) (*models.Page, bool) {
	page, err := h.repo.FindByID(pageID)
	if err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("页面"))
		} else {
			RespondError(c, appErr.Internal("获取页面失败"))
		}
		return nil, false
	}
	return page, true
}

func (h *PageHandler) Create(c *gin.Context) {
	var req models.CreatePageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}
	if !isValidSlug(req.Slug) {
		RespondError(c, appErr.BadRequest("slug 只能包含字母、数字、连字符和下划线"))
		return
	}
	if existing, _ := h.repo.FindBySlug(req.Slug); existing != nil {
		RespondError(c, appErr.Conflict("该 slug 已存在"))
		return
	}
	defaultDSL := models.PageDSL{
		Version: 1,
		Layout:  models.LayoutConfig{Columns: 12, RowHeight: 40, Gutter: 12},
		Components: []models.Component{},
		Triggers:   []any{},
	}
	defaultDSLJSON, _ := json.Marshal(defaultDSL)
	page := &models.Page{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Status:      "draft",
		DraftDSL:    string(defaultDSLJSON),
	}
	if err := h.repo.Create(page); err != nil {
		RespondError(c, appErr.Internal("页面创建失败"))
		return
	}
	Created(c, page)
}

func (h *PageHandler) List(c *gin.Context) {
	pages, err := h.repo.FindAll()
	if err != nil {
		RespondError(c, appErr.Internal("获取页面列表失败"))
		return
	}
	if pages == nil {
		pages = []models.Page{}
	}
	Success(c, pages)
}

func (h *PageHandler) Get(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	page, ok := h.findPage(c, pageID)
	if !ok {
		return
	}
	Success(c, page)
}

func (h *PageHandler) Update(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	page, ok := h.findPage(c, pageID)
	if !ok {
		return
	}
	var req models.UpdatePageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}
	if req.Name != nil {
		page.Name = *req.Name
	}
	if req.Slug != nil {
		if !isValidSlug(*req.Slug) {
			RespondError(c, appErr.BadRequest("slug 只能包含字母、数字、连字符和下划线"))
			return
		}
		if existing, _ := h.repo.FindBySlug(*req.Slug); existing != nil && existing.ID != page.ID {
			RespondError(c, appErr.Conflict("该 slug 已存在"))
			return
		}
		page.Slug = *req.Slug
	}
	if req.Description != nil {
		page.Description = *req.Description
	}
	if err := h.repo.Update(page); err != nil {
		RespondError(c, appErr.Internal("页面更新失败"))
		return
	}
	Success(c, page)
}

func (h *PageHandler) Delete(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	if _, ok := h.findPage(c, pageID); !ok {
		return
	}
	if err := h.repo.Delete(pageID); err != nil {
		RespondError(c, appErr.Internal("删除页面失败"))
		return
	}
	NoContent(c)
}

func (h *PageHandler) GetDraft(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	page, ok := h.findPage(c, pageID)
	if !ok {
		return
	}
	var dsl models.PageDSL
	if page.DraftDSL != "" {
		if err := json.Unmarshal([]byte(page.DraftDSL), &dsl); err != nil {
			RespondError(c, appErr.Internal("DraftDSL 解析失败"))
			return
		}
	} else {
		dsl = models.PageDSL{
			Version:    1,
			Layout:     models.LayoutConfig{Columns: 12, RowHeight: 40, Gutter: 12},
			Components: []models.Component{},
			Triggers:   []any{},
		}
	}
	Success(c, dsl)
}

func (h *PageHandler) SaveDraft(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	page, ok := h.findPage(c, pageID)
	if !ok {
		return
	}
	var req models.SaveDraftReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}
	var dsl models.PageDSL
	if err := json.Unmarshal([]byte(req.DraftDSL), &dsl); err != nil {
		RespondError(c, appErr.BadRequest("DraftDSL 不是有效的 JSON"))
		return
	}
	if err := validateDSL(&dsl, h.db); err != nil {
		RespondError(c, appErr.BadRequest(err.Error()))
		return
	}
	page.DraftDSL = req.DraftDSL
	if err := h.repo.Update(page); err != nil {
		RespondError(c, appErr.Internal("DraftDSL 保存失败"))
		return
	}
	Success(c, gin.H{"status": "saved"})
}

func (h *PageHandler) Publish(c *gin.Context) {
	pageID, err := h.getPageID(c)
	if err != nil {
		RespondError(c, err)
		return
	}
	page, ok := h.findPage(c, pageID)
	if !ok {
		return
	}
	if page.DraftDSL == "" {
		RespondError(c, appErr.BadRequest("DraftDSL 为空，无法发布"))
		return
	}
	var dsl models.PageDSL
	if err := json.Unmarshal([]byte(page.DraftDSL), &dsl); err != nil {
		RespondError(c, appErr.BadRequest("DraftDSL 不是有效的 JSON"))
		return
	}
	if err := validateDSL(&dsl, h.db); err != nil {
		RespondError(c, appErr.BadRequest(err.Error()))
		return
	}
	publishedJSON, err := resolveDSLJSON(page.DraftDSL)
	if err != nil {
		RespondError(c, appErr.BadRequest("绑定表达式解析失败: "+err.Error()))
		return
	}
	page.PublishedDSL = publishedJSON
	now := time.Now()
	page.PublishedAt = &now
	page.Status = "published"
	if err := h.repo.Update(page); err != nil {
		RespondError(c, appErr.Internal("发布失败"))
		return
	}
	Success(c, gin.H{"status": "published", "published_at": now})
}

func (h *PageHandler) GetForRender(c *gin.Context) {
	pageSlug := c.Param("page_slug")
	page, err := h.repo.FindBySlug(pageSlug)
	if err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("页面"))
		} else {
			RespondError(c, appErr.Internal("获取页面失败"))
		}
		return
	}
	if page.Status != "published" {
		RespondError(c, appErr.BadRequest("页面未发布"))
		return
	}
	if page.PublishedDSL == "" {
		RespondError(c, appErr.BadRequest("页面尚未发布（无 PublishedDSL）"))
		return
	}
	var dsl any
	if err := json.Unmarshal([]byte(page.PublishedDSL), &dsl); err != nil {
		RespondError(c, appErr.Internal("PublishedDSL 解析失败"))
		return
	}
	result := map[string]any{
		"id":          page.ID,
		"name":        page.Name,
		"slug":        page.Slug,
		"description": page.Description,
		"dsl":         dsl,
		"created_at":  page.CreatedAt,
		"updated_at":  page.UpdatedAt,
	}
	Success(c, result)
}

func (h *PageHandler) Preview(c *gin.Context) {
	pageSlug := c.Param("page_slug")
	page, err := h.repo.FindBySlug(pageSlug)
	if err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("页面"))
		} else {
			RespondError(c, appErr.Internal("获取页面失败"))
		}
		return
	}
	// 预览始终使用当前编辑的草稿（DraftDSL），不回退到已发布版本
	if page.DraftDSL == "" {
		Success(c, map[string]any{
			"id":          page.ID,
			"name":        page.Name,
			"slug":        page.Slug,
			"description": page.Description,
			"dsl":         models.PageDSL{Version: 1, Layout: models.LayoutConfig{Columns: 12, RowHeight: 40, Gutter: 12}},
			"created_at":  page.CreatedAt,
			"updated_at":  page.UpdatedAt,
		})
		return
	}
	resolvedJSON, err := resolveDSLJSON(page.DraftDSL)
	if err != nil {
		var dsl any
		json.Unmarshal([]byte(page.DraftDSL), &dsl)
		Success(c, map[string]any{"id": page.ID, "name": page.Name, "slug": page.Slug, "dsl": dsl})
		return
	}
	var dsl any
	json.Unmarshal([]byte(resolvedJSON), &dsl)
	Success(c, map[string]any{"id": page.ID, "name": page.Name, "slug": page.Slug, "dsl": dsl})
}
