package baas

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"

	"lite-baas/internal/datasource"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// systemTableNames 系统表名黑名单，防止用户表与系统表冲突。
var systemTableNames = map[string]bool{
	"projects": true, "collections": true, "fields": true,
	"organizations": true, "users": true, "roles": true,
	"menus": true, "pages": true, "datasources": true,
}

// CollectionHandler 数据表管理 HTTP 处理器。
type CollectionHandler struct {
	collectionRepo *CollectionRepo
	fieldRepo      *FieldRepo
	db             *sql.DB
	manager        *datasource.Manager
}

func NewCollectionHandler(db *sql.DB, cr *CollectionRepo, fr *FieldRepo, mgr *datasource.Manager) *CollectionHandler {
	return &CollectionHandler{
		collectionRepo: cr,
		fieldRepo:      fr,
		db:             db,
		manager:        mgr,
	}
}

// Create 创建数据表 POST /api/v1/collections（支持 create/import 两种模式）。
func (h *CollectionHandler) Create(c *gin.Context) {
	var req CreateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	mode := req.Mode
	if mode == "" {
		mode = "create"
	}
	if mode != "create" && mode != "import" {
		httpresp.RespondError(c, appErr.BadRequest("mode 必须为 create 或 import"))
		return
	}

	// 获取目标 client
	client, err := h.manager.GetClient(0)
	if req.DatasourceID != nil {
		client, err = h.manager.GetClient(*req.DatasourceID)
		if err != nil {
			httpresp.RespondError(c, err)
			return
		}
	}

	apiSlug := req.APISlug
	if apiSlug == "" {
		apiSlug = req.TableName
	}
	var fields []Field
	var tableName string
	origin := mode

	if mode == "import" {
		if req.SourceTable == "" {
			httpresp.RespondError(c, appErr.BadRequest("import 模式必须提供 source_table"))
			return
		}
		tableName = req.SourceTable
		cols, err := datasource.Inspector{}.InspectColumns(client, req.SourceTable)
		if err != nil {
			httpresp.RespondError(c, appErr.BadRequest("反射表结构失败: "+err.Error()))
			return
		}

		// 检查是否有 id 列
		hasID := false
		for _, col := range cols {
			if strings.EqualFold(col.Name, "id") {
				hasID = true
				break
			}
		}

		// 自动添加 id 列
		if !hasID && req.AutoAddID {
			log.Printf("[collection] 表 %s 缺少 id 列，正在自动添加...", req.SourceTable)

			// MySQL 需要两步操作（ADD COLUMN + ADD PRIMARY KEY），其他数据库用单步
			if client.Dialect.Driver() == "mysql" {
				_, err := client.DB.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN id BIGINT AUTO_INCREMENT NOT NULL",
					client.Dialect.QuoteIdent(req.SourceTable)))
				if err != nil {
					httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("自动添加 id 列失败: %v", err)))
					return
				}
				_, err = client.DB.Exec(fmt.Sprintf("ALTER TABLE %s ADD PRIMARY KEY (id)",
					client.Dialect.QuoteIdent(req.SourceTable)))
				if err != nil {
					httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("设置主键失败: %v", err)))
					return
				}
			} else {
				_, err := client.DB.Exec(
					fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s",
						client.Dialect.QuoteIdent(req.SourceTable),
						client.Dialect.AutoIncrementPK(),
					),
				)
				if err != nil {
					httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("自动添加 id 列失败: %v", err)))
					return
				}
			}
			// 重新反射列信息
			cols, err = datasource.Inspector{}.InspectColumns(client, req.SourceTable)
			if err != nil {
				httpresp.RespondError(c, appErr.BadRequest("反射表结构失败: "+err.Error()))
				return
			}
			log.Printf("[collection] 表 %s id 列添加成功", req.SourceTable)
		}

		fields = make([]Field, 0, len(cols))
		for i, col := range cols {
			if isReserved(strings.ToLower(col.Name)) {
				continue
			}
			fields = append(fields, Field{
				Name:       col.Name,
				ColumnName: col.Name,
				FieldType:  client.Dialect.NativeToLogical(col.DataType),
				Required:   !col.IsNullable,
				SortOrder:  i,
			})
		}
		if len(fields) == 0 {
			httpresp.RespondError(c, appErr.BadRequest("该表没有可导入的字段"))
			return
		}

		// 无 id 列且未要求自动添加，返回提示
		if !hasID && !req.AutoAddID {
			log.Printf("[collection] 表 %s 无 id 列，部分 CRUD 功能不可用", req.SourceTable)
		}
	} else {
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
		if err := validateFields(req.Fields); err != nil {
			httpresp.RespondError(c, err)
			return
		}
		tableName = req.TableName
		fields = make([]Field, len(req.Fields))
		for i, f := range req.Fields {
			fields[i] = Field{
				Name: f.Name, ColumnName: f.Name, FieldType: f.FieldType,
				Required: true, Unique: f.Unique, DefaultValue: f.DefaultValue,
				MaxLength: f.MaxLength, SortOrder: f.SortOrder, IsIndexed: f.IsIndexed,
			}
			if fields[i].SortOrder == 0 {
				fields[i].SortOrder = i
			}
		}
		ddl := generateCreateTableSQL(tableName, fields, client.Dialect)
		if _, err := client.DB.Exec(ddl); err != nil {
			httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("创建数据表失败: %v", err)))
			return
		}
	}

	collection := &Collection{
		DbTableName:  tableName,
		APISlug:      apiSlug,
		Description:  req.Description,
		DataSourceID: req.DatasourceID,
		Origin:       origin,
	}

	err = dbutil.WithTx(h.db, func(tx *sql.Tx) error {
		res, err := tx.Exec(
			"INSERT INTO collections (table_name, api_slug, description, is_system, datasource_id, origin, created_at, updated_at) VALUES (?, ?, ?, 0, ?, ?, datetime('now'), datetime('now'))",
			collection.DbTableName, collection.APISlug, collection.Description,
			sqlNullUint(collection.DataSourceID), originOr(collection.Origin),
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		collection.ID = uint(id)
		for i := range fields {
			fields[i].CollectionID = collection.ID
		}
		return batchCreateFieldsTx(tx, fields)
	})
	if err != nil {
		if mode == "create" {
			client.DB.Exec(generateDropTableSQL(tableName, client.Dialect))
		}
		httpresp.RespondError(c, appErr.Conflict("数据表创建失败: "+err.Error()))
		return
	}
	collection.Fields = fields
	httpresp.Created(c, collection)
}

