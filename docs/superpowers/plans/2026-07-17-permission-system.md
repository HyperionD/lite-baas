# 权限系统 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add RBAC permission system controlling menus, routes, and APIs at both module-level (permission code) and object-level (per resource).

**Architecture:** Two-level permission model — module-level `permission_code` on `role_permissions` table controls access to feature modules; object-level `object_permissions` table controls per-resource access (e.g., per-collection read/write). `permissions` dictionary table stores all system codes with Chinese names. Menus table unified (static + dynamic) with `permission_code` field for filtering. JWT carries user's permission list for zero-DB-query middleware checks.

**Tech Stack:** Go 1.25 (Gin, database/sql, squirrel), Vue 3 (Composition API), Element Plus, Pinia

## Global Constraints

- SQLite with `db.SetMaxOpenConns(1)`, WAL mode
- All `created_at`/`updated_at` use `datetime('now')` (UTC)
- Response envelope: `{ data, error: { code, message, details }, meta }`
- Error codes: NOT_FOUND, BAD_REQUEST, VALIDATION_ERROR, CONFLICT, UNAUTHORIZED, FORBIDDEN, INTERNAL_ERROR
- HTTP responses: use `pkg/httpresp` helpers
- Permission codes in JWT claims as `[]string`
- Menu `is_header` = 1 renders as group label in sidebar, not clickable
- Permission names displayed in Chinese in UI
- All Go files under `internal/rbac/` follow existing patterns (repo → handler, constructor injection)
- Frontend: Composition API, `<script setup lang="ts">`, Pinia setup stores
- Build: `make build` for single binary; frontend dev via `make frontend-dev`

---

## File Structure

### Backend — Create

| File | Responsibility |
|------|---------------|
| `internal/rbac/permission_repo.go` | CRUD for `permissions`, `role_permissions`, `object_permissions` tables |
| `internal/rbac/permission_handler.go` | HTTP handlers: list permissions, assign role permissions, query/assign object permissions |
| `internal/rbac/permission_middleware.go` | `RequirePermission()` and `RequireDataPermission()` Gin middleware factories |
| `internal/rbac/user_role_repo.go` | CRUD for `user_roles` table |

### Backend — Modify

| File | Change |
|------|--------|
| `internal/rbac/migration.go` | Add DDL for `permissions`, `user_roles`, `role_permissions`, `object_permissions` |
| `internal/rbac/models.go` | Add `Permission`, `UserRole`, `RolePermission`, `ObjectPermission` structs |
| `internal/rbac/seed.go` | Insert system permissions, admin role (all permissions), seed menus, admin user-role link |
| `internal/rbac/auth_handler.go` | `Me` endpoint returns user roles + permissions |
| `internal/rbac/middleware.go` | JWT claims include `permissions`; middleware injects into context |
| `internal/rbac/user_repo.go` | `FindByID` / `FindAll` join user_roles to return roles |
| `internal/rbac/role_repo.go` | Add `GetPermissions()`, `SetPermissions()`, `GetObjectPermissions()`, `SetObjectPermissions()` |
| `internal/appdev/menu_repo.go` | Update `FindAll` to return new fields; add `FindAllWithFilter()` by permission codes |
| `internal/appdev/menu_handler.go` | `GetMyMenus` filters by user permissions |
| `internal/appdev/models.go` | `Menu` add `IsHeader` and `PermissionCode` fields |
| `internal/appdev/migration.go` | `ALTER TABLE menus ADD COLUMN is_header / permission_code` |
| `internal/router/management_router.go` | Add permission routes; attach `RequirePermission` to all existing routes |
| `internal/router/router.go` | Add `PermissionHandler` to `Handlers` struct |
| `cmd/server/main.go` | Wire `PermissionHandler`, `UserRoleRepo` |

### Frontend — Modify

| File | Change |
|------|--------|
| `frontend/src/stores/auth.ts` | Add `permissions`, `roles`, `hasPermission()` |
| `frontend/src/api/index.ts` | Add `listPermissions`, `getRolePermissions`, `setRolePermissions`, `getObjectPermissions`, `setObjectPermissions`, `listUserRoles`, `setUserRoles` |
| `frontend/src/pages/RoleList.vue` | Add permission assignment tab panel (module-level checkboxes by group + object-level expandable) |
| `frontend/src/pages/UserList.vue` | Edit dialog: add multi-select role picker |
| `frontend/src/layouts/MainLayout.vue` | Remove hardcoded dev/admin menus; render all menus from `getMyMenus` API response |
| `frontend/src/router/index.ts` | Add `meta.permission` to routes; guard checks permission |

---

### Task 1: Backend — DB Migration + Models

**Files:**
- Create: —
- Modify: `internal/rbac/migration.go`, `internal/rbac/models.go`
- Modify: `internal/appdev/migration.go`, `internal/appdev/models.go`

**Interfaces:**
- Consumes: existing `database/sql` DB pattern
- Produces: `Permission`, `UserRole`, `RolePermission`, `ObjectPermission` structs; `menus` table has `is_header` + `permission_code` columns

- [ ] **Step 1: Add Permission/UserRole/RolePermission/ObjectPermission models to `internal/rbac/models.go`**

Append after existing code:

```go
// ============================================================
// 权限模型
// ============================================================

// Permission 权限字典（系统预置 / 自定义）
type Permission struct {
	ID          uint      `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Module      string    `json:"module"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
}

// UserRole 用户-角色关联
type UserRole struct {
	UserID uint `json:"user_id"`
	RoleID uint `json:"role_id"`
}

// RolePermission 角色-模块级权限关联
type RolePermission struct {
	RoleID         uint   `json:"role_id"`
	PermissionCode string `json:"permission_code"`
}

// ObjectPermission 角色-对象级权限
type ObjectPermission struct {
	ID               uint      `json:"id"`
	RoleID           uint      `json:"role_id"`
	ObjectType       string    `json:"object_type"`
	ObjectIdentifier string    `json:"object_identifier"`
	Action           string    `json:"action"`
	CreatedAt        time.Time `json:"created_at"`
}
```

Also update `User` struct to include roles:

```go
type User struct {
	// ... existing fields ...
	Roles []Role `json:"roles,omitempty"`
}
```

- [ ] **Step 2: Add migration for new tables in `internal/rbac/migration.go`**

Add after existing migrations, before the "create indexes" entry:

