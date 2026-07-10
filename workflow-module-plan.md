# Workflow Module Design Plan

## Context

lite-baas 当前缺少流程审批能力。需新增一套完整的流程模块，包含：后台 API（流程定义 CRUD、实例启动/流转、任务审批）、前端可视化流程设计器（基于 LogicFlow 2.x）、完整流程执行引擎（节点流转、条件分支、审批/驳回），以及为未来付费模块预留的 License 授权接口（接口定义 + 社区版 Stub + 中间件拦截 + 状态 API）。还需支持 Collection 数据联动——当集合记录创建时自动触发关联流程。同时需要将流程能力集成到现有页面 DSL 系统中，使用户可以在页面编辑器中配置流程启动、审批操作，并在运行时页面中展示待办任务列表。

技术选型已确定：前端流程设计器使用 LogicFlow 2.x（`@logicflow/core` + `@logicflow/extension`）；首期包含完整流程执行引擎；包含 Collection 数据联动触发；License 采用接口+社区版 Stub 模式；流程与页面集成通过 DSL 事件系统扩展（新增 3 种 EventAction type + 1 种 Component type）实现。

## Approach

### Step 1 — Database Migration & Table Constants

**依赖**：无。**被依赖**：Step 3-7。

在 `internal/database/tables.go` 中新增 4 个常量到现有 `const` 块（`TableMenus` 之后）：

```go
TableWorkflowDefinitions = "workflow_definitions"
TableWorkflowInstances   = "workflow_instances"
TableWorkflowTasks        = "workflow_tasks"
TableWorkflowTriggers     = "workflow_triggers"
```

同步加入 `AllTables()` 返回切片末尾（`TableMenus` 之后）。

在 `internal/database/migration.go` 的 `migrations` 切片中新增 4 条 DDL，位置在 `create menus`（第 111 行附近）之后、`create indexes`（第 113 行附近）之前：

```sql
-- workflow_definitions
CREATE TABLE IF NOT EXISTS workflow_definitions (
  id                   INTEGER PRIMARY KEY AUTOINCREMENT,
  name                 TEXT NOT NULL,
  slug                 TEXT NOT NULL UNIQUE,
  description          TEXT DEFAULT '',
  status               TEXT NOT NULL DEFAULT 'draft',
  definition           TEXT DEFAULT '{}',
  published_definition TEXT DEFAULT '{}',
  version              INTEGER NOT NULL DEFAULT 1,
  published_at         DATETIME,
  created_at           DATETIME NOT NULL,
  updated_at           DATETIME NOT NULL
);

-- workflow_instances
CREATE TABLE IF NOT EXISTS workflow_instances (
  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
  definition_id      INTEGER NOT NULL,
  definition_version INTEGER NOT NULL DEFAULT 1,
  business_key       TEXT DEFAULT '',
  business_data      TEXT DEFAULT '{}',
  status             TEXT NOT NULL DEFAULT 'running',
  current_node_id    TEXT DEFAULT '',
  initiated_by       INTEGER NOT NULL,
  created_at         DATETIME NOT NULL,
  updated_at         DATETIME NOT NULL,
  completed_at       DATETIME,
  FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
);

-- workflow_tasks
CREATE TABLE IF NOT EXISTS workflow_tasks (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  instance_id   INTEGER NOT NULL,
  definition_id INTEGER NOT NULL,
  node_id       TEXT NOT NULL,
  node_name     TEXT DEFAULT '',
  assignee_type TEXT NOT NULL DEFAULT 'user',
  assignee_id   INTEGER NOT NULL,
  status        TEXT NOT NULL DEFAULT 'pending',
  comment       TEXT DEFAULT '',
  form_data     TEXT DEFAULT '{}',
  created_at    DATETIME NOT NULL,
  completed_at  DATETIME,
  FOREIGN KEY (instance_id) REFERENCES workflow_instances(id) ON DELETE CASCADE,
  FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
);

-- workflow_triggers
CREATE TABLE IF NOT EXISTS workflow_triggers (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  definition_id   INTEGER NOT NULL,
  trigger_type    TEXT NOT NULL DEFAULT 'collection_create',
  collection_slug TEXT DEFAULT '',
  created_at      DATETIME NOT NULL,
  updated_at      DATETIME NOT NULL,
  FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
);
```

在 `create indexes` migration（第 113-118 行附近）的 SQL 字符串中追加 5 条索引：

```sql
CREATE INDEX IF NOT EXISTS idx_instances_definition ON workflow_instances(definition_id);
CREATE INDEX IF NOT EXISTS idx_instances_status ON workflow_instances(status);
CREATE INDEX IF NOT EXISTS idx_tasks_assignee ON workflow_tasks(assignee_type, assignee_id, status);
CREATE INDEX IF NOT EXISTS idx_tasks_instance ON workflow_tasks(instance_id);
CREATE INDEX IF NOT EXISTS idx_triggers_collection ON workflow_triggers(collection_slug);
```

### Step 2 — License Framework

**依赖**：Step 1（无直接依赖，但逻辑上先建框架）。**被依赖**：Step 5, 6, 8, 14。

**新建 `internal/license/license.go`**：

定义 Manager interface + Info struct + Edition/Feature 常量 + CommunityManager stub。

```go
package license

import (
    "fmt"
    "time"
    appErr "lite-baas/pkg/errors"
)

type Edition string
const (
    EditionCommunity  Edition = "community"
    EditionEnterprise Edition = "enterprise"
)

type Feature string
const (
    FeatureWorkflow           Feature = "workflow"
    FeatureWorkflowScript     Feature = "workflow_script"
    FeatureWorkflowTimer      Feature = "workflow_timer"
    FeatureWorkflowSubprocess Feature = "workflow_subprocess"
)

type Info struct {
    Valid        bool       `json:"valid"`
    Edition      Edition    `json:"edition"`
    Features     []Feature  `json:"features"`
    ExpiresAt    *time.Time `json:"expires_at,omitempty"`
    MaxInstances int        `json:"max_instances"`
    LicensedTo   string     `json:"licensed_to,omitempty"`
}

type Manager interface {
    CheckFeature(feature Feature) error
    GetInfo() *Info
    Activate(key string) (*Info, error)
}
```

CommunityManager stub（同文件）：
- `CheckFeature` — 遍历 `communityFeatures = []Feature{FeatureWorkflow}`，命中返回 nil，未命中返回 `appErr.Forbidden(fmt.Sprintf("功能 %s 需要企业版授权", feature))`
- `GetInfo` — 返回 `&Info{Valid: true, Edition: EditionCommunity, Features: communityFeatures, MaxInstances: 0}`
- `Activate` — 返回 `nil, appErr.BadRequest("社区版不支持授权激活")`

**新建 `internal/middleware/license.go`** — FeatureGate 中间件：

```go
package middleware

import (
    appErr "lite-baas/pkg/errors"
    "lite-baas/internal/license"
    "github.com/gin-gonic/gin"
)

func FeatureGate(mgr license.Manager, feature license.Feature) gin.HandlerFunc {
    return func(c *gin.Context) {
        if err := mgr.CheckFeature(feature); err != nil {
            if ae, ok := err.(*appErr.AppError); ok {
                c.AbortWithStatusJSON(ae.HTTPCode, gin.H{"error": map[string]any{
                    "code": ae.Code, "message": ae.Message, "details": ae.Details,
                }})
            } else {
                c.AbortWithStatusJSON(500, gin.H{"error": map[string]any{"code": "INTERNAL_ERROR", "message": err.Error()}})
            }
            return
        }
        c.Next()
    }
}
```

**新建 `internal/handler/license_handler.go`**：

```go
type LicenseHandler struct {
    mgr license.Manager
}
func NewLicenseHandler(mgr license.Manager) *LicenseHandler
func (h *LicenseHandler) Status(c *gin.Context)   // GET /license/status → Success(c, h.mgr.GetInfo())
func (h *LicenseHandler) Activate(c *gin.Context)  // POST /license/activate → bind {key string} → h.mgr.Activate(key)
```

`Activate` 绑定结构体：`struct{ Key string \`json:"key" binding:"required"\` }`。成功返回 `Success(c, info)`，失败返回 `RespondError(c, err)`。复用 `internal/handler/response.go` 的 `Success` / `RespondError`。

### Step 3 — Workflow Models

**依赖**：Step 1。**被依赖**：Step 4, 5, 6。

**新建 `internal/models/workflow.go`** — 遵循现有 model 模式（plain struct + JSON tag + binding tag + 请求体分离，参考 `internal/models/collection.go` 和 `internal/models/page.go`）：

```go
package models

import "time"

// WorkflowDefinition 流程定义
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

type CreateWorkflowReq struct {
    Name        string `json:"name" binding:"required,min=1,max=128"`
    Slug        string `json:"slug" binding:"required,min=1,max=128"`
    Description string `json:"description" binding:"max=2000"`
}

type UpdateWorkflowReq struct {
    Name        *string `json:"name" binding:"omitempty,min=1,max=128"`
    Slug        *string `json:"slug" binding:"omitempty,min=1,max=128"`
    Description *string `json:"description" binding:"omitempty,max=2000"`
}

type SaveDefinitionReq struct {
    Definition string `json:"definition" binding:"required"`
}

// WorkflowInstance 流程实例
type WorkflowInstance struct {
    ID                uint       `json:"id"`
    DefinitionID      uint       `json:"definition_id"`
    DefinitionVersion int        `json:"definition_version"`
    BusinessKey       string     `json:"business_key"`
    BusinessData      string     `json:"business_data"`
    Status            string     `json:"status"` // running | completed | cancelled | rejected
    CurrentNodeID     string     `json:"current_node_id"`
    InitiatedBy       uint       `json:"initiated_by"`
    CreatedAt         time.Time  `json:"created_at"`
    UpdatedAt         time.Time  `json:"updated_at"`
    CompletedAt       *time.Time `json:"completed_at,omitempty"`
    DefinitionName    string     `json:"definition_name,omitempty"`
    InitiatorName     string     `json:"initiator_name,omitempty"`
    Tasks             []WorkflowTask `json:"tasks,omitempty"`
}

type StartInstanceReq struct {
    BusinessKey  string          `json:"business_key"`
    BusinessData map[string]any `json:"business_data"`
}

// WorkflowTask 流程任务。一个审批节点可创建多条 Task（每个审批人一条），共享 node_id。
// approval_policy 存储在 node.Properties 中（"any"|"all"），不在 Task 上。
type WorkflowTask struct {
    ID           uint       `json:"id"`
    InstanceID   uint       `json:"instance_id"`
    DefinitionID uint       `json:"definition_id"`
    NodeID       string     `json:"node_id"`        // 同一节点的多条 Task 共享此 ID
    NodeName     string     `json:"node_name"`
    AssigneeType string     `json:"assignee_type"`  // user | role
    AssigneeID   uint       `json:"assignee_id"`    // 单个审批人 ID（每条 Task 对应一人）
    Status       string     `json:"status"`         // pending | approved | rejected | cancelled
    Comment      string     `json:"comment"`
    FormData     string     `json:"form_data"`
    CreatedAt    time.Time  `json:"created_at"`
    CompletedAt  *time.Time `json:"completed_at,omitempty"`
    InstanceName string     `json:"instance_name,omitempty"`
    AssigneeName string     `json:"assignee_name,omitempty"`
}

type CompleteTaskReq struct {
    Comment  string          `json:"comment"`
    FormData map[string]any `json:"form_data"`
}

// WorkflowTrigger 流程触发器
type WorkflowTrigger struct {
    ID             uint      `json:"id"`
    DefinitionID   uint      `json:"definition_id"`
    TriggerType    string    `json:"trigger_type"` // collection_create | manual
    CollectionSlug string    `json:"collection_slug"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}

