package handler

import (
	"strconv"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DataHandler 通用 CRUD HTTP 处理器。
// 每个请求根据 URL 中的 project_slug + collection_slug 动态解析目标数据表，
// 不再依赖数据库存储的路由注册表。
type DataHandler struct {
	db             *gorm.DB
	projectRepo    *repository.ProjectRepo
	collectionRepo *repository.CollectionRepo
}

// NewDataHandler 创建 DataHandler 实例。
func NewDataHandler(db *gorm.DB, pr *repository.ProjectRepo, cr *repository.CollectionRepo) *DataHandler {
	return &DataHandler{
		db:             db,
		projectRepo:    pr,
		collectionRepo: cr,
	}
}

// ==================== 动态解析 ====================

// resolve 根据 URL 中的 project_slug 和 collection_slug 查找目标数据表。
func (h *DataHandler) resolve(c *gin.Context) (*models.Collection, *DynamicCRUD, error) {
	projectSlug := c.Param("project_slug")
	collectionSlug := c.Param("collection_slug")

	// 查找项目
	project, err := h.projectRepo.FindBySlug(projectSlug)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, appErr.NotFound("项目")
		}
		return nil, nil, appErr.Internal("查询项目失败")
	}

	// 查找数据表（按 api_slug + project_id）
	collection, err := h.collectionRepo.FindByAPISlug(project.ID, collectionSlug)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, appErr.NotFound("数据表")
		}
		return nil, nil, appErr.Internal("查询数据表失败")
	}

	crud := NewDynamicCRUD(h.db, collection.Fields)
	return collection, crud, nil
}

// ==================== HTTP 方法 ====================

// List 列表查询  GET /api/v1/data/:project_slug/:collection_slug
func (h *DataHandler) List(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		RespondError(c, err)
		return
	}

	whitelist := crud.GetFieldWhitelist()
	fp := filter.Parse(c, whitelist)

	results, total, err := crud.List(collection.DbTableName, fp)
	if err != nil {
		RespondError(c, err)
		return
	}
	meta := map[string]any{
		"total":     total,
		"page":      fp.Page,
		"page_size": fp.PageSize,
	}
	SuccessWithMeta(c, results, meta)
}

// Create 创建记录  POST /api/v1/data/:project_slug/:collection_slug
func (h *DataHandler) Create(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		RespondError(c, err)
		return
	}

	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		RespondError(c, err)
		return
	}
	result, err := crud.Create(collection.DbTableName, data)
	if err != nil {
		RespondError(c, err)
		return
	}
	Created(c, result)
}

// Get 获取单条  GET /api/v1/data/:project_slug/:collection_slug/:id
func (h *DataHandler) Get(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		RespondError(c, err)
		return
	}

	id := c.Param("id")
	result, err := crud.Get(collection.DbTableName, id)
	if err != nil {
		RespondError(c, err)
		return
	}
	Success(c, result)
}

// Update 更新记录  PUT /api/v1/data/:project_slug/:collection_slug/:id
func (h *DataHandler) Update(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		RespondError(c, err)
		return
	}

	id := c.Param("id")
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		RespondError(c, err)
		return
	}

	// 尝试将 id 转为数字
	if nid, e := strconv.ParseInt(id, 10, 64); e == nil {
		result, err := crud.Update(collection.DbTableName, nid, data)
		if err != nil {
			RespondError(c, err)
			return
		}
		Success(c, result)
	} else {
		result, err := crud.Update(collection.DbTableName, id, data)
		if err != nil {
			RespondError(c, err)
			return
		}
		Success(c, result)
	}
}

// Delete 删除记录  DELETE /api/v1/data/:project_slug/:collection_slug/:id
func (h *DataHandler) Delete(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		RespondError(c, err)
		return
	}

	id := c.Param("id")
	if nid, e := strconv.ParseInt(id, 10, 64); e == nil {
		err = crud.Delete(collection.DbTableName, nid)
	} else {
		err = crud.Delete(collection.DbTableName, id)
	}
	if err != nil {
		RespondError(c, err)
		return
	}
	NoContent(c)
}