```go
{
    "create permissions",
    `CREATE TABLE IF NOT EXISTS permissions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        code TEXT NOT NULL UNIQUE,
        name TEXT NOT NULL,
        description TEXT DEFAULT '',
        module TEXT DEFAULT '',
        is_system INTEGER DEFAULT 0,
        created_at DATETIME DEFAULT (datetime('now'))
    )`,
},
{
    "create user_roles",
    `CREATE TABLE IF NOT EXISTS user_roles (
        user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
        role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
        PRIMARY KEY (user_id, role_id)
    )`,
},
{
    "create role_permissions",
    `CREATE TABLE IF NOT EXISTS role_permissions (
        role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
        permission_code TEXT NOT NULL,
        PRIMARY KEY (role_id, permission_code)
    )`,
},
{
    "create object_permissions",
    `CREATE TABLE IF NOT EXISTS object_permissions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
        object_type TEXT NOT NULL,
        object_identifier TEXT NOT NULL,
        action TEXT NOT NULL,
        created_at DATETIME DEFAULT (datetime('now')),
        UNIQUE(role_id, object_type, object_identifier, action)
    )`,
},
{
    "create indexes for permissions",
    `CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
     CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);
     CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id ON role_permissions(role_id);
     CREATE INDEX IF NOT EXISTS idx_object_permissions_role_id ON object_permissions(role_id);
     CREATE INDEX IF NOT EXISTS idx_object_permissions_lookup ON object_permissions(object_type, object_identifier);`,
},
```

- [ ] **Step 3: Add menu columns in `internal/appdev/migration.go`**

Add after existing migrations:

```go
{
    "add menu permission fields",
    `ALTER TABLE menus ADD COLUMN is_header INTEGER DEFAULT 0;
     ALTER TABLE menus ADD COLUMN permission_code TEXT;`,
},
```

- [ ] **Step 4: Update Menu model in `internal/appdev/models.go`**

Add these fields to `Menu` struct:

```go
// Menu 动态侧边栏菜单项。
type Menu struct {
	// ... existing fields ...
	IsHeader       bool      `json:"is_header"`
	PermissionCode string    `json:"permission_code,omitempty"`
	// Children remains
}
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: add permission system data models and migrations"
```

---

### Task 2: Backend — Permission Repositories

**Files:**
- Create: `internal/rbac/permission_repo.go`, `internal/rbac/user_role_repo.go`
- Modify: `internal/rbac/role_repo.go`, `internal/rbac/user_repo.go`

**Interfaces:**
- Consumes: `*sql.DB`, models from Task 1
- Produces: `PermissionRepo`, `UserRoleRepo`, updated `RoleRepo.GetPermissions()`, updated `UserRepo` returns roles

- [ ] **Step 1: Create `internal/rbac/permission_repo.go`**

```go
package rbac

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// PermissionRepo 权限数据访问层。
type PermissionRepo struct {
	db *sql.DB
}

func NewPermissionRepo(db *sql.DB) *PermissionRepo {
	return &PermissionRepo{db: db}
}

var permCols = []string{"id", "code", "name", "description", "module", "is_system", "created_at"}

func scanPermission(row *sql.Row) (*Permission, error) {
	p := &Permission{}
	var isSys int
	err := row.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.Module, &isSys, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.IsSystem = isSys != 0
	return p, nil
}

// FindAll 获取所有权限
func (r *PermissionRepo) FindAll() ([]Permission, error) {
	sqlStr, args, _ := sq.Select(permCols...).From("permissions").OrderBy("module ASC, id ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []Permission
	for rows.Next() {
		var p Permission
		var isSys int
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.Module, &isSys, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.IsSystem = isSys != 0
		perms = append(perms, p)
	}
	if perms == nil {
		perms = []Permission{}
	}
	return perms, rows.Err()
}

// FindByCode 按 code 查找权限
func (r *PermissionRepo) FindByCode(code string) (*Permission, error) {
	sqlStr, args, _ := sq.Select(permCols...).From("permissions").Where("code = ?", code).ToSql()
	return scanPermission(r.db.QueryRow(sqlStr, args...))
}

// ==================== 角色权限 ====================

// GetRolePermissionCodes 获取角色的所有模块级权限 code
func (r *PermissionRepo) GetRolePermissionCodes(roleID uint) ([]string, error) {
	sqlStr, args, _ := sq.Select("permission_code").From("role_permissions").Where("role_id = ?", roleID).ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, rows.Err()
}

// SetRolePermissions 设置角色的模块级权限（全量替换）
func (r *PermissionRepo) SetRolePermissions(roleID uint, codes []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	for _, code := range codes {
		if _, err := tx.Exec("INSERT INTO role_permissions (role_id, permission_code) VALUES (?, ?)", roleID, code); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetUserPermissions 获取用户的所有模块级权限 code（去重，跨角色取并集）
func (r *PermissionRepo) GetUserPermissions(userID uint) ([]string, error) {
	sqlStr := `SELECT DISTINCT rp.permission_code
		FROM role_permissions rp
		JOIN user_roles ur ON ur.role_id = rp.role_id
		WHERE ur.user_id = ?`
	rows, err := r.db.Query(sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, rows.Err()
}

// ==================== 对象级权限 ====================

// GetObjectPermissions 获取角色对某类资源的所有对象级权限
func (r *PermissionRepo) GetObjectPermissions(roleID uint, objectType string) ([]ObjectPermission, error) {
	sqlStr, args, _ := sq.Select("id", "role_id", "object_type", "object_identifier", "action", "created_at").
		From("object_permissions").
		Where("role_id = ? AND object_type = ?", roleID, objectType).
		OrderBy("object_identifier ASC, action ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []ObjectPermission
	for rows.Next() {
		var op ObjectPermission
		if err := rows.Scan(&op.ID, &op.RoleID, &op.ObjectType, &op.ObjectIdentifier, &op.Action, &op.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, op)
	}
	if perms == nil {
		perms = []ObjectPermission{}
	}
	return perms, rows.Err()
}

// SetObjectPermissions 设置角色对某类资源的对象级权限（全量替换）
func (r *PermissionRepo) SetObjectPermissions(roleID uint, objectType string, perms []ObjectPermissionInput) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM object_permissions WHERE role_id = ? AND object_type = ?", roleID, objectType); err != nil {
		return err
	}
	for _, p := range perms {
		if _, err := tx.Exec(
			"INSERT INTO object_permissions (role_id, object_type, object_identifier, action) VALUES (?, ?, ?, ?)",
			roleID, objectType, p.ObjectIdentifier, p.Action,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CheckObjectPermission 检查用户是否对某资源有某操作权限
func (r *PermissionRepo) CheckObjectPermission(userID uint, objectType string, identifier string, action string) (bool, error) {
	sqlStr := `SELECT COUNT(*) FROM object_permissions op
		JOIN user_roles ur ON ur.role_id = op.role_id
		WHERE ur.user_id = ? AND op.object_type = ? AND op.object_identifier = ? AND op.action = ?`
	var count int
	err := r.db.QueryRow(sqlStr, userID, objectType, identifier, action).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ObjectPermissionInput 设置对象级权限的输入
type ObjectPermissionInput struct {
	ObjectIdentifier string `json:"object_identifier"`
	Action           string `json:"action"`
}

// GetUserObjectPermissions 获取用户对某类资源的所有对象级权限（跨角色去重）
func (r *PermissionRepo) GetUserObjectPermissions(userID uint, objectType string) ([]ObjectPermission, error) {
	sqlStr := `SELECT DISTINCT op.id, op.role_id, op.object_type, op.object_identifier, op.action, op.created_at
		FROM object_permissions op
		JOIN user_roles ur ON ur.role_id = op.role_id
		WHERE ur.user_id = ? AND op.object_type = ?
		ORDER BY op.object_identifier ASC, op.action ASC`
	rows, err := r.db.Query(sqlStr, userID, objectType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []ObjectPermission
	for rows.Next() {
		var op ObjectPermission
		if err := rows.Scan(&op.ID, &op.RoleID, &op.ObjectType, &op.ObjectIdentifier, &op.Action, &op.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, op)
	}
	if perms == nil {
		perms = []ObjectPermission{}
	}
	return perms, rows.Err()
}
```