type CreateTriggerReq struct {
    TriggerType    string `json:"trigger_type" binding:"required,oneof=collection_create manual"`
    CollectionSlug string `json:"collection_slug" binding:"max=128"`
}
```

**新建 `internal/models/workflow_graph.go`** — LogicFlow 图解析模型（用于引擎解析 LogicFlow JSON）：

```go
package models

// WorkflowGraph LogicFlow 图数据结构
type WorkflowGraph struct {
    Nodes []WorkflowNode `json:"nodes"`
    Edges []WorkflowEdge `json:"edges"`
}

type WorkflowNode struct {
    ID         string          `json:"id"`
    Type       string          `json:"type"` // wf-start | wf-approval | wf-condition | wf-notify | wf-end
    X          float64         `json:"x"`
    Y          float64         `json:"y"`
    Text       any             `json:"text"` // LogicFlow: string 或 {value: string}
    Properties map[string]any  `json:"properties"`
}

type WorkflowEdge struct {
    ID           string         `json:"id"`
    Type         string         `json:"type"`
    SourceNodeID string         `json:"sourceNodeId"`
    TargetNodeID string         `json:"targetNodeId"`
    Properties   map[string]any `json:"properties"`
}

// EdgeCondition 边上的条件定义（存储在 edge.properties.condition 中）
type EdgeCondition struct {
    Field    string `json:"field"`
    Operator string `json:"operator"` // eq | neq | gt | gte | lt | lte | contains
    Value    any    `json:"value"`
}

// GetNodeText 提取节点显示文本（兼容 string 和 {value: string} 两种格式）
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
```

### Step 4 — Repositories

**依赖**：Step 1, 3。**被依赖**：Step 5, 6, 7, 8。

遵循现有 repo 模式（参考 `internal/repository/menu_repo.go`、`internal/repository/page_repo.go`、`internal/repository/collection_repo.go`）：`struct{ db *sql.DB }` + `NewXxxRepo(db)` + column slice 常量 + `scanXxx(row *sql.Row)` + squirrel 查询构建 + `datetime('now')` 时间戳。

**新建 `internal/repository/workflow_def_repo.go`**：
- `WorkflowDefRepo struct{ db *sql.DB }`
- `NewWorkflowDefRepo(db *sql.DB) *WorkflowDefRepo`
- `var workflowDefCols = []string{"id","name","slug","description","status","definition","published_definition","version","published_at","created_at","updated_at"}`
- `scanWorkflowDef(row *sql.Row) (*models.WorkflowDefinition, error)` — 按列顺序 Scan 到 struct
- `Create(d *models.WorkflowDefinition) error` — squirrel Insert，时间用 `sq.Expr("datetime('now')")`
- `FindAll() ([]models.WorkflowDefinition, error)` — ORDER BY id DESC
- `FindByID(id uint) (*models.WorkflowDefinition, error)`
- `FindBySlug(slug string) (*models.WorkflowDefinition, error)`
- `Update(d *models.WorkflowDefinition) error` — squirrel Update 全字段
- `UpdateDefinition(id uint, definition string) error` — 仅更新 definition + updated_at
- `Publish(id uint, publishedDef string, version int) error` — UPDATE status='published', published_definition=?, version=?, published_at=datetime('now'), updated_at=datetime('now')
- `Delete(id uint) error`

**新建 `internal/repository/workflow_instance_repo.go`**：
- `WorkflowInstanceRepo struct{ db *sql.DB }`
- `NewWorkflowInstanceRepo(db *sql.DB) *WorkflowInstanceRepo`
- `var workflowInstanceCols = []string{"id","definition_id","definition_version","business_key","business_data","status","current_node_id","initiated_by","created_at","updated_at","completed_at"}`
- `scanWorkflowInstance(row *sql.Row) (*models.WorkflowInstance, error)`
- `Create(i *models.WorkflowInstance) error`
- `FindByID(id uint) (*models.WorkflowInstance, error)`
- `FindAll(filter map[string]any) ([]models.WorkflowInstance, error)` — 按 definition_id 和/或 status 过滤，ORDER BY id DESC
- `UpdateStatus(id uint, status string, currentNodeID string) error`
- `Complete(id uint, status string) error` — 设置 completed_at + status + updated_at
- `Delete(id uint) error`

**新建 `internal/repository/workflow_task_repo.go`**：
- `WorkflowTaskRepo struct{ db *sql.DB }`
- `NewWorkflowTaskRepo(db *sql.DB) *WorkflowTaskRepo`
- `var workflowTaskCols = []string{"id","instance_id","definition_id","node_id","node_name","assignee_type","assignee_id","status","comment","form_data","created_at","completed_at"}`
- `scanWorkflowTask(row *sql.Row) (*models.WorkflowTask, error)`
- `Create(t *models.WorkflowTask) error`
- `FindByID(id uint) (*models.WorkflowTask, error)`
- `FindByInstanceID(instanceID uint) ([]models.WorkflowTask, error)` — ORDER BY created_at
- `FindPendingByAssignee(assigneeType string, assigneeID uint) ([]models.WorkflowTask, error)` — WHERE assignee_type=? AND assignee_id=? AND status='pending'。当前用户看到的待办任务：多条 Task 中只要有一条属于自己且 pending 即可看到。MyTasks handler 遍历结果时去重（按 instance_id + node_id），同一节点的多个审批人任务只展示属于当前用户的那条。
- `FindPendingByNode(instanceID uint, nodeID string) ([]models.WorkflowTask, error)` — WHERE instance_id=? AND node_id=? AND status='pending'，返回某节点所有 pending 任务（用于"会签"策略判断是否全部完成）
- `Complete(id uint, status string, comment string, formData string) error` — 设置 status + comment + form_data + completed_at=datetime('now')
- `CancelPendingByNode(instanceID uint, nodeID string) error` — UPDATE workflow_tasks SET status='cancelled', completed_at=datetime('now') WHERE instance_id=? AND node_id=? AND status='pending'（用于"任一审批"通过后取消同节点其他 pending 任务）
- `CancelPendingByInstance(instanceID uint) error` — UPDATE workflow_tasks SET status='rejected', completed_at=datetime('now') WHERE instance_id=? AND status='pending'

**新建 `internal/repository/workflow_trigger_repo.go`**：
- `WorkflowTriggerRepo struct{ db *sql.DB }`
- `NewWorkflowTriggerRepo(db *sql.DB) *WorkflowTriggerRepo`
- `var workflowTriggerCols = []string{"id","definition_id","trigger_type","collection_slug","created_at","updated_at"}`
- `scanWorkflowTrigger(row *sql.Row) (*models.WorkflowTrigger, error)`
- `Create(t *models.WorkflowTrigger) error`
- `FindByDefinitionID(defID uint) ([]models.WorkflowTrigger, error)`
- `FindByCollectionSlug(slug string) ([]models.WorkflowTrigger, error)` — 用于触发器集成
- `Delete(id uint) error`
- `DeleteByDefinitionID(defID uint) error`

### Step 5 — Workflow Engine

**依赖**：Step 3, 4, 2。**被依赖**：Step 6, 7, 8。

**新建 `internal/handler/workflow_engine.go`** — 核心执行引擎：

```go
type WorkflowEngine struct {
    db           *sql.DB
    defRepo      *repository.WorkflowDefRepo
    instanceRepo *repository.WorkflowInstanceRepo
    taskRepo     *repository.WorkflowTaskRepo
    userRepo     *repository.UserRepo
    licenseMgr   license.Manager
}

