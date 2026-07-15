package workflow

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"reflect"
	"strconv"
	"strings"

	"lite-baas/internal/baas"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"
)

// WorkflowEngine 流程执行引擎。
type WorkflowEngine struct {
	db           *sql.DB
	defRepo      *WorkflowDefRepo
	instanceRepo *WorkflowInstanceRepo
	taskRepo     *WorkflowTaskRepo
	licenseMgr   baas.Manager
}

func NewWorkflowEngine(
	db *sql.DB,
	defRepo *WorkflowDefRepo,
	instanceRepo *WorkflowInstanceRepo,
	taskRepo *WorkflowTaskRepo,
	mgr baas.Manager,
) *WorkflowEngine {
	return &WorkflowEngine{
		db:           db,
		defRepo:      defRepo,
		instanceRepo: instanceRepo,
		taskRepo:     taskRepo,
		licenseMgr:   mgr,
	}
}

// StartInstance 启动流程实例。
func (e *WorkflowEngine) StartInstance(definitionID uint, businessKey string, businessData map[string]any, initiatedBy uint, sourceCollection string) (*WorkflowInstance, error) {
	if err := e.licenseMgr.CheckFeature(baas.FeatureWorkflow); err != nil {
		return nil, err
	}

	def, err := e.defRepo.FindByID(definitionID)
	if err != nil {
		return nil, appErr.NotFound("流程定义")
	}
	if def.Status != "published" {
		return nil, appErr.BadRequest("流程定义未发布")
	}

	var graph WorkflowGraph
	if err := json.Unmarshal([]byte(def.PublishedDefinition), &graph); err != nil {
		return nil, appErr.Internal("流程定义解析失败: " + err.Error())
	}

	var startNodeID string
	for _, n := range graph.Nodes {
		if n.Type == "wf-start" {
			startNodeID = n.ID
			break
		}
	}
	if startNodeID == "" {
		return nil, appErr.Internal("流程定义缺少开始节点")
	}

	businessDataJSON, _ := json.Marshal(businessData)

	var instance *WorkflowInstance
	if err := dbutil.WithTx(e.db, func(tx *sql.Tx) error {
		inst := &WorkflowInstance{
			DefinitionID:      def.ID,
			DefinitionVersion: def.Version,
			BusinessKey:       businessKey,
			BusinessData:      string(businessDataJSON),
			Status:            "running",
			CurrentNodeID:     startNodeID,
			InitiatedBy:       initiatedBy,
			SourceCollection:  sourceCollection,
		}

		// 在事务中使用 repo 但无法传入 tx — 改用 SQ 直接执行
		sqlStr, args, _ := (&workflowInsertBuilder{}).buildInsertInstance(inst)
		result, err := tx.Exec(sqlStr, args...)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		inst.ID = uint(id)
		instance = inst

		if err := e.advanceFromNodeTx(tx, inst, &graph, startNodeID, businessData); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return instance, nil
}

// advanceFromNodeTx 从指定节点推进流程（事务版本，使用 *sql.Tx）。
func (e *WorkflowEngine) advanceFromNodeTx(tx *sql.Tx, instance *WorkflowInstance, graph *WorkflowGraph, nodeID string, businessData map[string]any) error {
	var node *WorkflowNode
	for i := range graph.Nodes {
		if graph.Nodes[i].ID == nodeID {
			node = &graph.Nodes[i]
			break
		}
	}
	if node == nil {
		return appErr.Internal(fmt.Sprintf("流程节点 %s 不存在", nodeID))
	}

	switch node.Type {
	case "wf-start":
		nextID := findNextEdgeTarget(graph, nodeID)
		if nextID == "" {
			return appErr.Internal(fmt.Sprintf("开始节点 %s 没有后续路径", nodeID))
		}
		return e.advanceFromNodeTx(tx, instance, graph, nextID, businessData)

	case "wf-end":
		if err := e.completeInstanceTx(tx, instance.ID, "completed"); err != nil {
			return err
		}
		return nil

	case "wf-approval":
		assigneeIDs := extractAssigneeIDs(node.Properties)
		if len(assigneeIDs) == 0 {
			return appErr.ValidationError("审批节点缺少审批人配置", nil)
		}
		nodeName := node.GetNodeText()

		for _, aid := range assigneeIDs {
			taskSQL, taskArgs, _ := sqRawInsertTask(instance.ID, instance.DefinitionID, nodeID, nodeName, "user", aid)
			if _, err := tx.Exec(taskSQL, taskArgs...); err != nil {
				return err
			}
		}

		// 更新实例 current_node_id
		updateStr, updateArgs, _ := sqRawUpdateCurrentNode(instance.ID, nodeID)
		if _, err := tx.Exec(updateStr, updateArgs...); err != nil {
			return err
		}
		return nil

	case "wf-notify":
		log.Printf("[workflow] notify: node=%s instance=%d", nodeID, instance.ID)
		nextID := findNextEdgeTarget(graph, nodeID)
		if nextID == "" {
			return appErr.Internal(fmt.Sprintf("通知节点 %s 没有后续路径", nodeID))
		}
		return e.advanceFromNodeTx(tx, instance, graph, nextID, businessData)

	case "wf-condition":
		nextID, err := e.evaluateConditionBranch(graph, nodeID, businessData)
		if err != nil {
			return err
		}
		return e.advanceFromNodeTx(tx, instance, graph, nextID, businessData)

	default:
		return appErr.Internal(fmt.Sprintf("未知节点类型: %s", node.Type))
	}
}

// CompleteTask 完成任务（审批/驳回）。
func (e *WorkflowEngine) CompleteTask(taskID uint, action string, comment string, formData map[string]any) error {
	task, err := e.taskRepo.FindByID(taskID)
	if err != nil {
		return appErr.NotFound("任务")
	}
	if task.Status != "pending" {
		return appErr.BadRequest("任务已处理")
	}

	// 在事务外加载需要的数据（避免 SetMaxOpenConns(1) 下死锁）
	instance, err := e.instanceRepo.FindByID(task.InstanceID)
	if err != nil {
		return err
	}

	def, err := e.defRepo.FindByID(instance.DefinitionID)
	if err != nil {
		return err
	}

	var graph WorkflowGraph
	if err := json.Unmarshal([]byte(def.PublishedDefinition), &graph); err != nil {
		return err
	}

	// 查找节点
	var node *WorkflowNode
	for i := range graph.Nodes {
		if graph.Nodes[i].ID == task.NodeID {
			node = &graph.Nodes[i]
			break
		}
	}
	if node == nil {
		return appErr.Internal(fmt.Sprintf("节点 %s 不存在", task.NodeID))
	}

	approvalPolicy := "any"
	if v, ok := node.Properties["approval_policy"]; ok {
		if s, ok := v.(string); ok {
			approvalPolicy = s
		}
	}

	var businessData map[string]any
	json.Unmarshal([]byte(instance.BusinessData), &businessData)

	formDataJSON, _ := json.Marshal(formData)
	actionStatus := "approved"
	if action == "reject" {
		actionStatus = "rejected"
	}

	if err := dbutil.WithTx(e.db, func(tx *sql.Tx) error {
		completeSQL, completeArgs, _ := sqRawCompleteTask(taskID, actionStatus, comment, string(formDataJSON))
		if _, err := tx.Exec(completeSQL, completeArgs...); err != nil {
			return err
		}

		if action == "reject" {
			if err := e.completeInstanceTx(tx, instance.ID, "rejected"); err != nil {
				return err
			}
			return e.cancelPendingByInstanceTx(tx, instance.ID)
		}

		if action == "approve" && approvalPolicy == "any" {
			if err := e.cancelPendingByNodeTx(tx, instance.ID, task.NodeID); err != nil {
				return err
			}
			nextID := findNextEdgeTarget(&graph, task.NodeID)
			if nextID == "" {
				return appErr.Internal(fmt.Sprintf("节点 %s 没有后续路径", task.NodeID))
			}
			return e.advanceFromNodeTx(tx, instance, &graph, nextID, businessData)
		}

		if action == "approve" && approvalPolicy == "all" {
			pendingCount, err := e.countPendingByNodeTx(tx, instance.ID, task.NodeID)
			if err != nil {
				return err
			}
			if pendingCount == 0 {
				nextID := findNextEdgeTarget(&graph, task.NodeID)
				if nextID == "" {
					return appErr.Internal(fmt.Sprintf("节点 %s 没有后续路径", task.NodeID))
				}
				return e.advanceFromNodeTx(tx, instance, &graph, nextID, businessData)
			}
			return nil
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

// CancelInstance 取消流程实例。
func (e *WorkflowEngine) CancelInstance(instanceID uint) error {
	if err := dbutil.WithTx(e.db, func(tx *sql.Tx) error {
		if err := e.completeInstanceTx(tx, instanceID, "cancelled"); err != nil {
			return err
		}
		return e.cancelPendingByInstanceTx(tx, instanceID)
	}); err != nil {
		return err
	}
	return nil
}

// evaluateConditionBranch 评估条件分支，返回匹配的下一节点 ID。
func (e *WorkflowEngine) evaluateConditionBranch(graph *WorkflowGraph, nodeID string, businessData map[string]any) (string, error) {
	var edges []WorkflowEdge
	for _, edge := range graph.Edges {
		if edge.SourceNodeID == nodeID {
			edges = append(edges, edge)
		}
	}

	for _, edge := range edges {
		condRaw, ok := edge.Properties["condition"]
		if !ok {
			continue
		}
		condJSON, err := json.Marshal(condRaw)
		if err != nil {
			continue
		}
		var cond EdgeCondition
		if err := json.Unmarshal(condJSON, &cond); err != nil {
			continue
		}
		if evaluateCondition(cond, businessData) {
			return edge.TargetNodeID, nil
		}
	}

	// 没有匹配的条件，取默认边（无 condition 的边）
	for _, edge := range edges {
		if _, ok := edge.Properties["condition"]; !ok {
			return edge.TargetNodeID, nil
		}
	}

	return "", appErr.Internal("条件分支无匹配路径")
}

// --- 辅助函数 ---

func findNextEdgeTarget(graph *WorkflowGraph, nodeID string) string {
	for _, edge := range graph.Edges {
		if edge.SourceNodeID == nodeID {
			return edge.TargetNodeID
		}
	}
	return ""
}

func evaluateCondition(cond EdgeCondition, data map[string]any) bool {
	dataVal, ok := data[cond.Field]
	if !ok {
		return false
	}

	switch cond.Operator {
	case "eq":
		return reflect.DeepEqual(dataVal, cond.Value)
	case "neq":
		return !reflect.DeepEqual(dataVal, cond.Value)
	case "gt":
		return compareFloat(dataVal, cond.Value) > 0
	case "gte":
		return compareFloat(dataVal, cond.Value) >= 0
	case "lt":
		return compareFloat(dataVal, cond.Value) < 0
	case "lte":
		return compareFloat(dataVal, cond.Value) <= 0
	case "contains":
		return strings.Contains(fmt.Sprintf("%v", dataVal), fmt.Sprintf("%v", cond.Value))
	}
	return false
}

func compareFloat(a, b any) float64 {
	fa := toFloat64(a)
	fb := toFloat64(b)
	return fa - fb
}

func toFloat64(v any) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	case json.Number:
		f, _ := val.Float64()
		return f
	}
	return math.NaN()
}

func extractAssigneeIDs(props map[string]any) []uint {
	// 尝试 assignee_ids (数组，会签/多人审批)
	if ids, ok := props["assignee_ids"]; ok {
		switch v := ids.(type) {
		case []any:
			var result []uint
			for _, raw := range v {
				result = append(result, toUint(raw))
			}
			return result
		case []uint:
			return v
		}
	}
	// 向后兼容：尝试 assignee_id（单个审批人）
	if id, ok := props["assignee_id"]; ok {
		return []uint{toUint(id)}
	}
	return nil
}

func toUint(v any) uint {
	switch val := v.(type) {
	case float64:
		return uint(val)
	case int:
		return uint(val)
	case int64:
		return uint(val)
	case uint:
		return val
	case string:
		n, _ := strconv.ParseUint(val, 10, 64)
		return uint(n)
	}
	return 0
}

// --- 事务内 SQL 执行辅助 ---

// workflowInsertBuilder 用于事务内创建 instance 记录
type workflowInsertBuilder struct{}

func (b *workflowInsertBuilder) buildInsertInstance(inst *WorkflowInstance) (string, []any, error) {
	return sqRawInsertInstance(inst.DefinitionID, inst.DefinitionVersion, inst.BusinessKey, inst.BusinessData, inst.Status, inst.CurrentNodeID, inst.InitiatedBy, inst.SourceCollection)
}

// 使用原生 SQL 字符串替代 squirrel（squirrel 对 *sql.Tx 支持不够直接）
// 这里用简单字符串构建以在事务内执行

func sqRawInsertInstance(definitionID uint, definitionVersion int, businessKey, businessData, status, currentNodeID string, initiatedBy uint, sourceCollection string) (string, []any, error) {
	q := `INSERT INTO workflow_instances (definition_id, definition_version, business_key, business_data, status, current_node_id, initiated_by, source_collection, created_at, updated_at)
	      VALUES (?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`
	return q, []any{definitionID, definitionVersion, businessKey, businessData, status, currentNodeID, initiatedBy, sourceCollection}, nil
}

func sqRawInsertTask(instanceID uint, definitionID uint, nodeID, nodeName, assigneeType string, assigneeID uint) (string, []any, error) {
	q := `INSERT INTO workflow_tasks (instance_id, definition_id, node_id, node_name, assignee_type, assignee_id, status, comment, form_data, created_at)
	      VALUES (?, ?, ?, ?, ?, ?, 'pending', '', '{}', datetime('now'))`
	return q, []any{instanceID, definitionID, nodeID, nodeName, assigneeType, assigneeID}, nil
}

func sqRawUpdateCurrentNode(instanceID uint, nodeID string) (string, []any, error) {
	q := `UPDATE workflow_instances SET current_node_id = ?, updated_at = datetime('now') WHERE id = ?`
	return q, []any{nodeID, instanceID}, nil
}

func sqRawUpdateStatusComplete(status string) (string, []any, error) {
	// 这个需要 instance ID 作为参数，但这里是为了 end 节点——实际需要的是传入的 instance
	// 在 advanceFromNodeTx 中 instance 是可用的，但此函数签名为通用
	// 改为 sqRawCompleteInstance
	return "", nil, fmt.Errorf("use sqRawCompleteInstance instead")
}

func sqRawCompleteInstance(instanceID uint, status string) (string, []any) {
	q := `UPDATE workflow_instances SET status = ?, updated_at = datetime('now'), completed_at = datetime('now') WHERE id = ?`
	return q, []any{status, instanceID}
}

func sqRawCompleteTask(taskID uint, status, comment, formData string) (string, []any, error) {
	q := `UPDATE workflow_tasks SET status = ?, comment = ?, form_data = ?, completed_at = datetime('now') WHERE id = ?`
	return q, []any{status, comment, formData, taskID}, nil
}

func (e *WorkflowEngine) completeInstanceTx(tx *sql.Tx, instanceID uint, status string) error {
	q, args := sqRawCompleteInstance(instanceID, status)
	_, err := tx.Exec(q, args...)
	return err
}

func (e *WorkflowEngine) cancelPendingByNodeTx(tx *sql.Tx, instanceID uint, nodeID string) error {
	q := `UPDATE workflow_tasks SET status = 'cancelled', completed_at = datetime('now') WHERE instance_id = ? AND node_id = ? AND status = 'pending'`
	_, err := tx.Exec(q, instanceID, nodeID)
	return err
}

func (e *WorkflowEngine) cancelPendingByInstanceTx(tx *sql.Tx, instanceID uint) error {
	q := `UPDATE workflow_tasks SET status = 'rejected', completed_at = datetime('now') WHERE instance_id = ? AND status = 'pending'`
	_, err := tx.Exec(q, instanceID)
	return err
}

func (e *WorkflowEngine) countPendingByNodeTx(tx *sql.Tx, instanceID uint, nodeID string) (int, error) {
	q := `SELECT COUNT(*) FROM workflow_tasks WHERE instance_id = ? AND node_id = ? AND status = 'pending'`
	var count int
	err := tx.QueryRow(q, instanceID, nodeID).Scan(&count)
	return count, err
}