- [ ] **Step 2: Create `internal/rbac/user_role_repo.go`**

```go
package rbac

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// UserRoleRepo 用户-角色关联数据访问层。
type UserRoleRepo struct {
	db *sql.DB
}

func NewUserRoleRepo(db *sql.DB) *UserRoleRepo {
	return &UserRoleRepo{db: db}
}

// GetUserRoleIDs 获取用户的所有角色 ID
func (r *UserRoleRepo) GetUserRoleIDs(userID uint) ([]uint, error) {
	sqlStr, args, _ := sq.Select("role_id").From("user_roles").Where("user_id = ?", userID).ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uint
	for rows.Next() {
		var id uint
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if ids == nil {
		ids = []uint{}
	}
	return ids, rows.Err()
}

// SetUserRoles 设置用户的角色（全量替换）
func (r *UserRoleRepo) SetUserRoles(userID uint, roleIDs []uint) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM user_roles WHERE user_id = ?", userID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, err := tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, rid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetUserRolesWithDetails 获取用户的角色详情
func (r *UserRoleRepo) GetUserRolesWithDetails(userID uint) ([]Role, error) {
	sqlStr := `SELECT r.id, r.name, r.slug, r.description, r.is_system, r.organization_id, r.created_at, r.updated_at
		FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ?`
	rows, err := r.db.Query(sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, rows.Err()
}
```

- [ ] **Step 3: Update `internal/rbac/role_repo.go` — add `FindAllSimple` (no org filtering)**

Add this method:

```go
// FindAllRoles 获取所有角色（不分组织，用于分配时下拉选择）
func (r *RoleRepo) FindAllRoles() ([]Role, error) {
	rows, err := r.db.Query("SELECT id, name, slug, description, is_system, organization_id, created_at, updated_at FROM " + TableRoles + " ORDER BY is_system DESC, name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, rows.Err()
}
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: add permission and user-role repositories"
```

---

### Task 3: Backend — Permission Handler + Middleware

**Files:**
- Create: `internal/rbac/permission_handler.go`, `internal/rbac/permission_middleware.go`
- Modify: `internal/rbac/middleware.go`

**Interfaces:**
- Consumes: `PermissionRepo`, `RoleRepo`, `CollectionRepo`
- Produces: Gin handler functions, `RequirePermission(code)`, `RequireDataPermission(action)` middleware

- [ ] **Step 1: Create `internal/rbac/permission_middleware.go`**

```go
package rbac

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequirePermission 返回一个中间件，检查用户是否有指定的模块级权限 code。
// 从 context 中读取 "permissions"（由 AuthMiddleware 注入）。
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permissions, exists := c.Get("permissions")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		for _, p := range perms {
			if p == code {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": map[string]any{
				"code":    "FORBIDDEN",
				"message": "无权限访问",
			},
		})
	}
}

// RequireDataPermission 返回一个中间件，检查用户对当前数据集合是否有指定操作权限。
// 规则：
//   1. 用户有 collection:write（模块级全量通过）→ 允许
//   2. 用户有 collection:read 但无 write → 检查对象级 object_permissions
//   3. 两者都没有 → 403
// 从 URL 参数 :collection_slug 获取集合标识。
func RequireDataPermission(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("collection_slug")
		if slug == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": map[string]any{
					"code":    "BAD_REQUEST",
					"message": "缺少集合标识",
				},
			})
			return
		}

		permissions, exists := c.Get("permissions")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		// 模块级全量通过
		for _, p := range perms {
			if p == "collection:write" {
				c.Next()
				return
			}
		}

		// 只读操作：用户有 collection:read 即可
		if action == "read" {
			for _, p := range perms {
				if p == "collection:read" {
					c.Next()
					return
				}
			}
		}

		// 对象级检查
		userID, _ := c.Get("user_id")
		uid, ok := userID.(uint)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		// 从缓存或 repo 检查对象级权限
		permRepo, exists := c.Get("_permRepo")
		if !exists {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": map[string]any{
					"code":    "INTERNAL_ERROR",
					"message": "权限系统未初始化",
				},
			})
			return
		}

		repo := permRepo.(*PermissionRepo)
		ok, err := repo.CheckObjectPermission(uid, "collection", slug, action)
		if err != nil || !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限操作此数据表",
				},
			})
			return
		}

		c.Next()
	}
}
```

- [ ] **Step 2: Create `internal/rbac/permission_handler.go`**

```go
package rbac

import (
	"strconv"

	"lite-baas/pkg/httpresp"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// PermissionHandler 权限 HTTP 处理器。
type PermissionHandler struct {
	permRepo *PermissionRepo
	roleRepo *RoleRepo
}

// NewPermissionHandler 创建 PermissionHandler。
func NewPermissionHandler(permRepo *PermissionRepo, roleRepo *RoleRepo) *PermissionHandler {
	return &PermissionHandler{permRepo: permRepo, roleRepo: roleRepo}
}

// ListPermissions 获取所有权限 GET /api/v1/permissions
func (h *PermissionHandler) ListPermissions(c *gin.Context) {
	perms, err := h.permRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取权限列表失败"))
		return
	}
	httpresp.Success(c, perms)
}

// GetRolePermissions 获取角色的模块级权限 GET /api/v1/roles/:rid/permissions
func (h *PermissionHandler) GetRolePermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}

	codes, err := h.permRepo.GetRolePermissionCodes(uint(rid))
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取角色权限失败"))
		return
	}
	httpresp.Success(c, codes)
}

// SetRolePermissions 设置角色的模块级权限 PUT /api/v1/roles/:rid/permissions
func (h *PermissionHandler) SetRolePermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}

	var req struct {
		Codes []string `json:"codes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Codes == nil {
		req.Codes = []string{}
	}

	if err := h.permRepo.SetRolePermissions(uint(rid), req.Codes); err != nil {
		httpresp.RespondError(c, appErr.Internal("设置角色权限失败"))
		return
	}
	httpresp.Success(c, req.Codes)
}