func NewWorkflowEngine(
    db *sql.DB,
    defRepo *repository.WorkflowDefRepo,
    instanceRepo *repository.WorkflowInstanceRepo,
    taskRepo *repository.WorkflowTaskRepo,
    userRepo *repository.UserRepo,
    mgr license.Manager,
) *WorkflowEngine
```

**核心方法**：

**`StartInstance(definitionID uint, businessKey string, businessData map[string]any, initiatedBy uint) (*models.WorkflowInstance, error)`**
- License 检查：`licenseMgr.CheckFeature(license.FeatureWorkflow)`，失败则返回错误
- 加载 `defRepo.FindByID(definitionID)`，验证 `status == "published"`，否则返回 `appErr.BadRequest("流程定义未发布")`
- 解析 `published_definition` 为 `models.WorkflowGraph`（`json.Unmarshal`）
- 查找 `type == "wf-start"` 的节点，找不到则返回 `appErr.Internal("流程定义缺少开始节点")`
- 将 `businessData` 序列化为 JSON 字符串
- 在事务中（`dbutil.WithTx`，参考 `internal/handler/collection_handler.go:105` 的用法）：
  - 创建 instance 记录：status="running", current_node_id=start node ID, definition_version=def.Version
  - 调用 `advanceFromNode(instance, graph, startNodeID, businessData)`

**`advanceFromNode(instance *models.WorkflowInstance, graph *models.WorkflowGraph, nodeID string, businessData map[string]any) error`**
- 查找 node（在 graph.Nodes 中按 ID 匹配）
- 根据 node.Type：
  - `wf-start`：查找从该节点出发的 edges（sourceNodeID == nodeID），取第一条 edge 的 targetNodeID，递归 `advanceFromNode`
  - `wf-end`：调用 `instanceRepo.Complete(instance.ID, "completed")`
  - `wf-approval`：从 `node.Properties` 读取 `assignee_ids`（`[]any` → 转为 `[]uint`）和 `approval_policy`（`string`，`"any"` 或 `"all"`，默认 `"any"`）。如果 `assignee_ids` 不存在则尝试读取 `assignee_id`（单个，向后兼容）。为每个 assignee_id 创建一条 WorkflowTask（status="pending", node_name=GetNodeText(), assignee_type="user"）。更新 `instanceRepo.UpdateStatus(instance.ID, "running", nodeID)`。停止（等待用户审批）。缺少 assignee_ids 且缺少 assignee_id → 返回 `appErr.ValidationError("审批节点缺少审批人配置", nil)`
  - `wf-notify`：记录日志 `log.Printf("[workflow] notify: node=%s instance=%d", nodeID, instance.ID)`，查找后续 edges，递归 advance
  - `wf-condition`：调用 `evaluateConditionBranch(graph, nodeID, businessData)` 找到下一节点 ID，递归 advance
- 边界处理：
  - approval 节点缺少 assignee_ids 且缺少 assignee_id → 返回 `appErr.ValidationError("审批节点缺少审批人配置", nil)`
  - 找不到从某节点的出边（非 end 节点）→ 返回 `appErr.Internal("流程节点 %s 没有后续路径", nodeID)`

**`evaluateConditionBranch(graph *models.WorkflowGraph, nodeID string, businessData map[string]any) (string, error)`**
- 查找从 nodeID 出发的所有 edges
- 对每条 edge：检查 `edge.Properties["condition"]` 是否存在
- 如果存在：`json.Marshal` condition → `json.Unmarshal` 为 `EdgeCondition`，调用 `evaluateCondition(cond, businessData)`
- 第一个匹配的 edge 的 targetNodeID 即为下一节点
- 如果无条件匹配：取无 condition 的默认 edge 的 targetNodeID
- 如果没有默认 edge：返回 `appErr.Internal("条件分支无匹配路径")`

**`evaluateCondition(cond models.EdgeCondition, data map[string]any) bool`**
- 从 data 中取 `cond.Field` 的值
- 按 `cond.Operator` 比较：
  - `eq` / `neq`：反射比较
  - `gt` / `gte` / `lt` / `lte`：将两值转为 float64 比较
  - `contains`：`strings.Contains(fmt.Sprintf("%v", dataValue), fmt.Sprintf("%v", cond.Value))`
- 如果 data 中不存在该 Field，返回 false

**`CompleteTask(taskID uint, action string, comment string, formData map[string]any) error`**
- action = "approve" | "reject"
- 加载 task（`taskRepo.FindByID`），验证 `status == "pending"`，否则返回 `appErr.BadRequest("任务已处理")`
- 序列化 formData 为 JSON
- 在事务中（`dbutil.WithTx`）：
  - `taskRepo.Complete(taskID, action, comment, formDataJSON)` — action 映射到 status：approve → "approved", reject → "rejected"
  - 加载 instance + published_definition，解析 graph，查找 task.NodeID 对应的 node
  - 读取 `node.Properties["approval_policy"]`（"any"|"all"，默认 "any"）
  - 如果 action == "reject"（任何策略下驳回都终止流程）：
    - `instanceRepo.Complete(instance.ID, "rejected")`
    - `taskRepo.CancelPendingByInstance(instance.ID)`
  - 如果 action == "approve" 且 approval_policy == "any"（任一审批）：
    - `taskRepo.CancelPendingByNode(instance.ID, task.NodeID)` — 取消同节点其他 pending 任务
    - 查找从 task.NodeID 出发的 edges，取第一条 target
    - 调用 `advanceFromNode(instance, graph, targetNodeID, businessData)`
  - 如果 action == "approve" 且 approval_policy == "all"（会签）：
    - `taskRepo.FindPendingByNode(instance.ID, task.NodeID)` — 查询同节点是否还有 pending 任务
    - 如果 remaining == 0（全部审批通过）：
      - 查找从 task.NodeID 出发的 edges，取第一条 target
      - 调用 `advanceFromNode(instance, graph, targetNodeID, businessData)`
    - 如果 remaining > 0（还有人未审批）：
      - 不推进流程，instance 留在当前节点，等待其余审批人处理
      - 事务正常提交（仅完成当前 task）

**`CancelInstance(instanceID uint) error`**
- `instanceRepo.UpdateStatus(instanceID, "cancelled", "")`
- `taskRepo.CancelPendingByInstance(instanceID)`
- `instanceRepo.Complete(instanceID, "cancelled")`

### Step 6 — Workflow Handlers & Routes

**依赖**：Step 4, 5, 2。**被依赖**：Step 8。

**新建 `internal/handler/workflow_handler.go`** — 遵循现有 handler 模式（参考 `internal/handler/menu_handler.go`、`internal/handler/page_handler.go`）：

```go
type WorkflowHandler struct {
    db           *sql.DB
    defRepo      *repository.WorkflowDefRepo
    instanceRepo *repository.WorkflowInstanceRepo
    taskRepo     *repository.WorkflowTaskRepo
    triggerRepo  *repository.WorkflowTriggerRepo
    userRepo     *repository.UserRepo
    engine       *WorkflowEngine
    licenseMgr   license.Manager
}

func NewWorkflowHandler(
    db *sql.DB,
    defRepo *repository.WorkflowDefRepo,
    instanceRepo *repository.WorkflowInstanceRepo,
    taskRepo *repository.WorkflowTaskRepo,
    triggerRepo *repository.WorkflowTriggerRepo,
    userRepo *repository.UserRepo,
    engine *WorkflowEngine,
    mgr license.Manager,
) *WorkflowHandler
```

**方法清单**（每方法遵循 bind → validate → repo → respond 模式，复用 `response.go` 的 `Success`/`Created`/`NoContent`/`RespondError`）：

| 方法 | 路由 | 行为 |
|---|---|---|
| `ListDefs` | GET /workflows | `defRepo.FindAll()` → `Success(c, list)` |
| `CreateDef` | POST /workflows | bind `CreateWorkflowReq` → 检查 slug 重复（`defRepo.FindBySlug`）→ `defRepo.Create()` → `Created(c, def)` |
| `GetDef` | GET /workflows/:wid | `defRepo.FindByID()` → `Success` |
| `UpdateDef` | PUT /workflows/:wid | bind `UpdateWorkflowReq` → partial update → `defRepo.Update()` → `Success` |
| `DeleteDef` | DELETE /workflows/:wid | `defRepo.Delete()` → `triggerRepo.DeleteByDefinitionID()` → `NoContent` |
| `GetDefinition` | GET /workflows/:wid/definition | `defRepo.FindByID()` → `Success(c, def.Definition)` |
| `SaveDefinition` | PUT /workflows/:wid/definition | bind `SaveDefinitionReq` → `defRepo.UpdateDefinition()` → `Success` |
| `PublishDef` | POST /workflows/:wid/publish | 加载 definition JSON → 解析为 WorkflowGraph → 校验有 wf-start 节点 → `defRepo.Publish(id, definition, version+1)` → `Success` |
| `ListTriggers` | GET /workflows/:wid/triggers | `triggerRepo.FindByDefinitionID()` → `Success` |
| `CreateTrigger` | POST /workflows/:wid/triggers | bind `CreateTriggerReq` → 检查 collection_slug 存在（`collectionRepo.FindByAPISlug`，但 handler 不持有 collectionRepo，所以仅校验非空）→ `triggerRepo.Create()` → `Created` |
| `DeleteTrigger` | DELETE /workflows/:wid/triggers/:tid | `triggerRepo.Delete()` → `NoContent` |
| `StartInstance` | POST /workflows/:wid/instances | bind `StartInstanceReq` → 从 context 取 userID（`middleware.CtxUserID`）→ `engine.StartInstance()` → `Created` |
| `ListInstances` | GET /workflow-instances | 从 query 取 definition_id/status 过滤 → `instanceRepo.FindAll()` → 填充 definition_name + initiator_name（`userRepo.FindByID`）→ `Success` |
| `GetInstance` | GET /workflow-instances/:iid | `instanceRepo.FindByID()` → `taskRepo.FindByInstanceID()` → 填充 names → `Success` |
| `CancelInstance` | POST /workflow-instances/:iid/cancel | `engine.CancelInstance()` → `Success` |
| `MyTasks` | GET /workflow-tasks | 从 context 取 userID → `taskRepo.FindPendingByAssignee("user", userID)` → 填充 instance_name + assignee_name → `Success` |
| `GetTask` | GET /workflow-tasks/:tid | `taskRepo.FindByID()` → 填充 names → `Success` |
| `ApproveTask` | POST /workflow-tasks/:tid/approve | bind `CompleteTaskReq` → `engine.CompleteTask(id, "approve", ...)` → `Success` |
| `RejectTask` | POST /workflow-tasks/:tid/reject | bind `CompleteTaskReq` → `engine.CompleteTask(id, "reject", ...)` → `Success` |

`ListInstances` 的过滤参数解析：从 `c.Query("definition_id")` 和 `c.Query("status")` 提取，非空时加入 filter map。参考 `dynamic_handler.go:53` 的 `filter.Parse` 模式但简化为手动提取（因为 instance 查询不需要 Django-style 过滤器）。

`StartInstance` 取 userID：`userID, _ := c.Get(middleware.CtxUserID)`，类型断言为 `uint`（middleware 中存的是 `int`，需转换）。

**路由注册** — 在 `internal/router/management_router.go` 的 `registerManagementRoutes` 函数末尾（第 83 行 `}` 之前）添加：

```go
// 流程定义管理
workflows := v1.Group("/workflows")
{
    workflows.GET("", h.Workflow.ListDefs)
    workflows.POST("", h.Workflow.CreateDef)
    workflows.GET("/:wid", h.Workflow.GetDef)
    workflows.PUT("/:wid", h.Workflow.UpdateDef)
    workflows.DELETE("/:wid", h.Workflow.DeleteDef)
    workflows.GET("/:wid/definition", h.Workflow.GetDefinition)
    workflows.PUT("/:wid/definition", h.Workflow.SaveDefinition)
    workflows.POST("/:wid/publish", h.Workflow.PublishDef)
    // 触发器
    workflows.GET("/:wid/triggers", h.Workflow.ListTriggers)
    workflows.POST("/:wid/triggers", h.Workflow.CreateTrigger)
    workflows.DELETE("/:wid/triggers/:tid", h.Workflow.DeleteTrigger)
    // 启动实例
    workflows.POST("/:wid/instances", h.Workflow.StartInstance)
}

// 流程实例（独立路由组，避免与 :wid 冲突）
workflowInstances := v1.Group("/workflow-instances")
{
    workflowInstances.GET("", h.Workflow.ListInstances)
    workflowInstances.GET("/:iid", h.Workflow.GetInstance)
    workflowInstances.POST("/:iid/cancel", h.Workflow.CancelInstance)
}

// 流程任务
workflowTasks := v1.Group("/workflow-tasks")
{
    workflowTasks.GET("", h.Workflow.MyTasks)
    workflowTasks.GET("/:tid", h.Workflow.GetTask)
    workflowTasks.POST("/:tid/approve", h.Workflow.ApproveTask)
    workflowTasks.POST("/:tid/reject", h.Workflow.RejectTask)
}

// 授权管理
licenseRoutes := v1.Group("/license")
{
    licenseRoutes.GET("/status", h.License.Status)
    licenseRoutes.POST("/activate", h.License.Activate)
}
```

**Handlers struct 更新** — 在 `internal/router/router.go` 的 `Handlers` struct（第 18-28 行）中新增两个字段：

```go
Workflow *handler.WorkflowHandler
License  *handler.LicenseHandler
```

### Step 7 — Collection Trigger Integration

**依赖**：Step 4, 5。**被依赖**：Step 8。

修改 `internal/handler/dynamic_handler.go`：

1. `DataHandler` struct（第 15-18 行）新增字段：

```go
type DataHandler struct {
    db             *sql.DB
    collectionRepo *repository.CollectionRepo
    triggerRepo    *repository.WorkflowTriggerRepo
    engine         *WorkflowEngine
}
```

2. `NewDataHandler`（第 21-26 行）签名变更：

```go
func NewDataHandler(db *sql.DB, cr *repository.CollectionRepo, tr *repository.WorkflowTriggerRepo, engine *WorkflowEngine) *DataHandler {
    return &DataHandler{
        db:             db,
        collectionRepo: cr,
        triggerRepo:    tr,
        engine:         engine,
    }
}
```

3. 在 `Create` 方法（第 69-87 行）的 `Created(c, result)` 之后追加触发检查：

```go
Created(c, result)

