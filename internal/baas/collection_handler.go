package baas

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// systemTableNames 系统表名黑名单，防止用户表与系统表冲突。
var systemTableNames = map[string]bool{
	"projects": true, "collections": true, "fields": true,
	"organizations": true, "users": true, "roles": true,
	"menus": true, "pages": true,
}

// CollectionHandler 数据表管理 HTTP 处理器。
type CollectionHandler struct {
	collectionRepo *CollectionRepo
	fieldRepo      *FieldRepo
	db             *sql.DB
}

func NewCollectionHandler(db *sql.DB, cr *CollectionRepo, fr *FieldRepo) *CollectionHandler {
	return &CollectionHandler{
		collectionRepo: cr,
		fieldRepo:      fr,
		db:             db,
	}
}

// Create 创建数据表 POST /api/v1/collections
func (h *CollectionHandler) Create(c *gin.Context) {
	var req CreateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if err := validateTableName(req.TableName); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	existing, err := h.collectionRepo.FindByTableName(req.TableName)
	if err != nil && err != sql.ErrNoRows {
		httpresp.RespondError(c, appErr.Internal("校验表名失败"))
		return
	}
	if existing != nil {
		httpresp.RespondError(c, appErr.Conflict("表名已存在"))
		return
	}

	apiSlug := req.APISlug
	if apiSlug == "" {
		apiSlug = req.TableName
	}

	if err := validateFields(req.Fields); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	tableName := req.TableName

	fields := make([]Field, len(req.Fields))
	for i, f := range req.Fields {
		fields[i] = Field{
			Name:         f.Name,
			ColumnName:   f.Name,
			FieldType:    f.FieldType,
			Required:     true,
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

	ddl := generateCreateTableSQL(tableName, fields)
	if _, err := h.db.Exec(ddl); err != nil {
		httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("创建数据表失败: %v", err)))
		return
	}

	collection := &Collection{
		DbTableName: tableName,
		APISlug:     apiSlug,
		Description: req.Description,
	}

	err = dbutil.WithTx(h.db, func(tx *sql.Tx) error {
		res, err := tx.Exec(
			"INSERT INTO collections (table_name, api_slug, description, is_system, created_at, updated_at) VALUES (?, ?, ?, 0, datetime('now'), datetime('now'))",
			collection.DbTableName, collection.APISlug, collection.Description,
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		collection.ID = uint(id)

		// 在同一个事务内批量插入字段
		for i := range fields {
			fields[i].CollectionID = collection.ID
		}
		if err := batchCreateFieldsTx(tx, fields); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		h.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", tableName))
		httpresp.RespondError(c, appErr.Conflict("数据表已存在"))
		return
	}

	collection.Fields = fields
	httpresp.Created(c, collection)
}

// List 列出所有数据表 GET /api/v1/collections
func (h *CollectionHandler) List(c *gin.Context) {
	collections, err := h.collectionRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取数据表列表失败"))
		return
	}
	httpresp.Success(c, collections)
}

// Get 获取单个数据表 GET /api/v1/collections/:cid
func (h *CollectionHandler) Get(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据表"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}
	httpresp.Success(c, collection)
}

// Update 更新数据表元数据 PUT /api/v1/collections/:cid
func (h *CollectionHandler) Update(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据表"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}

	var req UpdateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.APISlug != nil {
		collection.APISlug = *req.APISlug
	}
	if req.Description != nil {
		collection.Description = *req.Description
	}

	if err := h.collectionRepo.Update(collection); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新数据表失败"))
		return
	}
	httpresp.Success(c, collection)
}

// Delete 删除数据表并 DROP 对应的物理表 DELETE /api/v1/collections/:cid
func (h *CollectionHandler) Delete(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据表"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}

	err = dbutil.WithTx(h.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM fields WHERE collection_id = ?", collection.ID); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM collections WHERE id = ?", collection.ID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("删除数据表失败"))
		return
	}

	h.db.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", collection.DbTableName))
	httpresp.NoContent(c)
}

// validateFields 校验字段定义。
func validateFields(fields []CreateFieldReq) error {
	names := make(map[string]bool)
	for _, f := range fields {
		if names[f.Name] {
			return appErr.BadRequest(fmt.Sprintf("字段名重复: %s", f.Name))
		}
		names[f.Name] = true

		if isReserved(strings.ToLower(f.Name)) {
			return appErr.BadRequest(fmt.Sprintf("字段名是系统保留字: %s", f.Name))
		}
	}
	return nil
}

func validateTableName(name string) error {
	if len(name) < 1 || len(name) > 128 {
		return appErr.BadRequest("表名长度必须在 1-128 个字符之间")
	}
	if strings.ContainsAny(name, " \t\n\r\f\v;'\"\\") {
		return appErr.BadRequest("表名不能包含空白字符、引号、分号或反斜杠")
	}
	if firstByte := name[0]; firstByte >= '0' && firstByte <= '9' {
		return appErr.BadRequest("表名不能以数字开头")
	}
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "sqlite_") {
		return appErr.BadRequest("表名不能以 'sqlite_' 开头（SQLite 保留前缀）")
	}
	if systemTableNames[lower] {
		return appErr.BadRequest(fmt.Sprintf("表名 '%s' 与系统表冲突，请使用其他名称", name))
	}
	return nil
}

type systemField struct {
	Name       string `json:"name"`
	ColumnName string `json:"column_name"`
	FieldType  string `json:"field_type"`
	IsSystem   bool   `json:"is_system"`
}

func enrichWithSystemFields(c *Collection) map[string]any {
	sysFields := []systemField{
		{Name: "id", ColumnName: "id", FieldType: "integer", IsSystem: true},
		{Name: "创建时间", ColumnName: "created_at", FieldType: "datetime", IsSystem: true},
		{Name: "更新时间", ColumnName: "updated_at", FieldType: "datetime", IsSystem: true},
		{Name: "删除标记", ColumnName: "_deleted_at", FieldType: "datetime", IsSystem: true},
	}
	return map[string]any{
		"collection":    c,
		"system_fields": sysFields,
	}
}

// batchCreateFieldsTx 在事务内批量插入字段。
func batchCreateFieldsTx(tx *sql.Tx, fields []Field) error {
	if len(fields) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(
		"INSERT INTO fields (collection_id, name, column_name, field_type, required, \"unique\", default_value, max_length, sort_order, is_indexed, created_at, updated_at) " +
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))",
	)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, f := range fields {
		required := 0
		if f.Required {
			required = 1
		}
		unique := 0
		if f.Unique {
			unique = 1
		}
		isIndexed := 0
		if f.IsIndexed {
			isIndexed = 1
		}
		if _, err := stmt.Exec(f.CollectionID, f.Name, f.ColumnName, f.FieldType, required, unique, f.DefaultValue, f.MaxLength, f.SortOrder, isIndexed); err != nil {
			return err
		}
	}
	return nil
}