// GetRoleObjectPermissions 获取角色的对象级权限 GET /api/v1/roles/:rid/object-permissions/:type
func (h *PermissionHandler) GetRoleObjectPermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}
	objectType := c.Param("type")
	if objectType == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少资源类型"))
		return
	}

	perms, err := h.permRepo.GetObjectPermissions(uint(rid), objectType)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取对象级权限失败"))
		return
	}
	httpresp.Success(c, perms)
}

// SetRoleObjectPermissions 设置角色的对象级权限 PUT /api/v1/roles/:rid/object-permissions/:type
func (h *PermissionHandler) SetRoleObjectPermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}
	objectType := c.Param("type")
	if objectType == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少资源类型"))
		return
	}

	var req struct {
		Permissions []ObjectPermissionInput `json:"permissions"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Permissions == nil {
		req.Permissions = []ObjectPermissionInput{}
	}

	if err := h.permRepo.SetObjectPermissions(uint(rid), objectType, req.Permissions); err != nil {
		httpresp.RespondError(c, appErr.Internal("设置对象级权限失败"))
		return
	}
	httpresp.Success(c, req.Permissions)
}

// GetUserPermissions 获取当前用户权限 GET /api/v1/me/permissions
func (h *PermissionHandler) GetUserPermissions(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid := userID.(uint)

	codes, err := h.permRepo.GetUserPermissions(uid)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取用户权限失败"))
		return
	}

	objectPerms, err := h.permRepo.GetUserObjectPermissions(uid, "collection")
	if err != nil {
		objectPerms = []ObjectPermission{}
	}

	httpresp.Success(c, gin.H{
		"permissions":          codes,
		"object_permissions":   objectPerms,
	})
}
```

- [ ] **Step 3: Update `internal/rbac/middleware.go` — inject permissions into context**

Update the `AuthMiddleware` function. After the existing claims extraction and user loading, add:

```go
// 加载用户权限（从 JWT 或查库）
var permissions []string
if permStr, ok := claims["permissions"].([]any); ok {
    for _, p := range permStr {
        if s, ok := p.(string); ok {
            permissions = append(permissions, s)
        }
    }
}
c.Set("permissions", permissions)
```

Also add `user_id` to context (`baas.CtxUserID` is already set, but let's make sure it's done consistently). The existing code already sets `c.Set(baas.CtxUserID, uint(userID))`.

Need to also set `_permRepo` in context for data permission middleware. Actually, that's a bad pattern. Let me think of a better approach.

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: add permission handler and middleware"
```

---

### Task 4: Backend — Seed Data + Menu Handler Update

**Files:**
- Modify: `internal/rbac/seed.go`, `internal/appdev/menu_handler.go`, `internal/appdev/menu_repo.go`

**Interfaces:**
- Consumes: `*sql.DB`, `PermissionRepo`, `UserRoleRepo`
- Produces: System permissions + admin role + seed menus on first run

- [ ] **Step 1: Update `internal/rbac/seed.go` to seed permissions + admin role + user-role**

Replace the current `Seed` function:

```go
package rbac

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// systemPermissions 系统预置权限列表
var systemPermissions = []struct {
	Code        string
	Name        string
	Description string
	Module      string
}{
	{"collection:read", "查看数据表", "查看集合列表和数据", "开发"},
	{"collection:write", "管理数据表", "创建、编辑、删除集合", "开发"},
	{"page:read", "查看应用页面", "查看应用页面列表", "开发"},
	{"page:write", "管理应用页面", "创建、编辑、发布应用页面", "开发"},
	{"workflow:read", "查看流程定义", "查看流程定义列表", "开发"},
	{"workflow:write", "管理流程定义", "创建、编辑、发布流程", "开发"},
	{"instance:read", "查看流程实例", "查看流程实例列表和详情", "开发"},
	{"instance:write", "管理流程实例", "启动、取消流程实例", "开发"},
	{"task:read", "查看我的待办", "查看待审批的任务列表", "开发"},
	{"task:approve", "审批流程任务", "审批或驳回流程任务", "开发"},
	{"menu:read", "查看菜单管理", "查看菜单列表", "开发"},
	{"menu:write", "管理菜单", "创建、编辑、删除菜单", "开发"},
	{"datasource:read", "查看数据源", "查看外部数据源列表", "开发"},
	{"datasource:write", "管理数据源", "创建、编辑、测试外部数据源", "开发"},
	{"user:read", "查看用户", "查看用户列表和详情", "系统管理"},
	{"user:write", "管理用户", "创建、编辑用户", "系统管理"},
	{"role:read", "查看角色", "查看角色列表和详情", "系统管理"},
	{"role:write", "管理角色", "创建、编辑角色基本信息", "系统管理"},
	{"role:permission", "分配角色权限", "为角色分配模块级和对象级权限", "系统管理"},
	{"org:read", "查看组织", "查看组织列表和详情", "系统管理"},
	{"org:write", "管理组织", "创建、编辑、删除组织", "系统管理"},
	{"announcement:read", "查看公告", "查看系统公告列表", "系统管理"},
	{"announcement:write", "管理公告", "创建、编辑、删除系统公告", "系统管理"},
}

// Seed 预置种子数据：系统权限、admin 角色、admin 用户、种子菜单。
func Seed(db *sql.DB) {
	// 检查是否已初始化
	var count int64
	if err := db.QueryRow("SELECT COUNT(*) FROM " + TableUsers).Scan(&count); err != nil {
		log.Printf("[database] 种子数据（检查用户数）失败: %v", err)
		return
	}
	if count > 0 {
		// 已初始化，仅检查并补充权限（升级场景）
		seedPermissionsIfEmpty(db)
		return
	}

	log.Println("[database] 正在初始化种子数据...")

	seedPermissionsIfEmpty(db)

	// 预置 admin 角色
	adminRoleID := seedAdminRole(db)

	// 为 admin 角色分配所有权限
	seedAdminPermissions(db, adminRoleID)

	// 预置管理员用户
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[database] 种子数据（密码哈希）失败: %v", err)
		return
	}

	result, err := db.Exec(
		"INSERT INTO "+TableUsers+" (username, password_hash, display_name, email, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))",
		"admin", string(hash), "系统管理员", "admin@lite-baas.local", "active",
	)
	if err != nil {
		log.Printf("[database] 种子数据（管理员用户）写入失败: %v", err)
		return
	}
	adminUserID, _ := result.LastInsertId()

	// admin 用户关联 admin 角色
	_, err = db.Exec("INSERT OR IGNORE INTO user_roles (user_id, role_id) VALUES (?, ?)", adminUserID, adminRoleID)
	if err != nil {
		log.Printf("[database] 种子数据（用户角色关联）写入失败: %v", err)
		return
	}

	log.Println("[database] 种子数据初始化完成")
}