// 异步检查流程触发器
if h.triggerRepo != nil && h.engine != nil {
    go func() {
        triggers, err := h.triggerRepo.FindByCollectionSlug(collection.APISlug)
        if err != nil {
            log.Printf("[workflow] 查询触发器失败: %v", err)
            return
        }
        for _, t := range triggers {
            if t.TriggerType == "collection_create" {
                _, err := h.engine.StartInstance(t.DefinitionID, "", result, 0)
                if err != nil {
                    log.Printf("[workflow] 自动启动流程失败: def=%d err=%v", t.DefinitionID, err)
                }
            }
        }
    }()
}
```

注意：goroutine 中无法获取 gin context 的 userID，传入 `initiatedBy=0`（系统触发）。`result` 是 `map[string]any`，作为 businessData 传入。

需在 `dynamic_handler.go` 的 import 块中新增 `"log"` 和 `"lite-baas/internal/middleware"`（如果需要 userID 可从 context 取，但异步 goroutine 中 context 已失效，故用 0）。

**所有 callsite 更新** — `NewDataHandler` 的唯一调用点在 `cmd/server/main.go:31`，从 `handler.NewDataHandler(db, collectionRepo)` 改为 `handler.NewDataHandler(db, collectionRepo, workflowTriggerRepo, workflowEngine)`。无其他 callsite（grep `NewDataHandler` 返回仅此一处）。

### Step 8 — Main Wiring

**依赖**：Step 2, 4, 5, 6, 7。**被依赖**：无（最终接线）。

修改 `cmd/server/main.go`：

1. 新增 import：`"lite-baas/internal/license"`

2. 在 repo 创建块（第 21-27 行之后）新增：

```go
workflowDefRepo := repository.NewWorkflowDefRepo(db)
workflowInstanceRepo := repository.NewWorkflowInstanceRepo(db)
workflowTaskRepo := repository.NewWorkflowTaskRepo(db)
workflowTriggerRepo := repository.NewWorkflowflowTriggerRepo(db)
```

3. 在 handler 创建块（第 29-37 行区域）新增：

```go
licenseMgr := license.NewCommunityManager()

workflowEngine := handler.NewWorkflowEngine(db, workflowDefRepo, workflowInstanceRepo, workflowTaskRepo, userRepo, licenseMgr)

workflowH := handler.NewWorkflowHandler(db, workflowDefRepo, workflowInstanceRepo, workflowTaskRepo, workflowTriggerRepo, userRepo, workflowEngine, licenseMgr)
licenseH := handler.NewLicenseHandler(licenseMgr)
```

4. 修改 `dataH` 创建调用（第 31 行）：

```go
dataH := handler.NewDataHandler(db, collectionRepo, workflowTriggerRepo, workflowEngine)
```

5. 在 `router.Setup` 调用（第 39-49 行）中新增字段：

```go
r := router.Setup(&router.Handlers{
    Collection: collectionH,
    Field:      fieldH,
    Data:       dataH,
    Auth:       authH,
    User:       userH,
    Role:       roleH,
    Org:        orgH,
    Page:       pageH,
    Menu:       menuH,
    Workflow:   workflowH,
    License:    licenseH,
}, cfg, userRepo)
```

### Step 9 — Frontend Dependencies

**依赖**：无。**被依赖**：Step 11。

在 `frontend/package.json` 的 `dependencies` 中新增：
```json
"@logicflow/core": "^2.0.0",
"@logicflow/extension": "^2.0.0"
```

执行 `npm install`（在 frontend/ 目录下）。

### Step 10 — Frontend API Layer

**依赖**：无。**被依赖**：Step 11, 12, 13。

在 `frontend/src/api/index.ts` 末尾追加（遵循现有 axios 模式：`api.get/post/put/delete` + `.then(r => r.data)`）：

```typescript
// ==================== 流程定义 ====================
export function listWorkflows(params?: Record<string, any>) {
  return api.get('/workflows', { params }).then(r => r.data)
}
export function createWorkflow(data: { name: string; slug: string; description?: string }) {
  return api.post('/workflows', data).then(r => r.data)
}
export function getWorkflow(id: number) {
  return api.get(`/workflows/${id}`).then(r => r.data)
}
export function updateWorkflow(id: number, data: Record<string, any>) {
  return api.put(`/workflows/${id}`, data).then(r => r.data)
}
export function deleteWorkflow(id: number) {
  return api.delete(`/workflows/${id}`)
}
export function getWorkflowDefinition(id: number) {
  return api.get(`/workflows/${id}/definition`).then(r => r.data)
}
export function saveWorkflowDefinition(id: number, definition: string) {
  return api.put(`/workflows/${id}/definition`, { definition }).then(r => r.data)
}
export function publishWorkflow(id: number) {
  return api.post(`/workflows/${id}/publish`).then(r => r.data)
}

// ==================== 流程触发器 ====================
export function listTriggers(workflowId: number) {
  return api.get(`/workflows/${workflowId}/triggers`).then(r => r.data)
}
export function createTrigger(workflowId: number, data: { trigger_type: string; collection_slug?: string }) {
  return api.post(`/workflows/${workflowId}/triggers`, data).then(r => r.data)
}
export function deleteTrigger(workflowId: number, triggerId: number) {
  return api.delete(`/workflows/${workflowId}/triggers/${triggerId}`)
}

// ==================== 流程实例 ====================
export function startWorkflowInstance(workflowId: number, data: { business_key?: string; business_data?: Record<string, any> }) {
  return api.post(`/workflows/${workflowId}/instances`, data).then(r => r.data)
}
export function listWorkflowInstances(params?: Record<string, any>) {
  return api.get('/workflow-instances', { params }).then(r => r.data)
}
export function getWorkflowInstance(id: number) {
  return api.get(`/workflow-instances/${id}`).then(r => r.data)
}
export function cancelWorkflowInstance(id: number) {
  return api.post(`/workflow-instances/${id}/cancel`).then(r => r.data)
}

// ==================== 流程任务 ====================
export function listMyTasks(params?: Record<string, any>) {
  return api.get('/workflow-tasks', { params }).then(r => r.data)
}
export function getTask(id: number) {
  return api.get(`/workflow-tasks/${id}`).then(r => r.data)
}
export function approveTask(id: number, data: { comment?: string; form_data?: Record<string, any> }) {
  return api.post(`/workflow-tasks/${id}/approve`, data).then(r => r.data)
}
export function rejectTask(id: number, data: { comment?: string; form_data?: Record<string, any> }) {
  return api.post(`/workflow-tasks/${id}/reject`, data).then(r => r.data)
}

// ==================== 授权管理 ====================
export function getLicenseStatus() {
  return api.get('/license/status').then(r => r.data)
}
export function activateLicense(key: string) {
  return api.post('/license/activate', { key }).then(r => r.data)
}
```

### Step 11 — Frontend Flow Designer

**依赖**：Step 9, 10。**被依赖**：Step 13。

**新建 `frontend/src/pages/WorkflowList.vue`** — 流程定义列表页：
- `<script setup lang="ts">`，Composition API
- ElTable 展示流程列表（name, slug, status, version, created_at）
- 操作列：设计（跳转 `/workflows/:id/designer`）/ 发布 / 删除
- 顶部「新建流程」按钮 → ElDialog 表单（name, slug, description），调用 `createWorkflow`
- 删除前 `ElMessageBox.confirm`
- 页面结构参考 `CollectionManagement.vue`（`<el-card>` 包裹，`<el-table>` + `<el-dialog>` 模式）

**新建 `frontend/src/pages/WorkflowDesigner.vue`** — 可视化流程设计器（核心前端页面）：

**布局结构**（三栏，使用 flex 布局）：
```
顶栏：流程名称 | 保存草稿 | 发布 | 返回
左栏(200px)：节点面板    中栏(flex-1)：LogicFlow 画布    右栏(300px)：属性面板
```

**LogicFlow 初始化**：
```typescript
import LogicFlow from '@logicflow/core'
import '@logicflow/core/dist/index.css'
import { MiniMap, Control } from '@logicflow/extension'
import '@logicflow/extension/lib/style/index.css'

// 在 onMounted 中初始化
const lf = new LogicFlow({
  container: canvasRef.value,
  grid: { size: 10, type: 'dot', visible: true },
  plugins: [MiniMap, Control],
})
```

**自定义节点注册** — 5 种节点类型，使用 LogicFlow 的 `register` API。基类从 `@logicflow/core` 导入：`RectNode`, `RectNodeModel`, `CircleNode`, `CircleNodeModel`, `DiamondNode`, `DiamondNodeModel`。

```typescript
// wf-start — 圆形/绿色
lf.register({
  type: 'wf-start',
  view: CircleNode,
  model: class extends CircleNodeModel {
    initNodeData(data) { super.initNodeData(data); this.r = 30; }
    getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#67c23a'; s.stroke = '#67c23a'; return s; }
  }
})

// wf-approval — 矩形/蓝色
lf.register({
  type: 'wf-approval',
  view: RectNode,
  model: class extends RectNodeModel {
    initNodeData(data) { super.initNodeData(data); this.width = 140; this.height = 60; this.radius = 8; }
    getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#409eff'; s.stroke = '#409eff'; return s; }
  }
})

// wf-condition — 菱形/橙色
lf.register({
  type: 'wf-condition',
  view: DiamondNode,
  model: class extends DiamondNodeModel {
    initNodeData(data) { super.initNodeData(data); this.width = 140; this.height = 80; }
    getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#e6a23c'; s.stroke = '#e6a23c'; return s; }
  }
})

// wf-notify — 矩形/紫色
lf.register({
  type: 'wf-notify',
  view: RectNode,
  model: class extends RectNodeModel {
    initNodeData(data) { super.initNodeData(data); this.width = 140; this.height = 60; this.radius = 8; }
    getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#a855f7'; s.stroke = '#a855f7'; return s; }
  }
})

