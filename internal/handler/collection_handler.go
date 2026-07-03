package handler

import (
	"fmt"
	"strconv"
	"strings"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CollectionHandler 数据表管理 HTTP 处理器，包含 Schema 相关的业务逻辑。
type CollectionHandler struct {
	collectionRepo *repository.CollectionRepo
	fieldRepo      *repository.FieldRepo
	db             *gorm.DB
}

// NewCollectionHandler 创建 CollectionHandler 实例。
func NewCollectionHandler(db *gorm.DB, cr *repository.CollectionRepo, fr *repository.FieldRepo) *CollectionHandler {
	return &CollectionHandler{
		collectionRepo: cr,
		fieldRepo:      fr,
		db:             db,
	}
}

// Create 创建数据表 POST /api/v1/projects/:pid/collections
func (h *CollectionHandler) Create(c *gin.Context) {
	pid, err := strconv.ParseUint(c.Param("pid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	var req models.CreateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 校验表名合法性（含去重）
	if err := validateTableName(req.TableName); err != nil {
		RespondError(c, err)
		return
	}

	// 检查同项目下表名是否重复
	existing, err := h.collectionRepo.FindByTableName(uint(pid), req.TableName)
	if err != nil && err != gorm.ErrRecordNotFound {
		RespondError(c, appErr.Internal("校验表名失败"))
		return
	}
	if existing != nil {
		RespondError(c, appErr.Conflict("该项目下表名已存在"))
		return
	}

	// API 路径默认使用表名
	apiSlug := req.APISlug
	if apiSlug == "" {
		apiSlug = req.TableName
	}

	// 验证字段定义
	if err := validateFields(req.Fields); err != nil {
		RespondError(c, err)
		return
	}

	// 物理表名直接使用用户输入（经过校验）
	tableName := req.TableName

	// 构建 Field 模型
	fields := make([]models.Field, len(req.Fields))
	for i, f := range req.Fields {
		fields[i] = models.Field{
			Name:         f.Name,
			ColumnName:   f.Name, // SQLite 支持 Unicode 列名
			FieldType:    f.FieldType,
			Required:     f.Required,
			Unique:       f.Unique,
			DefaultValue: f.DefaultValue,
			MaxLength:    f.MaxLength,
			SortOrder:    f.SortOrder,
			IsIndexed:    f.IsIndexed,
		}
		if fields[i].SortOrder == 0 {
			fields[i].SortOrder = i
		}
	}

	// 生成并执行建表 DDL
	ddl := generateCreateTableSQL(tableName, fields)
	if err := h.db.Exec(ddl).Error; err != nil {
		RespondError(c, appErr.Internal(fmt.Sprintf("创建数据表失败: %v", err)))
		return
	}

	// 在事务中写入 Collection 和 Fields 记录
	collection := &models.Collection{
		ProjectID:   uint(pid),
		DbTableName: tableName,
		APISlug:     apiSlug,
		Description: req.Description,
	}

	err = h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(collection).Error; err != nil {
			return err
		}
		for i := range fields {
			fields[i].CollectionID = collection.ID
		}
		if err := tx.Create(&fields).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		// 回滚：删除已创建的物理表
		h.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
		RespondError(c, appErr.Conflict("数据表已存在"))
		return
	}

	collection.Fields = fields
	Created(c, collection)
}

// List 列出项目下所有数据表 GET /api/v1/projects/:pid/collections
func (h *CollectionHandler) List(c *gin.Context) {
	pid, err := strconv.ParseUint(c.Param("pid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}
	collections, err := h.collectionRepo.FindAll(uint(pid))
	if err != nil {
		RespondError(c, appErr.Internal("获取数据表列表失败"))
		return
	}
	Success(c, collections)
}

// Get 获取单个数据表 GET /api/v1/projects/:pid/collections/:cid
func (h *CollectionHandler) Get(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}
	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("数据表"))
		} else {
			RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}
	Success(c, collection)
}

// Update 更新数据表元数据 PUT /api/v1/projects/:pid/collections/:cid
func (h *CollectionHandler) Update(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("数据表"))
		} else {
			RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}

	var req models.UpdateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	if req.APISlug != nil {
		collection.APISlug = *req.APISlug
	}
	if req.Description != nil {
		collection.Description = *req.Description
	}

	if err := h.collectionRepo.Update(collection); err != nil {
		RespondError(c, appErr.Internal("更新数据表失败"))
		return
	}
	Success(c, collection)
}