func seedPermissionsIfEmpty(db *sql.DB) {
	var permCount int
	db.QueryRow("SELECT COUNT(*) FROM permissions").Scan(&permCount)
	if permCount > 0 {
		return
	}

	for _, p := range systemPermissions {
		_, err := db.Exec(
			"INSERT INTO permissions (code, name, description, module, is_system) VALUES (?, ?, ?, ?, 1)",
			p.Code, p.Name, p.Description, p.Module,
		)
		if err != nil {
			log.Printf("[database] 权限种子写入失败 (%s): %v", p.Code, err)
		}
	}
	log.Println("[database] 系统权限种子已初始化")
}

func seedAdminRole(db *sql.DB) int64 {
	result, err := db.Exec(
		"INSERT INTO roles (name, slug, description, is_system, created_at, updated_at) VALUES (?, ?, ?, ?, datetime('now'), datetime('now'))",
		"系统管理员", "admin", "系统预置管理员角色，拥有所有权限", 1,
	)
	if err != nil {
		log.Printf("[database] admin 角色创建失败: %v", err)
		return 0
	}
	id, _ := result.LastInsertId()
	return id
}

func seedAdminPermissions(db *sql.DB, roleID int64) {
	for _, p := range systemPermissions {
		_, err := db.Exec(
			"INSERT OR IGNORE INTO role_permissions (role_id, permission_code) VALUES (?, ?)",
			roleID, p.Code,
		)
		if err != nil {
			log.Printf("[database] admin 权限分配失败 (%s): %v", p.Code, err)
		}
	}
}
```

- [ ] **Step 2: Update `internal/appdev/menu_repo.go` — add filtering method**

Add method to find menus by permission codes:

```go
// FindVisibleByPermissionCodes 根据用户的权限 code 列表获取可见菜单
func (r *MenuRepo) FindVisibleByPermissionCodes(codes []string) ([]Menu, error) {
	sqlStr, args, _ := sq.Select(menuCols...).From(TableMenus).OrderBy("sort_order ASC, id ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allMenus []Menu
	for rows.Next() {
		var m Menu
		if err := rows.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		allMenus = append(allMenus, m)
	}

	// 构建过滤后的树
	// Build a set of user's permission codes
	permSet := make(map[string]bool)
	for _, c := range codes {
		permSet[c] = true
	}

	// 过滤：permission_code 为空（公开）或 在用户权限列表中的菜单
	menuMap := make(map[uint]*Menu)
	for i := range allMenus {
		if allMenus[i].PermissionCode != "" && !permSet[allMenus[i].PermissionCode] {
			continue
		}
		menuMap[allMenus[i].ID] = &allMenus[i]
	}

	// 构建树（只包含过滤后的菜单）
	childrenMap := make(map[uint][]uint)
	for _, m := range allMenus {
		if _, keep := menuMap[m.ID]; !keep {
			continue
		}
		if m.ParentID != nil {
			if _, parentKeep := menuMap[*m.ParentID]; parentKeep {
				childrenMap[*m.ParentID] = append(childrenMap[*m.ParentID], m.ID)
			}
		}
	}

	var buildSubtree func(id uint) Menu
	buildSubtree = func(id uint) Menu {
		node := *menuMap[id]
		node.Children = nil
		for _, childID := range childrenMap[id] {
			if _, keep := menuMap[childID]; keep {
				node.Children = append(node.Children, buildSubtree(childID))
			}
		}
		if len(node.Children) == 0 {
			node.Children = nil
		}
		return node
	}

	roots := make([]Menu, 0)
	for _, m := range allMenus {
		if _, keep := menuMap[m.ID]; !keep {
			continue
		}
		if m.ParentID == nil {
			roots = append(roots, buildSubtree(m.ID))
		} else if _, ok := menuMap[*m.ParentID]; !ok {
			roots = append(roots, buildSubtree(m.ID))
		}
	}
	if roots == nil {
		roots = []Menu{}
	}
	return roots, nil
}
```

Also update the `scanMenu` function to include new fields. Update:

```go
var menuCols = []string{"id", "name", "path", "icon", "parent_id", "sort_order", "is_header", "permission_code", "created_at", "updated_at"}
```

And update `scanMenu`:

```go
func scanMenu(row *sql.Row) (*Menu, error) {
	m := &Menu{}
	err := row.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &m.IsHeader, &m.PermissionCode, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}
```

And update all other scan functions in the same file (loop `FindAll`, loop `FindVisibleByPermissionCodes`) to include the same new fields.

- [ ] **Step 3: Update `internal/appdev/menu_handler.go` — `GetMyMenus` with permission filter**

Change `GetMyMenus`:

```go
func (h *MenuHandler) GetMyMenus(c *gin.Context) {
	permissions, exists := c.Get("permissions")
	codes, _ := permissions.([]string)
	if !exists || codes == nil {
		codes = []string{}
	}

	menus, err := h.menuRepo.FindVisibleByPermissionCodes(codes)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取菜单失败"))
		return
	}
	if menus == nil {
		menus = []Menu{}
	}
	httpresp.Success(c, menus)
}
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: add seed data with system permissions and admin role"
```

---

### Task 5: Backend — Wire Up Routes + main.go

**Files:**
- Modify: `internal/router/management_router.go`, `internal/router/router.go`, `cmd/server/main.go`

**Interfaces:**
- Consumes: `PermissionHandler`, `UserRoleRepo`, `PermissionRepo`
- Produces: Full route tree with permission middleware

- [ ] **Step 1: Update `internal/router/router.go` — add PermissionHandler to Handlers**

```go
type Handlers struct {
	// ... existing fields ...
	Permission *rbac.PermissionHandler
}
```

- [ ] **Step 2: Update `internal/router/management_router.go` — add permission routes + middleware to all routes**

```go
func registerManagementRoutes(v1 *gin.RouterGroup, h *Handlers, userRepo *rbac.UserRepo) {
	// 权限管理
	permissions := v1.Group("/permissions")
	{
		permissions.GET("", rbac.RequirePermission("role:read"), h.Permission.ListPermissions)
	}

	// 角色权限
	v1.GET("/roles/:rid/permissions", rbac.RequirePermission("role:read"), h.Permission.GetRolePermissions)
	v1.PUT("/roles/:rid/permissions", rbac.RequirePermission("role:permission"), h.Permission.SetRolePermissions)
	v1.GET("/roles/:rid/object-permissions/:type", rbac.RequirePermission("role:read"), h.Permission.GetRoleObjectPermissions)
	v1.PUT("/roles/:rid/object-permissions/:type", rbac.RequirePermission("role:permission"), h.Permission.SetRoleObjectPermissions)

	// 用户角色
	v1.PUT("/users/:uid/roles", rbac.RequirePermission("user:write"), h.User.SetRoles)
	v1.GET("/users/:uid/roles", rbac.RequirePermission("user:read"), h.User.GetRoles)

	// 当前用户权限
	v1.GET("/me/permissions", h.Permission.GetUserPermissions)

	// 集合管理（原有路由 + 权限中间件）
	collections := v1.Group("/collections")
	{
		collections.GET("", rbac.RequirePermission("collection:read"), h.Collection.List)
		collections.POST("", rbac.RequirePermission("collection:write"), h.Collection.Create)
		collections.GET("/:cid", rbac.RequirePermission("collection:read"), h.Collection.Get)
		collections.PUT("/:cid", rbac.RequirePermission("collection:write"), h.Collection.Update)
		collections.DELETE("/:cid", rbac.RequirePermission("collection:write"), h.Collection.Delete)

		collections.POST("/:cid/fields", rbac.RequirePermission("collection:write"), h.Field.Add)
		collections.GET("/:cid/fields/:fid", rbac.RequirePermission("collection:read"), h.Field.Get)
		collections.PUT("/:cid/fields/:fid", rbac.RequirePermission("collection:write"), h.Field.Update)
		collections.DELETE("/:cid/fields/:fid", rbac.RequirePermission("collection:write"), h.Field.Delete)
	}

	// 页面管理
	pages := v1.Group("/pages")
	{
		pages.GET("", rbac.RequirePermission("page:read"), h.Page.List)
		pages.POST("", rbac.RequirePermission("page:write"), h.Page.Create)
		pages.GET("/:pageId", rbac.RequirePermission("page:read"), h.Page.Get)
		pages.PUT("/:pageId", rbac.RequirePermission("page:write"), h.Page.Update)
		pages.DELETE("/:pageId", rbac.RequirePermission("page:write"), h.Page.Delete)
		pages.GET("/:pageId/draft", rbac.RequirePermission("page:write"), h.Page.GetDraft)
		pages.PUT("/:pageId/draft", rbac.RequirePermission("page:write"), h.Page.SaveDraft)
		pages.POST("/:pageId/publish", rbac.RequirePermission("page:write"), h.Page.Publish)
	}

	// 用户管理
	users := v1.Group("/users")
	{
		users.GET("", rbac.RequirePermission("user:read"), h.User.List)
		users.POST("", rbac.RequirePermission("user:write"), h.User.Create)
		users.GET("/:uid", rbac.RequirePermission("user:read"), h.User.Get)
		users.PUT("/:uid", rbac.RequirePermission("user:write"), h.User.Update)
		users.DELETE("/:uid", rbac.RequirePermission("user:write"), h.User.Delete)
	}

	// 角色管理
	roles := v1.Group("/roles")
	{
		roles.GET("", rbac.RequirePermission("role:read"), h.Role.List)
		roles.POST("", rbac.RequirePermission("role:write"), h.Role.Create)
		roles.GET("/:rid", rbac.RequirePermission("role:read"), h.Role.Get)
		roles.PUT("/:rid", rbac.RequirePermission("role:write"), h.Role.Update)
		roles.DELETE("/:rid", rbac.RequirePermission("role:write"), h.Role.Delete)
	}

	// 组织管理
	orgs := v1.Group("/organizations")
	{
		orgs.GET("", rbac.RequirePermission("org:read"), h.Org.List)
		orgs.POST("", rbac.RequirePermission("org:write"), h.Org.Create)
		orgs.GET("/:oid", rbac.RequirePermission("org:read"), h.Org.Get)
		orgs.PUT("/:oid", rbac.RequirePermission("org:write"), h.Org.Update)
		orgs.DELETE("/:oid", rbac.RequirePermission("org:write"), h.Org.Delete)
	}

	// 菜单管理
	menus := v1.Group("/menus")
	{
		menus.GET("", rbac.RequirePermission("menu:read"), h.Menu.List)
		menus.POST("", rbac.RequirePermission("menu:write"), h.Menu.Create)
		menus.GET("/:mid", rbac.RequirePermission("menu:read"), h.Menu.Get)
		menus.PUT("/:mid", rbac.RequirePermission("menu:write"), h.Menu.Update)
		menus.DELETE("/:mid", rbac.RequirePermission("menu:write"), h.Menu.Delete)
	}

	// 流程定义
	workflows := v1.Group("/workflows")
	{
		workflows.GET("", rbac.RequirePermission("workflow:read"), h.Workflow.ListDefs)
		workflows.POST("", rbac.RequirePermission("workflow:write"), h.Workflow.CreateDef)
		workflows.GET("/:wid", rbac.RequirePermission("workflow:read"), h.Workflow.GetDef)
		workflows.PUT("/:wid", rbac.RequirePermission("workflow:write"), h.Workflow.UpdateDef)
		workflows.DELETE("/:wid", rbac.RequirePermission("workflow:write"), h.Workflow.DeleteDef)
		workflows.GET("/:wid/definition", rbac.RequirePermission("workflow:read"), h.Workflow.GetDefinition)
		workflows.PUT("/:wid/definition", rbac.RequirePermission("workflow:write"), h.Workflow.SaveDefinition)
		workflows.POST("/:wid/publish", rbac.RequirePermission("workflow:write"), h.Workflow.PublishDef)
		workflows.POST("/:wid/instances", rbac.RequirePermission("instance:write"), h.Workflow.StartInstance)
	}

	// 流程实例
	workflowInstances := v1.Group("/workflow-instances")
	{
		workflowInstances.GET("", rbac.RequirePermission("instance:read"), h.Workflow.ListInstances)
		workflowInstances.GET("/:iid", rbac.RequirePermission("instance:read"), h.Workflow.GetInstance)
		workflowInstances.POST("/:iid/cancel", rbac.RequirePermission("instance:write"), h.Workflow.CancelInstance)
	}

	// 流程任务
	workflowTasks := v1.Group("/workflow-tasks")
	{
		workflowTasks.GET("", rbac.RequirePermission("task:read"), h.Workflow.MyTasks)
		workflowTasks.GET("/:tid", rbac.RequirePermission("task:read"), h.Workflow.GetTask)
		workflowTasks.POST("/:tid/approve", rbac.RequirePermission("task:approve"), h.Workflow.ApproveTask)
		workflowTasks.POST("/:tid/reject", rbac.RequirePermission("task:approve"), h.Workflow.RejectTask)
	}

	// 数据源
	ds := v1.Group("/datasources")
	{
		ds.GET("", rbac.RequirePermission("datasource:read"), h.DataSource.List)
		ds.POST("", rbac.RequirePermission("datasource:write"), h.DataSource.Create)
		ds.GET("/:id", rbac.RequirePermission("datasource:read"), h.DataSource.Get)
		ds.PUT("/:id", rbac.RequirePermission("datasource:write"), h.DataSource.Update)
		ds.DELETE("/:id", rbac.RequirePermission("datasource:write"), h.DataSource.Delete)
		ds.POST("/:id/test", rbac.RequirePermission("datasource:write"), h.DataSource.Test)
		ds.GET("/:id/tables", rbac.RequirePermission("datasource:read"), h.DataSource.Tables)
		ds.GET("/:id/tables/:tname/columns", rbac.RequirePermission("datasource:read"), h.DataSource.Columns)
	}

	// 公告管理
	announcements := v1.Group("/announcements")
	{
		announcements.GET("", rbac.RequirePermission("announcement:read"), h.Announcement.List)
		announcements.POST("", rbac.RequirePermission("announcement:write"), h.Announcement.Create)
		announcements.PUT("/:id", rbac.RequirePermission("announcement:write"), h.Announcement.Update)
		announcements.DELETE("/:id", rbac.RequirePermission("announcement:write"), h.Announcement.Delete)
		announcements.GET("/latest", rbac.RequirePermission("announcement:read"), h.Announcement.GetLatest)
	}
}
```

- [ ] **Step 3: Update `cmd/server/main.go` — wire dependencies**

```go
// After existing repo creations:
permRepo := rbac.NewPermissionRepo(db)
userRoleRepo := rbac.NewUserRoleRepo(db)
permH := rbac.NewPermissionHandler(permRepo, roleRepo)