// wf-end — 圆形/红色
lf.register({
  type: 'wf-end',
  view: CircleNode,
  model: class extends CircleNodeModel {
    initNodeData(data) { super.initNodeData(data); this.r = 30; }
    getNodeStyle() { const s = super.getNodeStyle(); s.fill = '#f56c6c'; s.stroke = '#f56c6c'; return s; }
  }
})
```

**节点面板**（左栏）— 列出 5 种节点，使用 HTML5 drag API 拖拽到画布：
```typescript
const nodeTypes = [
  { type: 'wf-start', label: '开始', icon: '◉' },
  { type: 'wf-approval', label: '审批', icon: '▭' },
  { type: 'wf-condition', label: '条件', icon: '◇' },
  { type: 'wf-notify', label: '通知', icon: '▭' },
  { type: 'wf-end', label: '结束', icon: '◉' },
]
// dragstart 时存储 type，drop 时 lf.addNode({ type, x, y })
```

**属性面板**（右栏）— 监听 `lf.on('node:click', ({ data }) => { selectedNode.value = data })`：
- 通用：节点名称（ElInput，更新 `node.text`）
- `wf-start`：表单字段定义（ElTable 行编辑：name/label/type/required，存储在 `node.properties.formFields`）
- `wf-approval`：审批人列表（ElSelect multiple，从 `listUsers()` 加载，value 为 user.id，存储在 `node.properties.assignee_ids` 数组）、审批策略（ElRadioGroup: "any"=任一审批 / "all"=会签，默认 "any"，存储在 `node.properties.approval_policy`）。单人审批时数组只有一个元素——引擎自动兼容。如果 `assignee_ids` 为空则尝试读取 `assignee_id`（向后兼容旧定义）。
- `wf-condition`：无需在节点上配置——条件在出边上配置（见下）
- `wf-notify`：通知消息模板（ElInput textarea），存储在 `node.properties.message`
- `wf-end`：无额外属性

**边条件配置** — 监听 `lf.on('edge:click', ({ data }) => { selectedEdge.value = data })`：
- 当选中的 source 节点是 `wf-condition` 时，显示条件编辑面板：
  - field（ElInput）、operator（ElSelect: eq/neq/gt/gte/lt/lte/contains）、value（ElInput）
  - 保存到 `edge.properties.condition = { field, operator, value }`

**保存与加载**：
- 加载（`onMounted` 中）：`getWorkflowDefinition(route.params.id)` → `JSON.parse()` → `lf.render(graphData)`
- 保存（顶栏按钮）：`JSON.stringify(lf.getGraphData())` → `saveWorkflowDefinition(id, json)` → `ElMessage.success`

**发布前校验**（前端，在调用 `publishWorkflow` 前）：
- 解析 graphData，检查有且仅有一个 `wf-start` 节点
- 至少一个 `wf-end` 节点
- 所有非 end 节点都有出边
- 不通过则 `ElMessage.warning` 阻止发布

**路由参数**：`route.params.id`（从路由 `/workflows/:id/designer` 获取），用 `Number()` 转为 number。

### Step 12 — Frontend Task & Instance Pages

**依赖**：Step 10。**被依赖**：Step 13。

**新建 `frontend/src/pages/WorkflowTasks.vue`** — 我的待办任务：
- `<script setup lang="ts">`，Composition API
- ElTable 展示待办任务（node_name, instance_name, assignee_name, created_at）
- 操作列：「审批」按钮 → 打开审批对话框
- 审批对话框：
  - 显示业务数据（`JSON.parse(instance.business_data)` 渲染为 key-value 列表）
  - 审批意见 ElInput textarea
  - 「通过」按钮 → `approveTask(id, { comment })` → 刷新列表
  - 「驳回」按钮 → `rejectTask(id, { comment })` → 刷新列表
- 页面结构参考 `UserList.vue` 的列表 + 对话框模式

**新建 `frontend/src/pages/WorkflowInstances.vue`** — 流程实例列表：
- ElTable 展示实例列表（definition_name, initiator_name, status, created_at）
- 状态用 ElTag 颜色区分：running=primary, completed=success, cancelled=info, rejected=danger
- 筛选：ElSelect 按流程定义 / 状态过滤
- 操作列：查看详情（跳转 `/workflow-instances/:id`）/ 取消（ElMessageBox.confirm → `cancelWorkflowInstance`）

**新建 `frontend/src/pages/WorkflowInstanceDetail.vue`** — 流程实例详情：
- 顶部：实例信息卡片（流程名、发起人、状态、创建时间）
- 中部：LogicFlow 只读渲染（`new LogicFlow({ container, editable: false })` + `lf.render(graphData)`），高亮已完成节点（遍历 tasks，将已完成的 node_id 对应节点设置 `properties._status` 样式）
- 底部：ElTimeline 展示任务历史（每个 task 一项：node_name + 审批人 + 状态 + 意见 + 时间）

### Step 13 — Frontend Routing & Menu

**依赖**：Step 11, 12。**被依赖**：无。

**路由** — 在 `frontend/src/router/index.ts` 的 routes 数组中（第 16 行 not-found 路由之前）新增：

```typescript
{ path: '/workflows', name: 'workflow-list', component: () => import('../pages/WorkflowList.vue'), meta: { requiresAuth: true } },
{ path: '/workflows/:id/designer', name: 'workflow-designer', component: () => import('../pages/WorkflowDesigner.vue'), meta: { requiresAuth: true } },
{ path: '/workflow-tasks', name: 'workflow-tasks', component: () => import('../pages/WorkflowTasks.vue'), meta: { requiresAuth: true } },
{ path: '/workflow-instances', name: 'workflow-instances', component: () => import('../pages/WorkflowInstances.vue'), meta: { requiresAuth: true } },
{ path: '/workflow-instances/:id', name: 'workflow-instance-detail', component: () => import('../pages/WorkflowInstanceDetail.vue'), meta: { requiresAuth: true } },
```

**菜单** — 在 `frontend/src/layouts/MainLayout.vue` 的 `devMenuItems` 数组（第 21-25 行）中新增（在 `应用开发` 之后、`菜单管理` 之前）：

```typescript
{ path: '/workflows', icon: Share, title: '流程管理' },
{ path: '/workflow-tasks', icon: Bell, title: '我的待办' },
```

在 import（第 5 行）中添加 `Share, Bell` 到 `@element-plus/icons-vue` 的导入列表。

在 `pageTitleMap`（第 102-109 行）中新增：
```typescript
'/workflows': '流程管理',
'/workflow-tasks': '我的待办',
'/workflow-instances': '流程实例',
```

### Step 14 — License Middleware Application

**依赖**：Step 2, 6, 8。

当前阶段所有基础流程功能在社区版中开放（`FeatureWorkflow` 在 communityFeatures 中），不挂额外 gate。License 状态 API 已在 Step 2 中注册路由，前端可通过 `getLicenseStatus()` 查询。

未来添加高级节点（script/timer/subprocess）时，在路由注册中追加 FeatureGate：

```go
// 未来扩展示例（当前不实现）：
// workflows.POST("/:wid/instances",
//   middleware.FeatureGate(licenseMgr, license.FeatureWorkflowScript),
//   h.Workflow.StartInstance)
```

当前 Step 14 无代码变更——仅为 License 中间件的使用预留说明，实际注册已在 Step 2 中完成。

### Step 15 — DSL Event Action Types for Workflow Integration

**依赖**：Step 6（workflow API routes 已注册）。**被依赖**：Step 16, 17, 18, 19。

在 DSL 事件系统中新增 3 种 EventAction type，使页面组件能通过事件总线发起流程、审批任务。这些 action type 与现有的 `reload`/`openDialog`/`emit` 等并列，由 `useEventBus` 在运行时执行。

EventAction 结构体（`internal/models/dsl.go` 第 46-50 行）无需修改——`Type` 已是 `string`，`Params` 已是 `map[string]any`。新增 action type 通过 `Params` 传递流程参数：

| Action Type | Params 字段 | 行为 |
|---|---|---|
| `startWorkflow` | `workflowId: number`（必填）、`businessKeyField: string`（可选）、`businessDataFields: string[]`（可选） | 调用 `POST /workflows/:workflowId/instances` |
| `approveTask` | `taskIdField: string`（可选，默认 `taskId`）、`commentField: string`（可选，默认 `comment`） | 调用 `POST /workflow-tasks/:taskId/approve` |
| `rejectTask` | `taskIdField: string`（可选，默认 `taskId`）、`commentField: string`（可选，默认 `comment`） | 调用 `POST /workflow-tasks/:taskId/reject` |

`startWorkflow` businessData 构造规则：`businessDataFields` 指定字段名列表时，从 payload 中提取这些字段构造 businessData；为空时将整个 payload 作为 businessData。`businessKeyField` 指定从 payload 中取哪个字段作为 `business_key`，不指定则为空字符串。

**后端 — `internal/handler/dsl_validator.go`** — 在 `validActionTypes` map（第 27-35 行）新增 3 个条目：

```go
"startWorkflow": true,
"approveTask":    true,
"rejectTask":     true,
```

`validateEvents`（第 198-223 行）当前只校验 `action.Type` 在白名单中且 `action.Target` 引用的组件存在。新增 action type 不需要 target 组件，`action.Target` 为空时不校验，现有逻辑已满足。

### Step 16 — Frontend Event Bus Workflow Actions

**依赖**：Step 10, 15。**被依赖**：Step 17, 18, 20。

在 `frontend/src/composables/useEventBus.ts` 的 `executeAction` 函数（第 61-109 行）的 switch 中新增 3 个 case，放在 `case 'emit'`（第 100-105 行）之后、`default` 之前：

```typescript
case 'startWorkflow': {
  const workflowId = action.params?.workflowId
  if (workflowId) {
    const businessKeyField = action.params?.businessKeyField as string | undefined
    const businessDataFields = action.params?.businessDataFields as string[] | undefined
    const businessKey = businessKeyField ? (payload?.[businessKeyField] ?? '') : ''
    const businessData: Record<string, any> = {}
    if (businessDataFields && Array.isArray(businessDataFields)) {
      for (const f of businessDataFields) { businessData[f] = payload?.[f] ?? null }
    } else if (payload && typeof payload === 'object') {
      Object.assign(businessData, payload)
    }
    import('../api').then(({ startWorkflowInstance }) => {
      startWorkflowInstance(Number(workflowId), { business_key: businessKey, business_data: businessData })
        .catch(e => console.error('[EventBus] 启动流程失败:', e))
    })
  }
  break
}
case 'approveTask': {
  const taskIdField = (action.params?.taskIdField as string) || 'taskId'
  const commentField = (action.params?.commentField as string) || 'comment'
  const taskId = payload?.[taskIdField]
  if (taskId) {
    import('../api').then(({ approveTask }) => {
      approveTask(Number(taskId), { comment: payload?.[commentField] ?? '' })
        .catch(e => console.error('[EventBus] 审批通过失败:', e))
    })
  }
  break
}
case 'rejectTask': {
  const taskIdField = (action.params?.taskIdField as string) || 'taskId'
  const commentField = (action.params?.commentField as string) || 'comment'
  const taskId = payload?.[taskIdField]
  if (taskId) {
    import('../api').then(({ rejectTask }) => {
      rejectTask(Number(taskId), { comment: payload?.[commentField] ?? '' })
        .catch(e => console.error('[EventBus] 驳回失败:', e))
    })
  }
  break
}
```

使用动态 `import('../api')` 而非顶层 import，因为 `useEventBus` 当前不依赖 api 模块（避免循环依赖）。

### Step 17 — Page Builder Event Editor: Workflow Action Config

**依赖**：Step 16。**被依赖**：Step 19。

修改 `frontend/src/pages/PageBuilder.vue`，使事件编辑器支持配置流程相关的事件动作。

**1. `actionTypeLabels` map（第 362-370 行）新增 3 个条目**：

```typescript
startWorkflow: 'startWorkflow - 启动流程',
approveTask: 'approveTask - 审批通过',
rejectTask: 'rejectTask - 驳回任务',
```

**2. `componentActionMap`（第 373-380 行）新增流程 action 到 button 和 form**：

```typescript
form: ['reload', 'refresh', 'setProp', 'startWorkflow'],
button: ['setProp', 'toggle', 'startWorkflow', 'approveTask', 'rejectTask'],
```

**3. eventForm 类型扩展** — actions 数组项从 `{ type: string; target: string }` 扩展为 `{ type: string; target: string; params: Record<string, any> }`。修改 3 个函数：

- `startAddEvent`（第 342-345 行）：`actions: [] as { type: string; target: string; params: Record<string, any> }[]`
- `startEditEvent`（第 347-355 行）：actions map 中保留 params：`evt.actions?.map((a: any) => ({ type: a.type, target: a.target || '', params: a.params || {} })) || []`
- `addAction`（第 357-359 行）：`eventForm.value.actions.push({ type: 'reload', target: '', params: {} })`
- `saveEvent`（第 398-412 行）：将 params 一并保存：
  ```typescript
  actions: eventForm.value.actions.filter(a => a.type).map(a => ({
    type: a.type,
    ...(a.target ? { target: a.target } : {}),
    ...(Object.keys(a.params || {}).length > 0 ? { params: a.params } : {}),
  })),
  ```

**4. 事件编辑器 template（第 578-610 行）新增流程参数配置面板** — 在 action row 下方追加参数编辑区域，仅当 `action.type` 为流程相关时显示：

- `startWorkflow`：ElSelect 选择已发布的流程（绑定 `action.params.workflowId`），ElInput 配置 `businessKeyField`（可选），ElInput 配置 `businessDataFieldsStr`（逗号分隔，通过 `@input` 解析为数组存入 `action.params.businessDataFields`）
- `approveTask` / `rejectTask`：ElInput 配置 `taskIdField`（默认 taskId），ElInput 配置 `commentField`（默认 comment）
- target 选择框上加 `v-if="!['startWorkflow', 'approveTask', 'rejectTask'].includes(action.type)"` 隐藏

在 `<script setup>` 中新增：

```typescript
import { listWorkflows } from '../api'

