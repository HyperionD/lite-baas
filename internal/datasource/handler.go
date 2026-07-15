package datasource

import (
	"database/sql"
	"strconv"

	"lite-baas/pkg/dialect"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// DataSourceHandler 数据源管理 HTTP 处理器。
type DataSourceHandler struct {
	repo    *DataSourceRepo
	manager *Manager
}

// NewDataSourceHandler 创建处理器。
func NewDataSourceHandler(repo *DataSourceRepo, manager *Manager) *DataSourceHandler {
	return &DataSourceHandler{repo: repo, manager: manager}
}

// sanitize 输出前清空密码。
func sanitize(ds *DataSource) *DataSource {
	ds.Password = ""
	return ds
}

// List GET /api/v1/datasources
func (h *DataSourceHandler) List(c *gin.Context) {
	items, err := h.repo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取数据源列表失败"))
		return
	}
	for i := range items {
		items[i].Password = ""
	}
	httpresp.Success(c, items)
}

// Create POST /api/v1/datasources
func (h *DataSourceHandler) Create(c *gin.Context) {
	var req CreateDataSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if _, err := dialect.For(req.Driver); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("不支持的驱动: " + req.Driver))
		return
	}
	ds := &DataSource{
		Name: req.Name, Driver: req.Driver, Host: req.Host, Port: req.Port,
		DBName: req.DBName, Username: req.Username, Password: req.Password,
		SSLMode: req.SSLMode, ConnParams: req.ConnParams, Status: "active",
	}
	if ds.Driver != "sqlite" {
		if err := h.manager.Test(ds); err != nil {
			httpresp.RespondError(c, appErr.BadRequest("连接测试失败: " + err.Error()))
			return
		}
	}
	if err := h.repo.Create(ds); err != nil {
		httpresp.RespondError(c, appErr.Conflict("数据源名重复或参数无效"))
		return
	}
	httpresp.Created(c, sanitize(ds))
}

// Get GET /api/v1/datasources/:id
func (h *DataSourceHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	httpresp.Success(c, sanitize(ds))
}

// Update PUT /api/v1/datasources/:id
func (h *DataSourceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	var req UpdateDataSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if req.Name != nil {
		ds.Name = *req.Name
	}
	if req.Host != nil {
		ds.Host = *req.Host
	}
	if req.Port != nil {
		ds.Port = *req.Port
	}
	if req.DBName != nil {
		ds.DBName = *req.DBName
	}
	if req.Username != nil {
		ds.Username = *req.Username
	}
	if req.Password != nil {
		ds.Password = *req.Password
	}
	if req.SSLMode != nil {
		ds.SSLMode = *req.SSLMode
	}
	if req.ConnParams != nil {
		ds.ConnParams = *req.ConnParams
	}
	if req.Status != nil {
		ds.Status = *req.Status
	}
	if ds.Password != "" && ds.Driver != "sqlite" {
		if err := h.manager.Test(ds); err != nil {
			httpresp.RespondError(c, appErr.BadRequest("连接测试失败: " + err.Error()))
			return
		}
	}
	if err := h.repo.Update(ds); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新数据源失败"))
		return
	}
	h.manager.Invalidate(uint(id))
	httpresp.Success(c, sanitize(ds))
}

// Delete DELETE /api/v1/datasources/:id
func (h *DataSourceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if err := h.repo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除数据源失败"))
		return
	}
	h.manager.Invalidate(uint(id))
	httpresp.NoContent(c)
}

// Test POST /api/v1/datasources/:id/test
func (h *DataSourceHandler) Test(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	if err := h.manager.Test(ds); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("连接失败: " + err.Error()))
		return
	}
	httpresp.Success(c, gin.H{"ok": true})
}

// Tables GET /api/v1/datasources/:id/tables
func (h *DataSourceHandler) Tables(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	client, err := h.manager.GetClient(uint(id))
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	tables, err := Inspector{}.ListTables(client)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("列出表失败: " + err.Error()))
		return
	}
	httpresp.Success(c, tables)
}

// Columns GET /api/v1/datasources/:id/tables/:tname/columns
func (h *DataSourceHandler) Columns(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	tableName := c.Param("tname")
	if tableName == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少表名"))
		return
	}
	client, err := h.manager.GetClient(uint(id))
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	cols, err := Inspector{}.InspectColumns(client, tableName)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("反射列失败: " + err.Error()))
		return
	}
	type colOut struct {
		Column
		LogicalType string `json:"logical_type"`
	}
	out := make([]colOut, 0, len(cols))
	for _, col := range cols {
		out = append(out, colOut{Column: col, LogicalType: client.Dialect.NativeToLogical(col.DataType)})
	}
	httpresp.Success(c, out)
}