// Update UserHandler to accept userRoleRepo
userH := rbac.NewUserHandler(userRepo, userRoleRepo)

// In Handlers struct:
r := router.Setup(&router.Handlers{
    // ... existing ...
    Permission: permH,
}, cfg, userRepo, permRepo) // pass permRepo for data middleware
```

Update router.Setup signature to accept `*rbac.PermissionRepo` and pass it to data routes.

- [ ] **Step 4: Update `internal/router/router.go` — Setup function accepts PermissionRepo and injects it into data routes**

```go
func Setup(h *Handlers, cfg *baas.Config, userRepo *rbac.UserRepo, permRepo *rbac.PermissionRepo) *gin.Engine {
    // ... inside the /data route group:
    data := v1.Group("/data/:collection_slug")
    data.Use(rbac.AuthMiddleware(userRepo, cfg))
    {
        data.GET("", rbac.RequireDataPermission(permRepo, "read"), h.Data.List)
        data.POST("", rbac.RequireDataPermission(permRepo, "write"), h.Data.Create)
        data.GET("/:id", rbac.RequireDataPermission(permRepo, "read"), h.Data.Get)
        data.PUT("/:id", rbac.RequireDataPermission(permRepo, "write"), h.Data.Update)
        data.DELETE("/:id", rbac.RequireDataPermission(permRepo, "write"), h.Data.Delete)
    }
}
```

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: wire up permission middleware and routes"
```