const publishedWorkflows = ref<any[]>([])
async function loadPublishedWorkflows() {
  try {
    const resp = await listWorkflows()
    publishedWorkflows.value = (resp.data || []).filter((wf: any) => wf.status === 'published')
  } catch { publishedWorkflows.value = [] }
}
function parseBusinessDataFields(action: any) {
  const str = action.params.businessDataFieldsStr || ''
  action.params.businessDataFields = str.split(',').map((s: string) => s.trim()).filter(Boolean)
}
```

在 `onMounted(fetchData)` 中同时调用 `loadPublishedWorkflows()`。

### Step 18 — New DSL Component: WorkflowApproveWidget

**依赖**：Step 10, 16。**被依赖**：Step 19。

新增 DSL 组件类型 `workflow-approve`，在页面上展示当前用户待办任务列表并提供审批/驳回操作。

**新建 `frontend/src/components/widgets/WorkflowApproveWidget.vue`** — 运行时组件：

`<script setup lang="ts">`，props 为 `{ config: Record<string, any>; preview?: boolean }`，emit `trigger`。

核心逻辑：
- `loadTasks()` — 调用 `listMyTasks()`，赋值到 `tasks` ref
- `openApprove(task)` — 设置 `currentTask`，调用 `getWorkflowInstance(task.instance_id)` 获取 `business_data`，`JSON.parse` 后展示在对话框
- `handleApprove()` — 调用 `approveTask(currentTask.value.id, { comment: approveComment.value })`，成功后 `loadTasks()` + `emit('trigger', 'workflow_task_completed')`
- `handleReject()` — `ElMessageBox.confirm` 确认后调用 `rejectTask(currentTask.value.id, { comment: approveComment.value })`，成功后 `loadTasks()` + emit trigger
- `onMounted(loadTasks)`
- `defineExpose({ reload: loadTasks })` — 供事件总线 reload action 调用
- title 从 `props.config.title ?? '待办任务'` 读取

Template：ElTable 展示任务列表（node_name, instance_name, created_at），操作列「审批」按钮 → ElDialog 审批对话框（business_data key-value 列表 + 审批意见 ElInput textarea + 通过/驳回按钮）。

**新建 `frontend/src/components/widgets/WorkflowApproveWidgetEditor.vue`** — 编辑器：
- 标题配置（ElInput，绑定 `config.title`，默认「待办任务」）
- emit `update:config` 遵循其他 editor 模式（参考 `ButtonWidgetEditor.vue`）

**注册到组件注册表** — 修改 `frontend/src/components/registry.ts`：

1. import 块（第 1-13 行）新增：
```typescript
import WorkflowApproveWidget from './widgets/WorkflowApproveWidget.vue'
import WorkflowApproveWidgetEditor from './widgets/WorkflowApproveWidgetEditor.vue'
```

2. `componentRegistry`（第 32-142 行）中在 `dialog` 条目之后新增：
```typescript
'workflow-approve': {
  type: 'workflow-approve',
  name: '流程审批',
  icon: 'Checked',
  description: '展示当前用户待办任务，支持审批和驳回操作',
  defaultProps: { title: '待办任务' },
  defaultGrid: { w: 12, h: 10 },
  widget: markRaw(WorkflowApproveWidget),
  editor: markRaw(WorkflowApproveWidgetEditor),
},
```

3. `frontend/src/components/widgets/index.ts` 末尾新增：
```typescript
export { default as WorkflowApproveWidget } from './WorkflowApproveWidget.vue'
export { default as WorkflowApproveWidgetEditor } from './WorkflowApproveWidgetEditor.vue'
```

**后端 DSL 验证器** — `internal/handler/dsl_validator.go` 的 `validComponentTypes` map（第 12-19 行）新增：

```go
"workflow-approve": true,
```

`workflow-approve` 不绑定 collection，不需要特殊 props 验证——现有 `validateComponent` 对未匹配 type 跳过 props 校验。

### Step 19 — ComponentRenderer & AppPage Trigger Payload Support

**依赖**：Step 16, 17, 18。**被依赖**：Step 20。

现有 `ComponentRenderer.vue` 的 trigger 事件只传递 eventName，不传 payload。表单提交后启动流程需要将表单数据作为 payload 传到事件总线。修改 3 个文件以支持 trigger payload：

**1. `frontend/src/components/ComponentRenderer.vue`** — emit 签名扩展：

第 11-13 行修改为：
```typescript
const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()
```

第 22-24 行修改为：
```typescript
function onWidgetTrigger(eventName: string, payload?: any) {
  emit('trigger', eventName, payload)
}
```

**2. `frontend/src/pages/AppPage.vue`** — `onCompTrigger` 接收 payload：

第 110-112 行修改为：
```typescript
function onCompTrigger(eventName: string, payload?: any) {
  eventBus.emit(eventName, payload)
}
```

**3. `frontend/src/components/widgets/ButtonWidget.vue`** — handleClick 支持 payload：

第 5-8 行修改为：
```typescript
const emit = defineEmits<{
  click: []
  trigger: [eventName: string, payload?: any]
}>()
```

第 17-26 行修改为：
```typescript
function handleClick() {
  emit('click')
  const action = props.config.action
  if (action?.event) {
    emit('trigger', action.event, props.config.actionPayload || null)
  } else if (action?.type === 'reload' || action?.type === 'refresh') {
    emit('trigger', '_component_reload')
  }
}
```

`useEventBus.ts` 的 `emit`（第 48-58 行）和 `executeAction`（第 61-109 行）已支持 `payload?: any` 参数，无需修改。

### Step 20 — Form Widget: Start Workflow on Submit

**依赖**：Step 16, 19。**被依赖**：无。

修改 `frontend/src/components/widgets/FormWidget.vue`，使表单提交成功后触发事件并携带表单数据作为 payload，供 `startWorkflow` action 使用。

**1. 新增 emit 定义** — 在 `<script setup>` 开头（第 1-5 行之后）新增：

```typescript
const emit = defineEmits<{
  trigger: [eventName: string, payload?: any]
}>()
```

**2. 修改 `handleSubmit`**（第 31-43 行）— 提交成功后 emit trigger + payload：

```typescript
async function handleSubmit() {
  if (!collectionSlug.value || props.preview) return
  loading.value = true
  try {
    if (editingId.value) {
      await updateData(collectionSlug.value, editingId.value, formData.value)
    } else {
      await createData(collectionSlug.value, formData.value)
    }
    const submittedData = { ...formData.value }
    formData.value = {}
    emit('trigger', 'form_submit_success', submittedData)
  } catch { /* ignore */ }
  finally { loading.value = false }
}
```

payload 是提交的表单数据（`formData.value` 的副本）。在 DSL 中，用户定义事件 `form_submit_success`，action 为 `startWorkflow`，params 中设置 `workflowId` 和 `businessDataFields`（如 `["reason", "days"]`），事件总线从 payload 中提取这些字段构造 businessData 启动流程。

**3. 检查 `ComponentRenderer` 的 `@trigger` 监听** — 已在第 40 行通过 `@trigger="onWidgetTrigger"` 监听，FormWidget 的 `emit('trigger', ...)` 自动转发到 AppPage 的事件总线。无需额外修改。

### Step 21 — PageDSL Extension for Page-Level Workflow Binding

**依赖**：Step 6（workflow API + models 已就绪）。**被依赖**：Step 22, 23。

当前计划支持两种流程与页面结合的方式：事件动作触发（Step 17）和审批组件展示（Step 18）。但缺少**页面级别直接绑定流程**——用户在 PageBuilder 中直接为页面关联一个流程定义，不需要手动配置事件。这覆盖「这个页面绑定的流程是哪个」的直接配置需求。

**后端 — `internal/models/dsl.go`** — `PageDSL` struct（第 5-11 行）新增 `Workflow` 字段：

```go
type PageDSL struct {
    Version    int             `json:"version"`
    Layout     LayoutConfig    `json:"layout"`
    Components []Component      `json:"components"`
    Events     []Event          `json:"events,omitempty"`
    Triggers   []any            `json:"triggers,omitempty"`   // 已废弃
    Workflow   *PageWorkflow    `json:"workflow,omitempty"`   // NEW: 页面级流程绑定
}

