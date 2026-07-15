package workflow

import (
	"database/sql"
	"encoding/json"
	"strconv"

	"lite-baas/internal/baas"
	"lite-baas/pkg/httpresp"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// UserQuerier 用户查询接口（由 rbac 模块满足）。
type UserQuerier interface {
	DisplayName(id uint) (string, error)
}

// WorkflowHandler 流程 HTTP 处理器。
type WorkflowHandler struct {
	db           *sql.DB
	defRepo      *WorkflowDefRepo
	instanceRepo *WorkflowInstanceRepo
	taskRepo     *WorkflowTaskRepo
	users        UserQuerier
	engine       *WorkflowEngine
	licenseMgr   baas.Manager
}

func NewWorkflowHandler(
	db *sql.DB,
	defRepo *WorkflowDefRepo,
	instanceRepo *WorkflowInstanceRepo,
	taskRepo *WorkflowTaskRepo,
	users UserQuerier,
	engine *WorkflowEngine,
	mgr baas.Manager,
) *WorkflowHandler {
	return &WorkflowHandler{
		db:           db,
		defRepo:      defRepo,
		instanceRepo: instanceRepo,
		taskRepo:     taskRepo,
		users:        users,
		engine:       engine,
		licenseMgr:   mgr,
	}
}

// ==================== 流程定义 ====================

// ListDefs 列出所有流程定义  GET /api/v1/workflows
func (h *WorkflowHandler) ListDefs(c *gin.Context) {
	list, err := h.defRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, list)
}

// CreateDef 创建流程定义  POST /api/v1/workflows
func (h *WorkflowHandler) CreateDef(c *gin.Context) {
	var req CreateWorkflowReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}

	existing, _ := h.defRepo.FindBySlug(req.Slug)
	if existing != nil {
		httpresp.RespondError(c, appErr.Conflict("slug 已存在"))
		return
	}

	def := &WorkflowDefinition{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		Status:      "draft",
		Definition:  "{}",
		Version:     1,
	}
	if err := h.defRepo.Create(def); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Created(c, def)
}

// GetDef 获取流程定义  GET /api/v1/workflows/:wid
func (h *WorkflowHandler) GetDef(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	def, err := h.defRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("流程定义"))
		return
	}
	httpresp.Success(c, def)
}

// UpdateDef 更新流程定义  PUT /api/v1/workflows/:wid
func (h *WorkflowHandler) UpdateDef(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	def, err := h.defRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("流程定义"))
		return
	}

	var req UpdateWorkflowReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}

	if req.Name != nil {
		def.Name = *req.Name
	}
	if req.Slug != nil {
		def.Slug = *req.Slug
	}
	if req.Description != nil {
		def.Description = *req.Description
	}

	if err := h.defRepo.Update(def); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, def)
}

// DeleteDef 删除流程定义  DELETE /api/v1/workflows/:wid
func (h *WorkflowHandler) DeleteDef(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	if err := h.defRepo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.NoContent(c)
}

// GetDefinition 获取流程图定义  GET /api/v1/workflows/:wid/definition
func (h *WorkflowHandler) GetDefinition(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	def, err := h.defRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("流程定义"))
		return
	}
	httpresp.Success(c, def.Definition)
}

// SaveDefinition 保存流程图定义  PUT /api/v1/workflows/:wid/definition
func (h *WorkflowHandler) SaveDefinition(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	var req SaveDefinitionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}
	if err := h.defRepo.UpdateDefinition(uint(id), req.Definition); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, gin.H{"message": "保存成功"})
}

// PublishDef 发布流程定义  POST /api/v1/workflows/:wid/publish
func (h *WorkflowHandler) PublishDef(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	def, err := h.defRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("流程定义"))
		return
	}

	// 解析并校验流程图
	var graph WorkflowGraph
	if err := json.Unmarshal([]byte(def.Definition), &graph); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("流程图解析失败: "+err.Error()))
		return
	}

	var hasStart bool
	for _, n := range graph.Nodes {
		if n.Type == "wf-start" {
			hasStart = true
			break
		}
	}
	if !hasStart {
		httpresp.RespondError(c, appErr.BadRequest("流程图缺少开始节点"))
		return
	}

	if err := h.defRepo.Publish(uint(id), def.Definition, def.Version+1); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, gin.H{"message": "发布成功", "version": def.Version + 1})
}


// ==================== 流程实例 ====================

// StartInstance 启动流程实例  POST /api/v1/workflows/:wid/instances
func (h *WorkflowHandler) StartInstance(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("wid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的流程 ID"))
		return
	}
	var req StartInstanceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}

	userIDVal, _ := c.Get(baas.CtxUserID)
	var userID uint
	switch v := userIDVal.(type) {
	case int:
		userID = uint(v)
	case float64:
		userID = uint(v)
	case uint:
		userID = v
	}

	instance, err := h.engine.StartInstance(uint(id), req.BusinessKey, req.BusinessData, userID, "")
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Created(c, instance)
}