func sqlNullUint(p *uint) any {
	if p == nil {
		return nil
	}
	return *p
}

// List 列出所有数据表 GET /api/v1/collections
func (h *CollectionHandler) List(c *gin.Context) {
	collections, err := h.collectionRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取数据表列表失败"))
		return
	}

	// 检查用户是否有模块级 collection:read 权限
	perms, _ := c.Get("permissions")
	hasModuleRead := false
	if permList, ok := perms.([]string); ok {
		for _, p := range permList {
			if p == "collection:read" {
				hasModuleRead = true
				break
			}
		}
	}

	// 有模块级权限则返回全部（现有行为）
	if hasModuleRead {
		httpresp.Success(c, collections)
		return
	}

	// 无模块级权限：直接查询 object_permissions 表获取用户可访问的集合
	userID, _ := c.Get(CtxUserID)
	uid, ok := userID.(uint)
	if !ok {
		httpresp.Success(c, []Collection{})
		return
	}

	sqlStr := "SELECT DISTINCT op.object_identifier FROM object_permissions op JOIN user_roles ur ON ur.role_id = op.role_id WHERE ur.user_id = ? AND op.object_type = ?"
	rows, err := h.db.Query(sqlStr, uid, "collection")
	if err != nil {
		httpresp.Success(c, []Collection{})
		return
	}
	defer rows.Close()

	allowed := make(map[string]bool)
	for rows.Next() {
		var identifier string
		if err := rows.Scan(&identifier); err != nil {
			continue
		}
		allowed[identifier] = true
	}

	if len(allowed) == 0 {
		httpresp.Success(c, []Collection{})
		return
	}

	// 过滤出允许的集合
	filtered := make([]Collection, 0, len(collections))
	for _, col := range collections {
		if allowed[col.APISlug] {
			filtered = append(filtered, col)
		}
	}
	httpresp.Success(c, filtered)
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
// import 模式只删元数据，不 DROP 外部表。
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
	// import 模式不 DROP 外部表
	if collection.Origin == "import" {
		httpresp.NoContent(c)
		return
	}
	client, err := h.manager.GetClient(0)
	if collection.DataSourceID != nil {
		client, err = h.manager.GetClient(*collection.DataSourceID)
	}
	if err == nil {
		client.DB.Exec(generateDropTableSQL(collection.DbTableName, client.Dialect))
	}
	httpresp.NoContent(c)
}

// validateFields 校验字段定义。
func validateFields(fields []CreateFieldReq) error {
	if len(fields) == 0 {
		return appErr.BadRequest("至少需要一个字段")
	}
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