// PageWorkflow 页面级流程绑定配置。
type PageWorkflow struct {
    DefinitionID       uint   `json:"definitionId"`           // 绑定的已发布流程定义 ID
    AutoStart          bool   `json:"autoStart"`              // 是否在页面加载时自动启动
    StartEventName     string `json:"startEventName"`         // 触发启动的事件名（如 "form_submit_success"），为空则不通过事件触发
    BusinessKeyField   string `json:"businessKeyField"`       // 从 payload 中取业务键的字段名
    BusinessDataFields string `json:"businessDataFields"`     // 从 payload 中取业务数据的字段名，逗号分隔
}
```

**后端 — `internal/handler/dsl_validator.go`** — 在 `validateDSL` 函数（第 37-59 行）末尾、`return nil` 之前新增流程绑定校验：

```go
if dsl.Workflow != nil && dsl.Workflow.DefinitionID > 0 {
    var count int64
    err := db.QueryRow("SELECT COUNT(*) FROM workflow_definitions WHERE id = ? AND status = 'published'", dsl.Workflow.DefinitionID).Scan(&count)
    if err != nil {
        return fmt.Errorf("校验流程绑定失败: %w", err)
    }
    if count == 0 {
        return fmt.Errorf("绑定的流程定义 %d 不存在或未发布", dsl.Workflow.DefinitionID)
    }
}
```

校验规则：`DefinitionID` > 0 时必须在 `workflow_definitions` 表中存在且 `status='published'`。`DefinitionID` 为 0 或 `Workflow` 为 nil 时跳过校验（页面不绑定流程）。

### Step 22 — Page Builder: Workflow Tab in Right Panel

**依赖**：Step 21。**被依赖**：Step 23。

在 PageBuilder 右栏面板新增「流程」标签页，与现有的「组件」「属性」「事件」并列，使编辑应用时可直接设置该页面的流程绑定。

**1. `rightPanelTab` 类型扩展**（第 315 行）：
```typescript
const rightPanelTab = ref<'components' | 'props' | 'events' | 'workflow'>('props')
```

**2. Tab 按钮新增**（第 517-521 行 template）— 在「事件」tab 按钮之后追加：
```html
<div class="panel-tab" :class="{ active: rightPanelTab === 'workflow' }" @click="rightPanelTab = 'workflow'">流程</div>
```

**3. 流程面板内容** — 在「事件管理」template（第 553-615 行）之后、「组件管理」template 之前新增 `<template v-if="rightPanelTab === 'workflow'">`：

```html
<template v-if="rightPanelTab === 'workflow'">
  <div class="panel-title">流程绑定</div>

  <!-- 已绑定的流程 -->
  <div v-if="pageWorkflow.definitionId" class="workflow-binding-info">
    <el-tag type="success" size="small">已绑定</el-tag>
    <span class="binding-name">{{ getWorkflowName(pageWorkflow.definitionId) }}</span>
    <el-button size="small" link type="danger" @click="unbindWorkflow">解除绑定</el-button>
  </div>

  <div v-else class="workflow-binding-empty">
    <p class="no-selection">该页面未绑定流程</p>
  </div>

  <div class="editor-divider" />
  <div class="editor-label">选择流程</div>
  <el-select v-model="pageWorkflow.definitionId" size="small" style="width:100%" placeholder="选择已发布的流程" clearable @change="onWorkflowBindChange">
    <el-option v-for="wf in publishedWorkflows" :key="wf.id" :label="wf.name" :value="wf.id" />
  </el-select>

  <!-- 绑定配置（选中流程后显示） -->
  <template v-if="pageWorkflow.definitionId">
    <div class="editor-section" style="margin-top:12px">
      <div class="editor-label">触发启动的事件名</div>
      <el-select v-model="pageWorkflow.startEventName" size="small" style="width:100%" clearable placeholder="选择事件或留空">
        <el-option v-for="evt in dsl.events || []" :key="evt.name" :label="evt.label || evt.name" :value="evt.name" />
      </el-select>
      <div class="editor-hint">当该事件触发时自动启动流程。通常选择表单提交事件。</div>
    </div>
    <div class="editor-section">
      <div class="editor-label">业务键字段名（可选）</div>
      <el-input v-model="pageWorkflow.businessKeyField" size="small" placeholder="如：id" />
    </div>
    <div class="editor-section">
      <div class="editor-label">业务数据字段名（逗号分隔）</div>
      <el-input v-model="pageWorkflow.businessDataFields" size="small" placeholder="如：reason, days" />
    </div>
    <div class="editor-section">
      <el-checkbox v-model="pageWorkflow.autoStart">页面加载时自动启动流程</el-checkbox>
      <div class="editor-hint">勾选后用户打开页面即自动启动流程实例，通常用于不需要表单提交的场景。</div>
    </div>
  </template>
</template>
```

**4. `<script setup>` 新增**：

```typescript
// 页面级流程绑定
const pageWorkflow = ref({
  definitionId: 0,
  autoStart: false,
  startEventName: '',
  businessKeyField: '',
  businessDataFields: '',
})

// 从 DSL 加载流程绑定
function loadPageWorkflow() {
  if (dsl.value?.workflow) {
    pageWorkflow.value = { ...dsl.value.workflow }
  } else {
    pageWorkflow.value = { definitionId: 0, autoStart: false, startEventName: '', businessKeyField: '', businessDataFields: '' }
  }
}

// 流程绑定变更 → 保存到 DSL
function onWorkflowBindChange() {
  if (pageWorkflow.value.definitionId > 0) {
    dsl.value.workflow = { ...pageWorkflow.value }
  } else {
    delete dsl.value.workflow
  }
  autoSave()
}

function unbindWorkflow() {
  pageWorkflow.value = { definitionId: 0, autoStart: false, startEventName: '', businessKeyField: '', businessDataFields: '' }
  delete dsl.value.workflow
  autoSave()
}

