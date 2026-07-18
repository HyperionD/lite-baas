package baas

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"lite-baas/internal/datasource"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// FieldHandler 字段管理 HTTP 处理器。
type FieldHandler struct {
	collectionRepo *CollectionRepo
	fieldRepo      *FieldRepo
	db             *sql.DB
	manager        *datasource.Manager
}

func NewFieldHandler(db *sql.DB, cr *CollectionRepo, fr *FieldRepo, mgr *datasource.Manager) *FieldHandler {
	return &FieldHandler{
		collectionRepo: cr,
		fieldRepo:      fr,
		db:             db,
		manager:        mgr,
	}
}

// clientFor 返回 collection 对应数据源的 client。
func (h *FieldHandler) clientFor(collection *Collection) (*datasource.Client, error) {
	if collection.DataSourceID == nil {
		return h.manager.GetClient(0)
	}
	return h.manager.GetClient(*collection.DataSourceID)
}

// Add 添加字段 → ALTER TABLE ADD COLUMN  POST /api/v1/projects/:pid/collections/:cid/fields
func (h *FieldHandler) Add(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("集合"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取集合失败"))
		}
		return
	}

	var req CreateFieldReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	field := &Field{
		CollectionID: uint(cid),
		Name:         req.Name,
		ColumnName:   req.Name,
		FieldType:    req.FieldType,
		Unique:       req.Unique,
		DefaultValue: req.DefaultValue,
		MaxLength:    req.MaxLength,
		SortOrder:    req.SortOrder,
		IsIndexed:    req.IsIndexed,
	}

	// 检查本地字段元数据中是否已存在同名或同列名字段
	existingFields, err := h.fieldRepo.FindByCollectionID(uint(cid))
	if err == nil {
		for _, ef := range existingFields {
			if strings.EqualFold(ef.Name, field.Name) || strings.EqualFold(ef.ColumnName, field.ColumnName) {
				httpresp.RespondError(c, appErr.Conflict(
					fmt.Sprintf("字段 '%s'（列 '%s'）已存在", ef.Name, ef.ColumnName)))
				return
			}
		}
	}

	// 执行 ALTER TABLE ADD COLUMN
	client, err := h.clientFor(collection)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 检查目标表中是否已存在该列
	existingCols, err := datasource.Inspector{}.InspectColumns(client, collection.DbTableName)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("检查表结构失败: %v", err)))
		return
	}
	for _, col := range existingCols {
		if strings.EqualFold(col.Name, field.ColumnName) {
			httpresp.RespondError(c, appErr.Conflict(
				fmt.Sprintf("列 '%s' 在目标表中已存在", field.ColumnName)))
			return
		}
	}

	addSQL := generateAddColumnSQL(collection.DbTableName, *field, client.Dialect)
	if _, err := client.DB.Exec(addSQL); err != nil {
		httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("添加列失败: %v", err)))
		return
	}

	// 对表达式默认值字段（如 datetime），回填已有行的默认值
	if backfillSQL := generateBackfillSQL(collection.DbTableName, *field, client.Dialect); backfillSQL != "" {
		if _, err := client.DB.Exec(backfillSQL); err != nil {
			httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("回填默认值失败: %v", err)))
			return
		}
	}

	if field.IsIndexed {
		client.DB.Exec(generateCreateIndexSQL(collection.DbTableName, field.ColumnName, client.Dialect))
	}

	if err := h.fieldRepo.Create(field); err != nil {
		httpresp.RespondError(c, appErr.Conflict("字段已存在"))
		return
	}
	httpresp.Created(c, field)
}

// Get 获取单个字段 GET /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Get(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("字段"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}
	httpresp.Success(c, field)
}

// Update 更新字段元数据 PUT /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Update(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("字段"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}

	var req UpdateFieldReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Name != nil {
		field.Name = *req.Name
	}
	if req.Unique != nil {
		field.Unique = *req.Unique
	}
	if req.DefaultValue != nil {
		field.DefaultValue = req.DefaultValue
	}
	if req.MaxLength != nil {
		field.MaxLength = req.MaxLength
	}
	if req.SortOrder != nil {
		field.SortOrder = *req.SortOrder
	}
	if req.IsIndexed != nil {
		field.IsIndexed = *req.IsIndexed
	}

	if err := h.fieldRepo.Update(field); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新字段失败"))
		return
	}
	httpresp.Success(c, field)
}

// Delete 删除字段 → ALTER TABLE DROP COLUMN DELETE /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Delete(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("字段"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}

	collection, err := h.collectionRepo.FindByID(field.CollectionID)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取集合失败"))
		return
	}

	client, err := h.clientFor(collection)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	dropSQL := generateDropColumnSQL(collection.DbTableName, field.ColumnName, client.Dialect)
	if _, err := client.DB.Exec(dropSQL); err != nil {
		httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("删除列失败: %v", err)))
		return
	}

	if err := h.fieldRepo.Delete(uint(fid)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除字段记录失败"))
		return
	}
	httpresp.NoContent(c)
}
