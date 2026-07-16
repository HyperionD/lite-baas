# 系统主页 + 公告模块 设计文档

## 概述

为 lite-baas 平台增加系统主页（Dashboard）和公告管理模块。主页作为登录后首个页面，展示待办流程和系统公告；公告模块提供后端 CRUD API 和前端管理页面。

## 架构

### 后端（Go）

公告模块归属于 `internal/baas/` 包，遵循现有 Repository + Handler 模式。

```
internal/baas/
  announcement_repo.go    — 公告数据访问（含 DDL 迁移）
  announcement_handler.go — 公告 HTTP 处理器
  migration.go            — 追加 announcements 表迁移
```

### 前端（Vue 3）

```
frontend/src/
  pages/
    HomePage.vue             — 系统主页（待办+公告+统计）
    AnnouncementList.vue     — 公告管理 CRUD 页面
  api/index.ts               — 新增公告 API 函数
  router/index.ts            — 新增 /home, /announcements 路由
  layouts/MainLayout.vue     — 侧栏首项加「首页」，开发组加「公告管理」
  stores/tabs.ts             — 关闭全部标签后跳转 /home
```

## 后端设计

### 数据模型

```go
type Announcement struct {
    ID        int64     `json:"id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    Status    string    `json:"status"`     // draft | published
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

### DDL

```sql
CREATE TABLE IF NOT EXISTS announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft',
    created_at DATETIME DEFAULT (datetime('now')),
    updated_at DATETIME DEFAULT (datetime('now'))
);
```

### API

| 方法 | 路径 | 说明 | 认证 |
|------|------|------|------|
| GET | `/api/v1/announcements` | 分页列表 | JWT |
| POST | `/api/v1/announcements` | 创建 | JWT |
| PUT | `/api/v1/announcements/:id` | 更新 | JWT |
| DELETE | `/api/v1/announcements/:id` | 删除 | JWT |
| GET | `/api/v1/announcements/latest` | 已发布最新 5 条 | JWT |

### Wire-up

- `internal/router/router.go` — `Handlers` 结构体新增 `Announcement *baas.AnnouncementHandler`
- `internal/router/management_router.go` — 注册公告路由组
- `cmd/server/main.go` — 创建并注入 `AnnouncementHandler`

## 前端设计

### 主页（HomePage.vue）

```
┌─ 待办流程 ─────────────────────────────────┐
│  [表格] 节点 │ 所属流程 │ 创建时间 │ [审批]   │
│  调用 listMyTasks() 取全部未完成              │
│  每行「审批」按钮 → 打开审批对话框             │
├─ 系统公告 ─────────────────────────────────┘
│  [卡片列表]                                  │
│  标题 | 发布时间 | 内容摘要（截断）            │
│  调用 GET /announcements/latest               │
├─ 统计概览 ─────────────────────────────────┘
│  待办 N 项  │  数据表 N 个  │  页面 N 个      │
└─────────────────────────────────────────────┘
```

**审批对话框：** 复用 WorkflowTasks.vue 中的审批逻辑（`approveTask`/`rejectTask` API），在首页直接弹窗处理，不跳转页面。

### 公告管理（AnnouncementList.vue）

标准 CRUD 表格页，使用统一的 `page-container` 布局：
- 表格列：标题 | 状态（已发布/草稿）| 发布时间 | 操作（编辑/删除）
- 创建/编辑对话框：标题 + 内容（textarea）+ 状态开关

### 路由变更

```typescript
{ path: '/', redirect: '/home' },
{ path: '/home', component: () => import('../pages/HomePage.vue'), meta: { requiresAuth: true } },
{ path: '/announcements', component: () => import('../pages/AnnouncementList.vue'), meta: { requiresAuth: true } },
```

### 侧栏变更

```typescript
// 首位——无分组
const topMenuItems = [
  { path: '/home', icon: HomeFilled, title: '首页' },
]
// 开发组末尾追加
{ path: '/announcements', icon: DataBoard, title: '公告管理' },
```

### 标签页行为

- `/home` 路由不产生标签页（`watch` 中排除 `/home`）
- `tabs.ts` 的 `closeTab` 中：当 `tabs.value.length === 0` 时，`_router.push('/home')`

### API 新增

```typescript
export function listAnnouncements(params?)  // GET /announcements
export function createAnnouncement(data)    // POST /announcements
export function updateAnnouncement(id, data) // PUT /announcements/:id
export function deleteAnnouncement(id)      // DELETE /announcements/:id
export function getLatestAnnouncements()    // GET /announcements/latest
```

## 数据流

### 首页加载
```
onMounted
  ├→ listMyTasks()          → tasks[] → 待办表格
  ├→ getLatestAnnouncements() → announcements[] → 公告列表
  └→ listCollections()      → collections[] → 统计待办数
  └→ listPages()            → pages[] → 统计页面数
```

### 审批操作
```
点击「审批」按钮 → 打开 el-dialog
  ├→ getWorkflowInstance(id) → 获取业务数据
  ├→ 填写审批意见 → approveTask / rejectTask
  └→ 关闭对话框 → 刷新待办列表
```

## 统计概览

三项统计均来自已有 API：
- **待办 N 项** — `listMyTasks()` 返回数组长度
- **数据表 N 个** — `listCollections()` 返回数组长度
- **页面 N 个** — `listPages()` 返回数组长度