// ListInstances 列出流程实例  GET /api/v1/workflow-instances
func (h *WorkflowHandler) ListInstances(c *gin.Context) {
	filter := map[string]any{}
	if defID := c.Query("definition_id"); defID != "" {
		if v, err := strconv.ParseUint(defID, 10, 64); err == nil {
			filter["definition_id"] = uint(v)
		}
	}
	if status := c.Query("status"); status != "" {
		filter["status"] = status
	}
	if ib := c.Query("initiated_by"); ib != "" {
		if v, err := strconv.ParseUint(ib, 10, 64); err == nil {
			filter["initiated_by"] = uint(v)
		}
	}
	if sc := c.Query("source_collection"); sc != "" {
		filter["source_collection"] = sc
	}
	if bk := c.Query("business_key"); bk != "" {
		filter["business_key"] = bk
	}

	list, err := h.instanceRepo.FindAll(filter)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 填充名称
	for i := range list {
		if def, err := h.defRepo.FindByID(list[i].DefinitionID); err == nil {
			list[i].DefinitionName = def.Name
		}
		if name, err := h.users.DisplayName(list[i].InitiatedBy); err == nil {
			list[i].InitiatorName = name
		}
	}

	httpresp.Success(c, list)
}

// GetInstance 获取流程实例详情  GET /api/v1/workflow-instances/:iid
func (h *WorkflowHandler) GetInstance(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("iid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的实例 ID"))
		return
	}
	inst, err := h.instanceRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("流程实例"))
		return
	}

	// 填充名称
	if def, err := h.defRepo.FindByID(inst.DefinitionID); err == nil {
		inst.DefinitionName = def.Name
	}
	if name, err := h.users.DisplayName(inst.InitiatedBy); err == nil {
		inst.InitiatorName = name
	}

	// 加载任务列表
	tasks, err := h.taskRepo.FindByInstanceID(inst.ID)
	if err == nil {
		for i := range tasks {
			if name, err := h.users.DisplayName(tasks[i].AssigneeID); err == nil {
				tasks[i].AssigneeName = name
			}
		}
		inst.Tasks = tasks
	}

	httpresp.Success(c, inst)
}

// CancelInstance 取消流程实例  POST /api/v1/workflow-instances/:iid/cancel
func (h *WorkflowHandler) CancelInstance(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("iid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的实例 ID"))
		return
	}
	if err := h.engine.CancelInstance(uint(id)); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, gin.H{"message": "已取消"})
}

// ==================== 任务 ====================

// MyTasks 获取当前用户的待办任务  GET /api/v1/workflow-tasks
func (h *WorkflowHandler) MyTasks(c *gin.Context) {
	userIDVal, _ := c.Get(baas.CtxUserID)
	var userID uint
	switch v := userIDVal.(type) {
	case int:
		userID = uint(v)
	case float64:
		userID = uint(v)
	case uint:
		userID = v
	}

	tasks, err := h.taskRepo.FindPendingByAssignee("user", userID)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 填充名称
	for i := range tasks {
		if inst, err := h.instanceRepo.FindByID(tasks[i].InstanceID); err == nil {
			if def, err := h.defRepo.FindByID(inst.DefinitionID); err == nil {
				tasks[i].InstanceName = def.Name
			}
		}
		if name, err := h.users.DisplayName(tasks[i].AssigneeID); err == nil {
			tasks[i].AssigneeName = name
		}
	}

	httpresp.Success(c, tasks)
}

// GetTask 获取任务详情  GET /api/v1/workflow-tasks/:tid
func (h *WorkflowHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("tid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的任务 ID"))
		return
	}
	task, err := h.taskRepo.FindByID(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("任务"))
		return
	}

	if inst, err := h.instanceRepo.FindByID(task.InstanceID); err == nil {
		if def, err := h.defRepo.FindByID(inst.DefinitionID); err == nil {
			task.InstanceName = def.Name
		}
	}
	if name, err := h.users.DisplayName(task.AssigneeID); err == nil {
		task.AssigneeName = name
	}

	httpresp.Success(c, task)
}

// ApproveTask 审批通过  POST /api/v1/workflow-tasks/:tid/approve
func (h *WorkflowHandler) ApproveTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("tid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的任务 ID"))
		return
	}
	var req CompleteTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}
	if err := h.engine.CompleteTask(uint(id), "approve", req.Comment, req.FormData); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, gin.H{"message": "已通过"})
}

// RejectTask 驳回任务  POST /api/v1/workflow-tasks/:tid/reject
func (h *WorkflowHandler) RejectTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("tid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的任务 ID"))
		return
	}
	var req CompleteTaskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.ValidationError("请求参数校验失败", err.Error()))
		return
	}
	if err := h.engine.CompleteTask(uint(id), "reject", req.Comment, req.FormData); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, gin.H{"message": "已驳回"})
}
