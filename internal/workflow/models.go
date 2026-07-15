package workflow

import "time"

// TableName constants
const (
	TableWorkflowDefinitions = "workflow_definitions"
	TableWorkflowInstances   = "workflow_instances"
	TableWorkflowTasks       = "workflow_tasks"
)

// WorkflowDefinition 流程定义。
type WorkflowDefinition struct {
	ID                  uint       `json:"id"`
	Name                string     `json:"name"`
	Slug                string     `json:"slug"`
	Description         string     `json:"description"`
	Status              string     `json:"status"` // draft | published
	Definition          string     `json:"definition"`
	PublishedDefinition string     `json:"published_definition"`
	Version             int        `json:"version"`
	PublishedAt         *time.Time `json:"published_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// CreateWorkflowReq 创建流程定义请求。
type CreateWorkflowReq struct {
	Name        string `json:"name" binding:"required,min=1,max=128"`
	Slug        string `json:"slug" binding:"required,min=1,max=128"`
	Description string `json:"description" binding:"max=2000"`
}

// UpdateWorkflowReq 更新流程定义请求（所有字段可选）。
type UpdateWorkflowReq struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
	Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
}

// SaveDefinitionReq 保存流程图定义请求。
type SaveDefinitionReq struct {
	Definition string `json:"definition" binding:"required"`
}

// WorkflowInstance 流程实例。
type WorkflowInstance struct {
	ID                uint           `json:"id"`
	DefinitionID      uint           `json:"definition_id"`
	DefinitionVersion int            `json:"definition_version"`
	BusinessKey       string         `json:"business_key"`
	BusinessData      string         `json:"business_data"`
	Status            string         `json:"status"` // running | completed | cancelled | rejected
	CurrentNodeID     string         `json:"current_node_id"`
	InitiatedBy       uint           `json:"initiated_by"`
	SourceCollection  string         `json:"source_collection"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	CompletedAt       *time.Time     `json:"completed_at,omitempty"`
	DefinitionName    string         `json:"definition_name,omitempty"`
	InitiatorName     string         `json:"initiator_name,omitempty"`
	Tasks             []WorkflowTask `json:"tasks,omitempty"`
}

// StartInstanceReq 启动流程实例请求。
type StartInstanceReq struct {
	BusinessKey  string         `json:"business_key"`
	BusinessData map[string]any `json:"business_data"`
}

// WorkflowTask 流程任务。
// 一个审批节点可为多个审批人创建多条 Task（共享 node_id）。
// approval_policy 存储在 node.Properties 中（"any" | "all"），不在 Task 上。
type WorkflowTask struct {
	ID           uint       `json:"id"`
	InstanceID   uint       `json:"instance_id"`
	DefinitionID uint       `json:"definition_id"`
	NodeID       string     `json:"node_id"`       // 同一节点的多条 Task 共享此 ID
	NodeName     string     `json:"node_name"`
	AssigneeType string     `json:"assignee_type"` // user | role
	AssigneeID   uint       `json:"assignee_id"`   // 每条 Task 对应一个审批人
	Status       string     `json:"status"`        // pending | approved | rejected | cancelled
	Comment      string     `json:"comment"`
	FormData     string     `json:"form_data"`
	CreatedAt    time.Time  `json:"created_at"`
	CompletedAt  *time.Time `json:"completed_at,omitempty"`
	InstanceName string     `json:"instance_name,omitempty"`
	AssigneeName string     `json:"assignee_name,omitempty"`
}

// CompleteTaskReq 审批任务请求。
type CompleteTaskReq struct {
	Comment  string         `json:"comment"`
	FormData map[string]any `json:"form_data"`
}

// WorkflowGraph LogicFlow 图数据结构。
type WorkflowGraph struct {
	Nodes []WorkflowNode `json:"nodes"`
	Edges []WorkflowEdge `json:"edges"`
}

// WorkflowNode 流程节点。
type WorkflowNode struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"` // wf-start | wf-approval | wf-condition | wf-notify | wf-end
	X          float64        `json:"x"`
	Y          float64        `json:"y"`
	Text       any            `json:"text"` // LogicFlow: string 或 {value: string}
	Properties map[string]any `json:"properties"`
}

// WorkflowEdge 流程边。
type WorkflowEdge struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	SourceNodeID string         `json:"sourceNodeId"`
	TargetNodeID string         `json:"targetNodeId"`
	Properties   map[string]any `json:"properties"`
}

// EdgeCondition 边上的条件定义（存储在 edge.properties.condition 中）。
type EdgeCondition struct {
	Field    string `json:"field"`
	Operator string `json:"operator"` // eq | neq | gt | gte | lt | lte | contains
	Value    any    `json:"value"`
}

// GetNodeText 提取节点显示文本（兼容 string 和 {value: string} 两种格式）。
func (n WorkflowNode) GetNodeText() string {
	switch v := n.Text.(type) {
	case string:
		return v
	case map[string]any:
		if val, ok := v["value"].(string); ok {
			return val
		}
	}
	return ""
}