---

### Task 6: Frontend — Auth Store + API Calls

**Files:**
- Modify: `frontend/src/stores/auth.ts`, `frontend/src/api/index.ts`

- [ ] **Step 1: Update `frontend/src/stores/auth.ts` — add permissions + roles + hasPermission**

```typescript
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface UserInfo {
  id: number
  username: string
  email: string
  display_name: string
  organization_id: number | null
  status: string
  roles?: any[]
  created_at: string
  updated_at: string
}

export const useAuthStore = defineStore('auth', () => {
  const initToken = localStorage.getItem('token') || sessionStorage.getItem('token') || ''
  const token = ref<string>(initToken)
  const user = ref<UserInfo | null>(null)
  const remembered = ref(!!localStorage.getItem('token'))
  const permissions = ref<string[]>([])
  const roles = ref<any[]>([])

  const isLoggedIn = computed(() => !!token.value && !!user.value)

  function hasPermission(code: string): boolean {
    return permissions.value.includes(code)
  }

  function setAuth(t: string, u: UserInfo, perms?: string[], rem?: boolean) {
    token.value = t
    user.value = u
    if (perms) permissions.value = perms
    const remember = rem !== undefined ? rem : !!localStorage.getItem('token')
    remembered.value = remember
    if (remember) {
      localStorage.setItem('token', t)
      sessionStorage.removeItem('token')
    } else {
      sessionStorage.setItem('token', t)
      localStorage.removeItem('token')
    }
  }

  function setPermissions(perms: string[]) {
    permissions.value = perms
  }

  function setRoles(r: any[]) {
    roles.value = r
  }

  function clearAuth() {
    token.value = ''
    user.value = null
    permissions.value = []
    roles.value = []
    remembered.value = false
    localStorage.removeItem('token')
    sessionStorage.removeItem('token')
  }

  return {
    token, user, remembered, permissions, roles,
    isLoggedIn, hasPermission,
    setAuth, setPermissions, setRoles, clearAuth,
  }
})
```

- [ ] **Step 2: Add permission API calls to `frontend/src/api/index.ts`**

