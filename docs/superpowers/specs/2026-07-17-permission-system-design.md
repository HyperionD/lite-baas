# 权限系统设计

## 概述

为 lite-baas 添加统一的基于角色的权限系统，使用 `permission_code` 作为唯一通行证，同时控制菜单可见性、前端路由访问和后端 API 调用。权限分为两级：**模块级权限**（控制能否进入某模块）和**对象级权限**（控制模块内对具体资源的操作权限）。

---

## 核心原则

1. **单一数据源** — `permission_code` 是唯一的权限标识，菜单、路由、API 统一引用
2. **两级权限** — 模块级权限全量通过时忽略对象级；否则按具体资源细粒度控制
3. **所有菜单统一管理** — 静态菜单（原 Sidebar 硬编码）与动态菜单（数据库）合并为一张 `menus` 表

---

## 数据模型

### 表结构变更

#### 1. `permissions` — 权限字典（新增）

```sql
CREATE TABLE permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT NOT NULL UNIQUE,          -- 如 "collection:read"
    name TEXT NOT NULL,                 -- 中文名，如 "查看数据表"
    description TEXT DEFAULT '',
    module TEXT DEFAULT '',             -- 分组，如 "开发"、"系统管理"
    is_system INTEGER DEFAULT 0,        -- 系统预置不可删除
    created_at DATETIME DEFAULT (datetime('now'))
);
```

#### 2. `menus` — 菜单表（增强）

新增字段：
- `is_header` INTEGER DEFAULT 0 — 标记为分组标题
- `permission_code` TEXT — 指向 `permissions.code`，null 表示公开

```sql
ALTER TABLE menus ADD COLUMN is_header INTEGER DEFAULT 0;
ALTER TABLE menus ADD COLUMN permission_code TEXT;
```

#### 3. `user_roles` — 用户角色关联（新增）

```sql
CREATE TABLE user_roles (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);
```

#### 4. `role_permissions` — 角色模块级权限关联（新增）

```sql
CREATE TABLE role_permissions (
    role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_code TEXT NOT NULL,
    PRIMARY KEY (role_id, permission_code)
);
```

#### 5. `object_permissions` — 角色对象级权限（新增）

```sql
CREATE TABLE object_permissions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    object_type TEXT NOT NULL,           -- 如 'collection'
    object_identifier TEXT NOT NULL,     -- 如 'orders'（collection.slug）
    action TEXT NOT NULL,                -- 'read' | 'write' | 'delete'
    created_at DATETIME DEFAULT (datetime('now')),
    UNIQUE(role_id, object_type, object_identifier, action)
);
```

---

## 权限 Code 清单（系统预置）

| code | name | module | 关联菜单 |
|------|------|--------|---------|
| `collection:read` | 查看数据表 | 开发 | 数据表管理 |
| `collection:write` | 管理数据表 | 开发 | 同上 |
| `page:read` | 查看应用页面 | 开发 | 应用开发 |
| `page:write` | 管理应用页面 | 开发 | 同上 |
| `workflow:read` | 查看流程定义 | 开发 | 流程管理 |
| `workflow:write` | 管理流程定义 | 开发 | 同上 |
| `instance:read` | 查看流程实例 | 开发 | 流程实例 |
| `instance:write` | 管理流程实例 | 开发 | 同上 |
| `task:read` | 查看我的待办 | 开发 | 我的待办 |
| `task:approve` | 审批流程任务 | 开发 | 同上 |
| `menu:read` | 查看菜单管理 | 开发 | 菜单管理 |
| `menu:write` | 管理菜单 | 开发 | 同上 |
| `datasource:read` | 查看数据源 | 开发 | 数据源管理 |
| `datasource:write` | 管理数据源 | 开发 | 同上 |
| `user:read` | 查看用户 | 系统管理 | 用户管理 |
| `user:write` | 管理用户 | 系统管理 | 同上 |
| `role:read` | 查看角色 | 系统管理 | 角色管理 |
| `role:write` | 管理角色 | 系统管理 | 同上 |
| `role:permission` | 分配角色权限 | 系统管理 | 同上 |
| `org:read` | 查看组织 | 系统管理 | 组织管理 |
| `org:write` | 管理组织 | 系统管理 | 同上 |
| `announcement:read` | 查看公告 | 系统管理 | 公告管理 |
| `announcement:write` | 管理公告 | 系统管理 | 同上 |

---

## 菜单种子数据

所有菜单项存入 `menus` 表，替代当前 `MainLayout.vue` 的硬编码：