// Delete 删除数据表并 DROP 对应的物理表 DELETE /api/v1/projects/:pid/collections/:cid
func (h *CollectionHandler) Delete(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			RespondError(c, appErr.NotFound("数据表"))
		} else {
			RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}

	// 在事务中：先删字段记录，再删集合记录
	err = h.db.Transaction(func(tx *gorm.DB) error {
		// 删除关联的字段记录
		if err := tx.Where("collection_id = ?", collection.ID).Delete(&models.Field{}).Error; err != nil {
			return err
		}
		// 删除集合记录
		if err := tx.Delete(&models.Collection{}, collection.ID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		RespondError(c, appErr.Internal("删除数据表失败"))
		return
	}

	// 删除物理表
	h.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", collection.DbTableName))
	NoContent(c)
}

// validateFields 校验字段定义：检查重复名称和保留字。
func validateFields(fields []models.CreateFieldReq) error {
	names := make(map[string]bool)
	for _, f := range fields {
		if names[f.Name] {
			return appErr.BadRequest(fmt.Sprintf("字段名重复: %s", f.Name))
		}
		names[f.Name] = true

		colName := strings.ToLower(f.Name)
		if isReserved(colName) {
			return appErr.BadRequest(fmt.Sprintf("字段名是系统保留字: %s", f.Name))
		}
	}
	return nil
}

// validateTableName 校验表名是否符合 SQLite 规范。
// 规则：允许中文字符，不允许空白和 SQL 特殊字符，不能以数字开头。
func validateTableName(name string) error {
	// 长度检查
	if len(name) < 1 || len(name) > 128 {
		return appErr.BadRequest("表名长度必须在 1-128 个字符之间")
	}

	// 允许 Unicode 字符（含中文），禁止空白字符和 SQL 注入敏感字符
	// 规则：不含空白字符、分号、单引号、双引号、反斜杠
	if strings.ContainsAny(name, " \t\n\r\f\v;'\"\\") {
		return appErr.BadRequest("表名不能包含空白字符、引号、分号或反斜杠")
	}

	// 不能以数字开头
	firstByte := name[0]
	if firstByte >= '0' && firstByte <= '9' {
		return appErr.BadRequest("表名不能以数字开头")
	}

	// 检查 SQLite 保留前缀
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "sqlite_") {
		return appErr.BadRequest("表名不能以 'sqlite_' 开头（SQLite 保留前缀）")
	}

	return nil
}

// systemField 表示系统自动生成的字段。
type systemField struct {
	Name       string `json:"name"`
	ColumnName string `json:"column_name"`
	FieldType  string `json:"field_type"`
	IsSystem   bool   `json:"is_system"`
}

// enrichWithSystemFields 在返回数据表信息时附带系统字段的描述。
func enrichWithSystemFields(c *models.Collection) map[string]any {
	sysFields := []systemField{
		{Name: "id", ColumnName: "id", FieldType: "integer", IsSystem: true},
		{Name: "创建时间", ColumnName: "created_at", FieldType: "datetime", IsSystem: true},
		{Name: "更新时间", ColumnName: "updated_at", FieldType: "datetime", IsSystem: true},
		{Name: "删除标记", ColumnName: "_deleted_at", FieldType: "datetime", IsSystem: true},
	}
	return map[string]any{
		"collection":   c,
		"system_fields": sysFields,
	}
}
