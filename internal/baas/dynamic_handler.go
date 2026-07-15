package baas

import (
	"database/sql"

	"lite-baas/internal/datasource"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// DataHandler 通用 CRUD HTTP 处理器。
type DataHandler struct {
	db             *sql.DB
	collectionRepo *CollectionRepo
	manager        *datasource.Manager
}

// NewDataHandler 创建 DataHandler 实例。
func NewDataHandler(db *sql.DB, cr *CollectionRepo, mgr *datasource.Manager) *DataHandler {
	return &DataHandler{db: db, collectionRepo: cr, manager: mgr}
}

// resolve 根据 URL 中的 collection_slug 查找目标数据表，并从 Manager 取对应数据源的 client。
func (h *DataHandler) resolve(c *gin.Context) (*Collection, *DynamicCRUD, error) {
	collectionSlug := c.Param("collection_slug")

	collection, err := h.collectionRepo.FindByAPISlug(collectionSlug)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, appErr.NotFound("数据表")
		}
		return nil, nil, appErr.Internal("查询数据表失败")
	}

	client, err := h.manager.GetClient(0)
	if collection.DataSourceID != nil {
		client, err = h.manager.GetClient(*collection.DataSourceID)
	}
	if err != nil {
		return nil, nil, err
	}

	crud := NewDynamicCRUD(client.DB, collection.Fields, client.Dialect)
	return collection, crud, nil
}

// List 列表查询  GET /api/v1/data/:collection_slug
func (h *DataHandler) List(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	whitelist := crud.GetFieldWhitelist()
	fp := filter.Parse(c, whitelist)

	results, total, err := crud.List(collection.DbTableName, fp)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	meta := map[string]any{
		"total":     total,
		"page":      fp.Page,
		"page_size": fp.PageSize,
	}
	httpresp.SuccessWithMeta(c, results, meta)
}

// Create 创建记录  POST /api/v1/data/:collection_slug
func (h *DataHandler) Create(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	result, err := crud.Create(collection.DbTableName, data)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Created(c, result)
}

// Get 获取单条  GET /api/v1/data/:collection_slug/:id
func (h *DataHandler) Get(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	id := c.Param("id")
	result, err := crud.Get(collection.DbTableName, id)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, result)
}

// Update 更新记录  PUT /api/v1/data/:collection_slug/:id
func (h *DataHandler) Update(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	id := c.Param("id")
	var data map[string]any
	if err := c.ShouldBindJSON(&data); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	result, err := crud.Update(collection.DbTableName, id, data)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, result)
}

// Delete 删除记录  DELETE /api/v1/data/:collection_slug/:id
func (h *DataHandler) Delete(c *gin.Context) {
	collection, crud, err := h.resolve(c)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	id := c.Param("id")
	if err := crud.Delete(collection.DbTableName, id); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.NoContent(c)
}