```
首页（/home, permission=null, is_header=0, icon=HomeFilled, sort=0）

开发（path=null, permission=null, is_header=1, sort=10）
├── 数据表管理（/collections, collection:read, is_header=0, icon=Collection, sort=11）
├── 应用开发（/pages, page:read, is_header=0, icon=Document, sort=12）
├── 流程管理（/workflows, workflow:read, is_header=0, icon=Share, sort=13）
├── 流程实例（/workflow-instances, instance:read, is_header=0, icon=Grid, sort=14）
├── 我的待办（/workflow-tasks, task:read, is_header=0, icon=Bell, sort=15）
├── 菜单管理（/menus, menu:read, is_header=0, icon=Menu, sort=16）
└── 数据源管理（/datasources, datasource:read, is_header=0, icon=Connection, sort=17）

系统管理（path=null, permission=null, is_header=1, sort=20）
├── 用户管理（/users, user:read, is_header=0, icon=User, sort=21）
├── 角色管理（/roles, role:read, is_header=0, icon=Setting, sort=22）
├── 组织管理（/orgs, org:read, is_header=0, icon=DataBoard, sort=23）
└── 公告管理（/announcements, announcement:read, is_header=0, icon=DataBoard, sort=24）
```

用户通过"菜单管理"页面创建的动态菜单同样存入此表，`permission_code` 可选（为空则公开）。

---

## 权限判断逻辑

### 模块级 vs 对象级

```
用户请求某个操作（如 POST /api/v1/data/orders）

1. 是否有对应的模块级权限（collection:write）？
   ├── 有 → 直接允许（忽略对象级）
   └── 没有 → 检查对象级权限：
       ├── 在 object_permissions 中查到 role, 'collection', 'orders', 'write' → 允许
       └── 查不到 → 403 FORBIDDEN
```

### API 权限绑定

在路由注册时通过中间件声明：

```go
// 普通 API
collections.GET("", RequirePermission("collection:read"), h.Collection.List)
collections.POST("", RequirePermission("collection:write"), h.Collection.Create)

// 数据 API（含对象级检查）
data.GET("", RequireDataPermission("read"), h.Data.List)
data.POST("", RequireDataPermission("write"), h.Data.Create)
```

### 菜单过滤

`GET /api/v1/me/menus` 返回菜单树时：
1. 加载用户所有角色 → 所有权限 code 集合
2. 遍历所有菜单，只返回 `permission_code IS NULL` 或 `permission_code IN (用户权限列表)` 的项
3. 构建树结构返回

---

## 前端集成

### 路由权限守卫

每个路由的 `meta` 增加 `permission` 字段：

```ts
{
    path: '/collections',
    meta: { requiresAuth: true, permission: 'collection:read' }
}
```

`router.beforeEach` 检查：
- 目标路由有 `permission` → 检查 `authStore.hasPermission()`
- 无权限 → 跳转 `/home` 并提示

### Sidebar 渲染

`MainLayout.vue` 移除所有硬编码菜单项，只保留首页。所有菜单从 `GET /me/menus` 渲染：
- `is_header=1` → 渲染为分组标题
- 有 `children` → 树形展开
- 无 `path` → 不可点击（分组标题）

### 角色编辑 — 权限分配面板

在 `RoleList.vue` 编辑对话框中增加标签页，分两区块：

**模块级权限**：按 module 分组展示，显示权限中文名：

```
开发
  ☐ 查看数据表
  ☐ 管理数据表
  ☐ 查看应用页面
  ...

系统管理
  ☐ 查看用户
  ☐ 管理用户
  ...
```

**对象级权限**：仅在模块级权限未全量勾选时显示相关区域。

### 用户编辑 — 角色选择

`UserList.vue` 编辑对话框增加多选角色：

```
角色： [el-select multiple]
  选项：admin / 自定义角色列表
```

### 前端权限状态

`authStore` 新增：

```ts
interface AuthStore {
    permissions: string[]
    roles: { id: number; name: string }[]
    hasPermission(code: string): boolean
    hasObjectPermission(type: string, identifier: string, action: string): boolean
}
```

---

## 种子数据

首次运行（`users` 表为空时）自动 seed：

1. **创建 admin 角色** — slug='admin', is_system=1
2. **创建所有系统权限** 到 `permissions` 表
3. **admin 角色关联所有权限** 到 `role_permissions`
4. **创建系统菜单种子数据** 到 `menus` 表（仅当 `menus` 表为空时插入，保留用户已有的自定义菜单）
5. **admin 用户关联 admin 角色** 到 `user_roles`

---

## 缓存策略

JWT 中携带用户权限列表：