function getWorkflowName(id: number): string {
  const wf = publishedWorkflows.value.find(w => w.id === id)
  return wf?.name || `流程 #${id}`
}
```

在 `fetchData`（第 89-101 行）中加载 DSL 后调用 `loadPageWorkflow()`：
```typescript
dsl.value = draftResp.data
if (!dsl.value.components) dsl.value.components = []
if (!dsl.value.events) dsl.value.events = []
if (!dsl.value.layout) dsl.value.layout = { ...DEFAULT_LAYOUT }
loadPageWorkflow()  // NEW
```

### Step 23 — AppPage Runtime: Page-Level Workflow Auto-Start

**依赖**：Step 16, 21, 22。**被依赖**：无。

在 `frontend/src/pages/AppPage.vue` 的 `fetchPage` 函数（第 80-92 行）中，加载 DSL 后检查页面级流程绑定并处理两种触发方式：自动启动和事件触发启动。

**1. 自动启动**（`autoStart == true`）：

```typescript
// 页面级流程绑定：自动启动
if (dsl.value?.workflow?.autoStart && dsl.value?.workflow?.definitionId > 0) {
  try {
    const { startWorkflowInstance } = await import('../api')
    await startWorkflowInstance(dsl.value.workflow.definitionId, {
      business_key: '',
      business_data: {},
    })
  } catch (e) {
    console.error('[AppPage] 页面级流程自动启动失败:', e)
  }
}
```

**2. 事件触发启动**（`startEventName` 非空）— 如果该事件不存在于 `dsl.events` 中，则自动注册一个隐式事件：

```typescript
// 页面级流程绑定：事件触发启动（事件未在 events 中手动定义时自动注册）
if (dsl.value?.workflow?.startEventName && dsl.value?.workflow?.definitionId > 0) {
  const evtName = dsl.value.workflow.startEventName
  const existing = (dsl.value.events || []).find((e: any) => e.name === evtName)
  if (!existing) {
    // 自动注入隐式事件
    const implicitEvent = {
      name: evtName,
      label: '页面流程启动',
      actions: [{
        type: 'startWorkflow',
        params: {
          workflowId: dsl.value.workflow.definitionId,
          businessKeyField: dsl.value.workflow.businessKeyField || undefined,
          businessDataFields: dsl.value.workflow.businessDataFields
            ? dsl.value.workflow.businessDataFields.split(',').map((s: string) => s.trim()).filter(Boolean)
            : undefined,
        },
      }],
    }
    dsl.value.events = [...(dsl.value.events || []), implicitEvent]
  }
}
```

这段逻辑放在 `eventBus.registerEvents(dsl.value?.events || [])` **之前**。修改后的 `fetchPage` 流程：
1. `page.value = resp.data; dsl.value = resp.data.dsl || null`
2. 检查 `dsl.workflow.startEventName` → 如果事件不存在则注入隐式事件
3. `eventBus.registerEvents(dsl.value?.events || [])` — 注册包含隐式事件的所有事件
4. 检查 `dsl.workflow.autoStart` → 自动启动流程
5. `executeBindings` — 数据绑定

**边界处理**：
- `dsl.workflow` 为 null 或 undefined → 跳过所有流程逻辑
- `definitionId` 为 0 → 跳过
- `startEventName` 指定的事件已存在 → 不注入隐式事件，用户自定义的事件优先
- `autoStart` 和 `startEventName` 同时配置 → 两者都执行（自动启动一次 + 事件触发时再启动）
- 流程启动 API 调用失败 → `console.error` 记录，不阻塞页面渲染

## Critical Files & Anchors

1. **`internal/models/dsl.go`** — `PageDSL` struct（第 5-11 行）：新增 `Workflow *PageWorkflow` 字段 + `PageWorkflow` struct 定义
2. **`internal/handler/dsl_validator.go`** — `validActionTypes`（第 27-35 行）+ `validComponentTypes`（第 12-19 行）+ `validateDSL`（第 37-59 行）：新增 3 个 action type + 1 个 component type + 流程绑定校验
3. **`internal/handler/dynamic_handler.go`** — `DataHandler` struct（第 15-18 行）+ `NewDataHandler`（第 21-26 行）+ `Create` 方法（第 69-87 行）：新增 triggerRepo/engine 字段 + 触发检查逻辑
4. **`internal/router/management_router.go`** — `registerManagementRoutes` 函数（第 10-83 行）：末尾新增 workflow + license 路由组
5. **`cmd/server/main.go`** — 第 21-49 行 repo/handler 创建 + router.Setup 调用：新增 4 个 repo、engine、2 个 handler 的接线点
6. **`frontend/src/composables/useEventBus.ts`** — `executeAction`（第 61-109 行）：新增 startWorkflow/approveTask/rejectTask case 分支
7. **`frontend/src/pages/PageBuilder.vue`** — `actionTypeLabels`（第 362-370 行）+ `componentActionMap`（第 373-380 行）+ 右栏 tab（第 315 行）+ 流程面板 template：新增流程 action 配置 + 页面级流程绑定 UI
8. **`frontend/src/pages/AppPage.vue`** — `fetchPage`（第 80-92 行）：页面级流程绑定自动启动 + 隐式事件注入
9. **`frontend/src/components/registry.ts`** — `componentRegistry`（第 32-142 行）：新增 workflow-approve 组件注册
10. **`frontend/src/components/ComponentRenderer.vue`** — emit 签名（第 11-13 行）+ `onWidgetTrigger`（第 22-24 行）：trigger 支持 payload

## Verification

### 后端验证

1. **编译通过**：
```bash
cd /media/sac01700/data/project/lite-baas && go build ./cmd/server
```

2. **迁移验证** — 启动服务后检查表创建：
```bash
sqlite3 data/lite-baas.db ".tables" | grep workflow
# 应输出：workflow_definitions workflow_instances workflow_tasks workflow_triggers
```

3. **License API 验证**：
```bash
TOKEN=$(curl -s http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' | jq -r .data.token)

# 查询授权状态
curl -s http://localhost:8080/api/v1/license/status \
  -H "Authorization: Bearer $TOKEN" | jq .
# 预期：{ "data": { "valid": true, "edition": "community", "features": ["workflow"], "max_instances": 0 } }
```

4. **流程定义 CRUD + 发布**：
```bash
# 创建流程定义
curl -s http://localhost:8080/api/v1/workflows \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"name":"请假审批","slug":"leave-approval"}' | jq .

# 保存流程图定义（start → approval → end 简单线性流程）
DEF='{"nodes":[{"id":"n1","type":"wf-start","x":100,"y":100,"text":{"value":"开始"},"properties":{}},{"id":"n2","type":"wf-approval","x":300,"y":100,"text":{"value":"主管审批"},"properties":{"assignee_type":"user","assignee_id":1}},{"id":"n3","type":"wf-end","x":500,"y":100,"text":{"value":"结束"},"properties":{}}],"edges":[{"id":"e1","type":"polyline","sourceNodeId":"n1","targetNodeId":"n2","properties":{}},{"id":"e2","type":"polyline","sourceNodeId":"n2","targetNodeId":"n3","properties":{}}]}'

curl -s -X PUT http://localhost:8080/api/v1/workflows/1/definition \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d "{\"definition\":\"$(echo $DEF | jq -c . | sed 's/\"/\\\\\"/g')\"}" | jq .

# 发布
curl -s -X POST http://localhost:8080/api/v1/workflows/1/publish \
  -H "Authorization: Bearer $TOKEN" | jq .
# 预期：status 变为 published，version 变为 2
```

5. **流程实例启动 + 审批流转**（端到端核心验证）：
```bash
# 启动实例
curl -s -X POST http://localhost:8080/api/v1/workflows/1/instances \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"business_key":"test-001","business_data":{"reason":"请假一天","days":1}}' | jq .
# 预期：创建 instance（status=running）+ 创建 task（node_id=n2, status=pending, assignee_id=1）

# 查看我的待办
curl -s http://localhost:8080/api/v1/workflow-tasks \
  -H "Authorization: Bearer $TOKEN" | jq .
# 预期：返回 1 个 pending task

# 审批通过
TASK_ID=$(curl -s http://localhost:8080/api/v1/workflow-tasks \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id')

curl -s -X POST http://localhost:8080/api/v1/workflow-tasks/$TASK_ID/approve \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"comment":"同意"}' | jq .

# 验证实例已完成
curl -s http://localhost:8080/api/v1/workflow-instances/1 \
  -H "Authorization: Bearer $TOKEN" | jq .data.status
# 预期："completed"
```

6. **条件分支验证** — 创建包含 condition 节点的流程，business_data 中设置条件字段值，验证引擎选择正确的分支。测试定义：start → condition（edges: condition1: days>3 → approval2, default → approval1）→ approval → end。传入 `{"days": 5}` 应走 approval2 分支，传入 `{"days": 1}` 应走 approval1 分支。

### 前端验证

7. **前端编译通过**：
```bash
cd /media/sac01700/data/project/lite-baas/frontend && npm run build
```

8. **流程设计器 UI 验证**：
- 启动前端 dev server：`cd frontend && npm run dev`
- 浏览器访问 `http://localhost:5173`，登录 admin/admin123
- 侧边栏「开发」分类下应出现「流程管理」和「我的待办」菜单项
- 进入「流程管理」→ 创建流程 → 进入设计器 → 从左栏拖拽节点到画布 → 连线 → 在右栏配置审批人 → 保存 → 发布
- 进入「我的待办」→ 查看到待办任务 → 审批/驳回
- 进入「流程实例」→ 查看实例详情 → 看到流程图只读渲染 + 任务历史时间线

9. **Collection 触发验证**：
- 创建一个 Collection（如 `leave_requests`）
- 创建流程定义并发布（包含 start → approval → end）
- 为流程创建 trigger（trigger_type=collection_create, collection_slug=leave_requests）
- 向 `POST /api/v1/data/leave_requests` 创建一条记录
- 检查 `GET /api/v1/workflow-instances` 应自动出现一条新实例

10. **DSL 流程组件验证**（Step 15-20 核心验证）：
- 在 PageBuilder 中创建页面，拖入 `workflow-approve` 组件 → 预览应显示当前用户的待办任务列表
- 拖入 `form` 组件绑定 Collection → 在事件管理中新增事件 `form_submit_success` → 添加 action `startWorkflow` → 选择已发布的流程 → 配置 businessDataFields（如 `reason, days`）
  - 保存并发布页面
  - 在 AppPage 运行时：填写表单 → 提交 → 检查 `GET /api/v1/workflow-instances` 应出现新实例，business_data 包含表单提交的字段
- 拖入 `button` 组件 → 配置 action.event 为 `approve_task` → 在事件管理中新增事件 `approve_task` → action 为 `approveTask`，params.taskIdField 设为某个运行时变量
  - 验证点击按钮后对应任务被审批通过

11. **DSL 发布校验验证** — 保存包含 `startWorkflow` action 的 DSL → 调用 `POST /pages/:id/publish` → 应成功（`validActionTypes` 包含 `startWorkflow`）。保存包含 `workflow-approve` 组件的 DSL → 发布 → 应成功（`validComponentTypes` 包含 `workflow-approve`）。

12. **多人审批验证（任一审批策略）** — 创建流程定义，approval 节点 `properties.assignee_ids=[1,2]`，`approval_policy="any"`。发布后启动实例：
```bash
# 启动实例，预期创建 2 条 pending task（assignee_id=1 和 assignee_id=2）
curl -s -X POST http://localhost:8080/api/v1/workflows/1/instances \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"business_data":{"reason":"测试"}}'

# 查询实例详情，验证 tasks 数组有 2 条 pending
curl -s http://localhost:8080/api/v1/workflow-instances/1 -H "Authorization: Bearer $TOKEN" | jq '.data.tasks | length'
# 预期：2

# 用户1 审批通过（取 assignee_id=1 的 task id）
TASK1_ID=$(curl -s http://localhost:8080/api/v1/workflow-tasks -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id')
curl -s -X POST http://localhost:8080/api/v1/workflow-tasks/$TASK1_ID/approve \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"comment":"同意"}'

# 验证：用户2 的 task 应自动变为 cancelled，实例应推进到下一节点
curl -s http://localhost:8080/api/v1/workflow-instances/1 -H "Authorization: Bearer $TOKEN" | jq '.data.tasks[].status'
# 预期：["approved", "cancelled"]（或按创建顺序）
```

13. **多人审批验证（会签策略）** — 创建流程定义，approval 节点 `properties.assignee_ids=[1,2]`，`approval_policy="all"`。发布后启动实例：
```bash
# 启动实例，预期创建 2 条 pending task
# 用户1 审批通过 → 实例不推进（还有1条 pending）
# 用户2 审批通过 → 实例推进到下一节点
# 查询实例 status 应在用户2 审批后才变为 completed（或推进到下一节点）
```

14. **页面级流程绑定验证**（Step 21-23 核心验证）：
- 在 PageBuilder 中创建页面 → 右栏切换到「流程」标签页 → 选择已发布的流程 → 配置 `startEventName` 为 `form_submit_success` → 配置 `businessDataFields` 为 `reason, days` → 保存
  - 保存的 DSL JSON 中应包含 `"workflow": {"definitionId": 1, "startEventName": "form_submit_success", "businessDataFields": "reason, days", ...}`
- 发布页面 → 在 AppPage 运行时打开该页面 → 填写表单并提交 → 检查 `GET /api/v1/workflow-instances` 应出现新实例，business_data 包含表单提交的字段
- 验证隐式事件注入：如果用户未在「事件」标签页中手动定义 `form_submit_success` 事件，运行时应自动注入并触发流程启动。如果用户已手动定义同名事件（包含 `startWorkflow` action），则用户的事件优先，不重复注入。
- 验证 `autoStart`：配置 `autoStart=true` → 打开页面 → 应自动启动一个流程实例（business_data 为空对象）。注意：每次刷新页面都会启动一个新实例，此选项仅用于测试或特殊场景。
- 验证发布校验：绑定不存在的流程定义 ID → 调用 `POST /pages/:id/publish` → 应返回错误 `"绑定的流程定义 N 不存在或未发布"`。绑定已发布流程 → 发布应成功。

## Assumptions & Contingencies

1. **LogicFlow 2.x API 兼容性** — LogicFlow 2.x 的 `register` API 和 `getGraphData()`/`render()` 的确切签名可能因版本而异。如果 `@logicflow/core@2.0.0` 的 API 与上述代码不匹配（例如 `CircleNode` 导出名不同、`initNodeData` 签名变化），以 LogicFlow 官方文档为准调整注册代码，但节点类型名称（`wf-start` 等）和 `properties` 中的字段名（`assignee_ids`, `approval_policy`, `assignee_id`）保持不变——这些是后端引擎解析的契约。

2. **触发器异步执行** — 触发器使用 goroutine 异步启动流程，不阻塞 API 响应。如果需要同步触发（用户需要立即看到流程实例 ID），移除 goroutine，直接在 `Created(c, result)` 之前调用 `engine.StartInstance`，但需处理启动失败时的响应策略（当前选择：失败仅记日志，不影响数据创建响应）。

3. **assignee_ids 类型转换** — LogicFlow 的 `properties` 中数组存储为 `[]any`，数值存储为 `float64`（JSON 解析特性）。引擎从 `node.Properties["assignee_ids"]` 读取时需遍历 `[]any` 并将每个元素 `uint(v.(float64))` 转换。如果 `assignee_ids` 被存为字符串数组（前端 ElSelect multiple 的 value 是 number 但 JSON 化后可能变 string），则需先尝试 float64，失败再尝试 `strconv.ParseUint`。向后兼容：`assignee_ids` 不存在时读取 `assignee_id`（单个 float64 → uint）。

4. **SQLite 外键级联删除** — `db.SetMaxOpenConns(1)` + WAL 模式下外键级联正常工作（`PRAGMA foreign_keys=ON` 已在 `database.go:51` 设置）。删除 workflow_definition 时会级联删除关联的 instances、tasks、triggers。如果发现级联未生效，检查 `PRAGMA foreign_keys` 是否在连接级别正确设置（SQLite 的 foreign_keys 是 per-connection 设置，`SetMaxOpenConns(1)` 保证单连接，所以设置一次即可）。

5. **流程图 JSON 存储** — `definition` 和 `published_definition` 存储为 TEXT 类型的 JSON 字符串。LogicFlow 的 `getGraphData()` 返回的对象直接 `JSON.stringify` 存储，引擎用 `json.Unmarshal` 解析。如果 LogicFlow 的图数据格式包含循环引用或特殊类型（如 `undefined`），需在存储前做一次 `JSON.parse(JSON.stringify(data))` 清洗。

6. **Trigger payload 兼容性** — Step 19 修改 ComponentRenderer/ButtonWidget/AppPage 支持 trigger 事件的 payload 参数。现有 widget（TableWidget、ChartWidget、StatisticWidget、DialogWidget）不 emit trigger 事件或只 emit 不带 payload 的 trigger，修改后它们的 `emit('trigger', eventName)` 调用仍然有效——TypeScript 中 `payload?: any` 是可选参数，省略 payload 时值为 `undefined`，`eventBus.emit` 收到 `undefined` 作为 payload 不影响现有 action 的执行（reload/refresh/toggle 等不读 payload）。如果 TypeScript 严格模式报错（`TS2554: Expected 2 arguments, but got 1`），在调用处补充 `emit('trigger', eventName, undefined)` 或将 emit 声明改为 `trigger: [eventName: string, payload?: any]` 并在调用处省略第二参数（Vue 的 defineEmits 对可选参数容忍省略）。