```typescript
// ==================== 权限管理 ====================

export function listPermissions() {
  return api.get('/permissions').then(r => r.data)
}

export function getRolePermissions(roleId: number) {
  return api.get(`/roles/${roleId}/permissions`).then(r => r.data)
}

export function setRolePermissions(roleId: number, codes: string[]) {
  return api.put(`/roles/${roleId}/permissions`, { codes }).then(r => r.data)
}

export function getRoleObjectPermissions(roleId: number, objectType: string) {
  return api.get(`/roles/${roleId}/object-permissions/${objectType}`).then(r => r.data)
}

export function setRoleObjectPermissions(roleId: number, objectType: string, permissions: { object_identifier: string; action: string }[]) {
  return api.put(`/roles/${roleId}/object-permissions/${objectType}`, { permissions }).then(r => r.data)
}

export function getUserPermissions() {
  return api.get('/me/permissions').then(r => r.data)
}

// ==================== 用户角色 ====================

export function setUserRoles(userId: number, roleIds: number[]) {
  return api.put(`/users/${userId}/roles`, { role_ids: roleIds }).then(r => r.data)
}

export function getUserRoles(userId: number) {
  return api.get(`/users/${userId}/roles`).then(r => r.data)
}
```

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "feat: add permission store and API calls"
```

---

### Task 7: Frontend — RoleList Permission Panel

**Files:**
- Modify: `frontend/src/pages/RoleList.vue`
- Also update UserHandler on backend to support getting all roles for user assignment

- [ ] **Step 1: Add `SetRoles` and `GetRoles` to User handler**

In `internal/rbac/user_handler.go`, add:

```go
// SetRoles 设置用户角色 PUT /api/v1/users/:uid/roles
func (h *UserHandler) SetRoles(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	var req struct {
		RoleIDs []uint `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if err := h.userRoleRepo.SetUserRoles(uint(id), req.RoleIDs); err != nil {
		httpresp.RespondError(c, appErr.Internal("设置用户角色失败"))
		return
	}
	httpresp.Success(c, req.RoleIDs)
}

// GetRoles 获取用户角色 GET /api/v1/users/:uid/roles
func (h *UserHandler) GetRoles(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	roles, err := h.userRoleRepo.GetUserRolesWithDetails(uint(id))
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取用户角色失败"))
		return
	}
	httpresp.Success(c, roles)
}
```

Also update `UserHandler` struct to include `userRoleRepo`:

```go
type UserHandler struct {
	userRepo     *UserRepo
	userRoleRepo *UserRoleRepo
}
```

Update constructor:

```go
func NewUserHandler(userRepo *UserRepo, userRoleRepo *UserRoleRepo) *UserHandler {
	return &UserHandler{
		userRepo:     userRepo,
		userRoleRepo: userRoleRepo,
	}
}
```

- [ ] **Step 2: Update `RoleList.vue` — add permission assignment dialog**

The updated RoleList.vue will have:
- Same role list table (unchanged)
- Edit dialog now has tabs: 基本信息 / 权限分配
- Permission tab shows grouped permissions by module with checkboxes
- Collection object permissions section (shown when collection:write is unchecked)
- Save saves both role info and permissions

See full implementation in the code file.

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "feat: add role permission assignment panel"
```

---

### Task 8: Frontend — UserList Role Selection

**Files:**
- Modify: `frontend/src/pages/UserList.vue`

- [ ] **Step 1: Update `UserList.vue` — add multi-select role picker in edit dialog**

```vue
<script setup lang="ts">
// ... existing imports ...
import { listRoles, listUsers, createUser, updateUser, deleteUser, getUserRoles, setUserRoles } from '../api'

// 角色列表
const allRoles = ref<any[]>([])
const selectedRoleIds = ref<number[]>([])

// Fetch roles for the picker
async function fetchAllRoles() {
  try {
    const resp = await listRoles()
    allRoles.value = resp.data || []
  } catch { allRoles.value = [] }
}

// Override openCreate to also fetch roles
function openCreate() {
  // ... existing ...
  selectedRoleIds.value = []
  fetchAllRoles()
}

// Override openEdit to load user's roles
async function openEdit(user: any) {
  // ... existing form setup ...
  fetchAllRoles()
  try {
    const resp = await getUserRoles(user.id)
    selectedRoleIds.value = (resp.data || []).map((r: any) => r.id)
  } catch {
    selectedRoleIds.value = []
  }
}

// Override handleSave to save roles
async function handleSave() {
  // ... existing save logic ...
  if (editingUser.value) {
    // After updating user info
    await setUserRoles(editingUser.value.id, selectedRoleIds.value)
  }
}
</script>

<template>
  <!-- In the edit dialog, after existing form items -->
  <el-form-item label="角色">
    <el-select v-model="selectedRoleIds" multiple style="width:100%" placeholder="选择角色（多选）">
      <el-option v-for="role in allRoles" :key="role.id" :label="role.name" :value="role.id" />
    </el-select>
  </el-form-item>
</template>
```

- [ ] **Step 2: Commit**

```bash
git add -A
git commit -m "feat: add role selection to user edit dialog"
```

---

### Task 9: Frontend — MainLayout Menu Refactor + Router Guard

**Files:**
- Modify: `frontend/src/layouts/MainLayout.vue`, `frontend/src/router/index.ts`

- [ ] **Step 1: Update `MainLayout.vue` — remove hardcoded menus, render from API**

Replace the entire `<script setup>` and `<template>` navigation sections:

Script changes:
- Remove `devMenuItems` and `adminMenuItems` constants
- Add `permission_code` support in menu rendering
- `is_header` renders as group label
- Add a `hasPermission` check in icon map/data (though menu data is already filtered by backend)

Template changes:
- Replace the three sections (top/动态/开发/系统管理) with a single loop over `dynamicMenus`
- `nav-group-label` rendered when `menu.is_header`
- Regular items rendered as before

- [ ] **Step 2: Update `frontend/src/router/index.ts` — add permission guard**

```typescript
// router.beforeEach — add permission check after auth check
router.beforeEach(async (to, _from, next) => {
  const token = localStorage.getItem('token') || sessionStorage.getItem('token')

  if (to.meta.requiresAuth) {
    if (!token) {
      next({ path: '/login', query: { redirect: to.fullPath } })
      return
    }

    const { useAuthStore } = await import('../stores/auth')
    const authStore = useAuthStore()
    if (!authStore.user) {
      try {
        const { getMe } = await import('../api')
        const resp = await getMe()
        // Backend now returns permissions in auth/me response
        authStore.setAuth(token, resp.data.user, resp.data.permissions)
      } catch {
        localStorage.removeItem('token')
        next({ path: '/login', query: { redirect: to.fullPath } })
        return
      }
    }

    // Permission check
    if (to.meta.permission && !authStore.hasPermission(to.meta.permission)) {
      ElMessage.warning('无权限访问该页面')
      next('/home')
      return
    }
  }

  if (to.meta.guest && token) {
    next('/home')
    return
  }

  next()
})
```

Add `permission` to each route's `meta`:

```typescript
{ path: '/collections', ..., meta: { requiresAuth: true, permission: 'collection:read' } },
{ path: '/users', ..., meta: { requiresAuth: true, permission: 'user:read' } },
{ path: '/roles', ..., meta: { requiresAuth: true, permission: 'role:read' } },
{ path: '/orgs', ..., meta: { requiresAuth: true, permission: 'org:read' } },
{ path: '/menus', ..., meta: { requiresAuth: true, permission: 'menu:read' } },
{ path: '/pages', ..., meta: { requiresAuth: true, permission: 'page:read' } },
// etc.
```

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "feat: refactor sidebar to use API menus with permission filter"
```