```
claims: {
    sub: user.id,
    permissions: ["collection:read", "user:read", ...],
    exp: ...
}
```

`AuthMiddleware` 解析后放入 `c.Set("permissions", permissions)`。

权限变更后，用户需要重新登录或手动刷新 token 以生效。第一期不做实时推送。

---

## API 路由注册 — 权限中间件映射

### management_router.go

```go
// 集合管理
collections.GET("", RequirePermission("collection:read"), h.Collection.List)
collections.POST("", RequirePermission("collection:write"), h.Collection.Create)
collections.GET("/:cid", RequirePermission("collection:read"), h.Collection.Get)
collections.PUT("/:cid", RequirePermission("collection:write"), h.Collection.Update)
collections.DELETE("/:cid", RequirePermission("collection:write"), h.Collection.Delete)
// 字段管理
collections.POST("/:cid/fields", RequirePermission("collection:write"), h.Field.Add)
...

// 页面管理
pages.GET("", RequirePermission("page:read"), h.Page.List)
pages.POST("", RequirePermission("page:write"), h.Page.Create)
...

// 流程定义
workflows.GET("", RequirePermission("workflow:read"), h.Workflow.ListDefs)
workflows.POST("", RequirePermission("workflow:write"), h.Workflow.CreateDef)
...

// 数据 API（含对象级）
data.GET("", RequireDataPermission("read"), h.Data.List)
data.POST("", RequireDataPermission("write"), h.Data.Create)
data.GET("/:id", RequireDataPermission("read"), h.Data.Get)
data.PUT("/:id", RequireDataPermission("write"), h.Data.Update)
data.DELETE("/:id", RequireDataPermission("write"), h.Data.Delete)
```

### 公开 API（无需权限）

- `GET /health`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/register`

---

## 文件变更清单

### 后端新增

| 文件 | 说明 |
|------|------|
| `internal/rbac/permission_repo.go` | permissions + role_permissions + object_permissions CRUD |
| `internal/rbac/permission_handler.go` | HTTP 处理器：权限列表、分配权限、对象级权限查询 |
| `internal/rbac/permission_middleware.go` | RequirePermission / RequireDataPermission 中间件 |
| `internal/rbac/user_role_repo.go` | user_roles 表 CRUD |

### 后端修改

| 文件 | 变更 |
|------|------|
| `internal/rbac/migration.go` | 新增 5 张表 DDL |
| `internal/rbac/models.go` | 新增 Permission、UserRole、RolePermission、ObjectPermission、RoleAssignment 等 struct |
| `internal/rbac/seed.go` | 预置系统权限、admin 角色、种子菜单、admin 用户角色关联 |
| `internal/rbac/auth_handler.go` | `Me` 返回用户 roles + permissions |
| `internal/rbac/middleware.go` | JWT claims 携带 permissions，中间件注入 context |
| `internal/rbac/user_repo.go` | FindByID/FindAll 连带查询 roles |
| `internal/rbac/role_repo.go` | 添加 GetPermissions / SetPermissions 方法 |
| `internal/appdev/menu_handler.go` | `GetMyMenus` 按权限过滤；新增 seed 方法 |
| `internal/appdev/menu_repo.go` | FindByPermissionCodes 等方法 |
| `internal/appdev/models.go` | Menu 增加 IsHeader、PermissionCode 字段 |
| `internal/appdev/migration.go` | menus 表加列：is_header、permission_code |
| `internal/router/management_router.go` | 所有路由绑定权限中间件 |
| `internal/router/router.go` | 注册权限路由 |
| `cmd/server/main.go` | 注入 PermissionHandler、UserRoleRepo 等依赖 |

### 前端修改

| 文件 | 变更 |
|------|------|
| `frontend/src/pages/RoleList.vue` | 编辑对话框增加模块级 + 对象级权限分配面板 |
| `frontend/src/pages/UserList.vue` | 编辑用户增加多选角色 |
| `frontend/src/layouts/MainLayout.vue` | 移除所有硬编码菜单项，改为渲染 API 数据 |
| `frontend/src/router/index.ts` | 路由 meta 增加 permission，守卫检查 |
| `frontend/src/stores/auth.ts` | 增加 roles、permissions、hasPermission/hasObjectPermission |
| `frontend/src/api/index.ts` | 新增权限相关 API |

---

## 不做的事（YAGNI）

- 权限变更实时推送（WebSocket）
- 操作审计日志（Audit Log）
- 前端按钮级权限控制（element 级禁用，第一期仅控制页面和菜单可见性）
- 数据行级权限（Row-Level Security）
- 权限继承/角色继承
