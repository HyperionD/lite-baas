package handler

import (
	"fmt"
	"strconv"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// FieldHandler 字段管理 HTTP 处理器，包含字段增删改的业务逻辑。
type FieldHandler struct {
	collectionRepo *repository.CollectionRepo
	fieldRepo      *repository.FieldRepo
	db             *gorm.DB
}

// NewFieldHandler 创建 FieldHandler 实例。
func NewFieldHandler(db *gorm.DB, cr *repository.CollectionRepo, fr *repository.FieldRepo) *FieldHandler {
	return &FieldHandler{
		collectionRepo: cr,
		fieldRepo:      fr,
		db:             db,
	}
}

// Add 添加字段 → ALTER TABLE ADD COLUMN  POST /api/v1/projects/:pid/collections/:cid/fields
func (h *FieldHandler) Add(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	// 确认集合存在
	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("集合"))
		} else {
			RespondError(c, appErr.Internal("获取集合失败"))
		}
		return
	}

	var req models.CreateFieldReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 构建字段模型
	field := &models.Field{
		CollectionID: uint(cid),
		Name:         req.Name,
		ColumnName:   req.Name, // SQLite 支持 Unicode 列名
		FieldType:    req.FieldType,
		Required:     req.Required,
		Unique:       req.Unique,
		DefaultValue: req.DefaultValue,
		MaxLength:    req.MaxLength,
		SortOrder:    req.SortOrder,
		IsIndexed:    req.IsIndexed,
	}

	// 执行 ALTER TABLE ADD COLUMN
	sql := generateAddColumnSQL(collection.DbTableName, *field)
	if err := h.db.Exec(sql).Error; err != nil {
		RespondError(c, appErr.Internal(fmt.Sprintf("添加列失败: %v", err)))
		return
	}

	// 如果需要索引，创建索引
	if field.IsIndexed {
		idxSQL := generateCreateIndexSQL(collection.DbTableName, field.ColumnName)
		h.db.Exec(idxSQL)
	}

	if err := h.fieldRepo.Create(field); err != nil {
		RespondError(c, appErr.Conflict("字段已存在"))
		return
	}
	Created(c, field)
}

// Get 获取单个字段 GET /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Get(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}
	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("字段"))
		} else {
			RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}
	Success(c, field)
}

// Update 更新字段元数据（MVP 仅修改非结构属性）  PUT /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Update(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("字段"))
		} else {
			RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}

	var req models.UpdateFieldReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 只更新非结构属性（MVP 不支持修改类型等结构变更）
	if req.Name != nil {
		field.Name = *req.Name
	}
	if req.Required != nil {
		field.Required = *req.Required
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
		RespondError(c, appErr.Internal("更新字段失败"))
		return
	}
	Success(c, field)
}

// Delete 删除字段 → ALTER TABLE DROP COLUMN  DELETE /api/v1/projects/:pid/collections/:cid/fields/:fid
func (h *FieldHandler) Delete(c *gin.Context) {
	fid, err := strconv.ParseUint(c.Param("fid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	field, err := h.fieldRepo.FindByID(uint(fid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("字段"))
		} else {
			RespondError(c, appErr.Internal("获取字段失败"))
		}
		return
	}

	// 获取集合以得到物理表名
	collection, err := h.collectionRepo.FindByID(field.CollectionID)
	if err != nil {
		RespondError(c, appErr.Internal("获取集合失败"))
		return
	}

	// 删除物理列（需要 SQLite 3.35+）
	dropSQL := fmt.Sprintf("ALTER TABLE %s DROP COLUMN \"%s\"", collection.DbTableName, field.ColumnName)
	if err := h.db.Exec(dropSQL).Error; err != nil {
		RespondError(c, appErr.Internal(fmt.Sprintf("删除列失败: %v", err)))
		return
	}

	if err := h.fieldRepo.Delete(uint(fid)); err != nil {
		RespondError(c, appErr.Internal("删除字段记录失败"))
		return
	}
	NoContent(c)
}
