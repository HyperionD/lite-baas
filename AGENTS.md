# AGENTS.md

# 技术规范
## 编码与架构原则
- 分析问题、架构、模块组合时，遵循「第一性原理」
- 编码时，遵循 DRY、KISS、SOLID、YAGNI 原则
- 单个类/函数/文件超过 500 行，识别、分解、分离
- 所有错误信息应该在前端明确的反馈给用户，不要静默处理

###  编码执行
- 每次在更改代码前新建一个分支，切换到该分支更改代码，更改完成后提交代码，提示用户是否将代码合并到主分支
- 先想清楚再写代码

## Project: lite-baas

A low-code BaaS platform for building internal data-management tools — define data collections via UI, generate CRUD APIs automatically, compose app pages with a drag-and-drop DSL builder, and orchestrate approval workflows. Ships as a single Go binary with embedded Vue 3 frontend.

---

## Stack

| Layer | Technology |
|-------|-----------|
| **Backend** | Go 1.25, [Gin](https://github.com/gin-gonic/gin), `database/sql` |
| **Database** | SQLite via `github.com/mattn/go-sqlite3` (WAL mode, foreign keys on) |
| **Auth** | JWT (HS256 via `golang.org/x/crypto` bcrypt + `github.com/golang-jwt/jwt/v5`) |
| **Frontend** | Vue 3 (Composition API, `<script setup>`), TypeScript 6, Vite 8 |
| **UI Library** | Element Plus 2 (Chinese locale) |
| **State** | Pinia 3 |
| **Query builder** | `github.com/Masterminds/squirrel` |
| **Icons** | `@element-plus/icons-vue` |
| **Flow chart** | `@logicflow/core` + `@logicflow/extension` (workflow designer, instance viewer) |
| **Charts** | Via widget system (Chart.js-based) |

---

## Architecture

### Backend Package Layout

```
internal/
├── baas/          — Core BaaS: collections, fields, dynamic CRUD, announcements, config, middleware, frontend embedding
├── appdev/        — App development: pages (DSL), menus
├── rbac/          — RBAC: users, roles, orgs, auth (JWT), seed data
├── datasource/    — External data sources: MySQL/PostgreSQL/DM connection management
├── workflow/      — Workflow engine: definitions, instances, tasks, approval/rejection
├── router/        — Gin router setup, route registration (router.go, management_router.go)
└── cmd/server/    — Entry point: wire up all dependencies, run server
```

### Data Flow

```
User (browser)
  → Vue SPA (Element Plus, glassmorphism light theme)
    → Axios → /api/v1/*
      → Gin router → AuthMiddleware (JWT)
        → Handler → Repository (squirrel SQL) → SQLite
```

### Collection System (core abstraction)

Users define **Collections** (data tables) with **Fields**. The system:
1. Creates a physical SQLite table from the field definitions (`schema_ddl.go`)
2. Provides generic CRUD at `/api/v1/data/:collection_slug` via `dynamic_crud.go`
3. Column names are generated from field names (sanitized, quoted for SQLite)
4. Supports system fields: `id`, `created_at`, `updated_at`

### Page Builder (DSL system)

Pages store layout as JSON DSL (draft + published). Components:
- `table` — data table bound to a collection
- `form` — create/edit form bound to a collection
- `chart` — data visualization
- `statistic` — summary stat card
- `button` — action trigger with event system
- `dialog` — modal dialog container
- `workflowApprove` — workflow approval widget

Each component has a **widget** (runtime render) and an **editor** (builder config panel). Components are registered in `frontend/src/components/registry.ts`.

### Event System

DSL pages support inter-component events. Events are defined in `PageDSL.Events[]` with `EventAction`s:
- `reload` / `refresh` — reload component data
- `toggle` — toggle visibility
- `setProp` — set component property
- `emit` — emit custom event
- `openDialog` / `closeDialog` — dialog management
- `startWorkflow` — start a workflow from form data
- `approveTask` / `rejectTask` — approve/reject workflow task

### Workflow Engine

Full approval workflow system:
- Visual flow designer (`WorkflowDesigner.vue`) using LogicFlow
- Workflow definitions with versioning (draft / published)
- Process instances with task assignment and tracking
- Approval/rejection with comments
- Timeline view of task history per instance

### Announcement Module

System announcements with CRUD management:
- Backend: `internal/baas/announcement_repo.go`, `announcement_handler.go`
- Frontend: `AnnouncementList.vue` (management), `HomePage.vue` (display)
- API: `GET/POST/PUT/DELETE /api/v1/announcements`, `GET /announcements/latest`

### Homepage Dashboard

System homepage at `/home`:
- Pending workflow tasks with inline approval dialog
- Latest system announcements
- Statistics overview (tasks count, collections, pages)
- Accessible from sidebar top item; closed tabs fallback navigation

---

## API Conventions

### Response Envelope

```json
{ "data": …, "error": { "code": "…", "message": "…", "details": … }, "meta": … }
```

Error codes: `NOT_FOUND`, `BAD_REQUEST`, `VALIDATION_ERROR`, `CONFLICT`, `UNAUTHORIZED`, `FORBIDDEN`, `INTERNAL_ERROR`.

### Route Structure

| Group | Prefix | Auth |
|-------|--------|------|
| Public auth | `/api/v1/auth` | None |
| Management | `/api/v1/*` (collections, pages, users, roles, orgs, menus, datasources, announcements, workflows, workflow-instances, workflow-tasks) | JWT |
| App rendering | `/api/v1/app/pages/:slug` | JWT |
| Data CRUD | `/api/v1/data/:collection_slug` | JWT |
| User menu | `/api/v1/me/menus` | JWT |
| License | `/api/v1/license` | JWT |

### Query Filtering (Django-style)

`?field__gte=10&field__contains=hello&field__in=1,2,3&sort=-created_at&page=1&page_size=20`

Supported operators: `eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `startswith`, `endswith`, `in`, `isnull`.

---

## Frontend Pages

| Route | Page | Description |
|-------|------|-------------|
| `/home` | `HomePage.vue` | Dashboard: tasks, announcements, stats |
| `/login` | `LoginPage.vue` | Login with glassmorphism card |
| `/collections` | `CollectionManagement.vue` | Data table management (dual-panel) |
| `/pages` | `PageList.vue` | App page list (card grid) |
| `/pages/:id/builder` | `PageBuilder.vue` | Drag-and-drop page builder |
| `/app/:slug` | `AppPage.vue` | Rendered app page |
| `/app/:slug/preview` | `AppPagePreview.vue` | Preview mode |
| `/users` | `UserList.vue` | User CRUD |
| `/roles` | `RoleList.vue` | Role CRUD |
| `/orgs` | `OrgList.vue` | Organization CRUD |
| `/menus` | `MenuManagement.vue` | Dynamic menu management (tree) |
| `/datasources` | `DataSourceManagement.vue` | External data source management |
| `/announcements` | `AnnouncementList.vue` | System announcement management |
| `/workflows` | `WorkflowList.vue` | Workflow definition list |
| `/workflows/:id/designer` | `WorkflowDesigner.vue` | Visual workflow designer (LogicFlow) |
| `/workflow-tasks` | `WorkflowTasks.vue` | My pending task list |
| `/workflow-instances` | `WorkflowInstances.vue` | Workflow instance list |
| `/workflow-instances/:id` | `WorkflowInstanceDetail.vue` | Instance detail with flowchart + timeline |

---

## Build & Run

```bash
# Development (separate processes)
make run           # Go server at :8080
make frontend-dev  # Vite dev server at :5173 (from frontend/)

# Production (single binary)
make build         # npm build → copy dist → go build → bin/lite-baas
make serve         # build + ./bin/lite-baas

# Clean
make clean         # rm -rf bin/ data/ internal/baas/dist

# Individual
make frontend      # just npm run build
```

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server listen port |
| `DB_PATH` | `data/lite-baas.db` | SQLite file path |
| `JWT_SECRET` | (hardcoded default) | JWT signing key |
| `JWT_EXPIRE_HOURS` | `24` | Token TTL |
| `BCRYPT_COST` | `10` | Password hash cost |
| `LOG_MODE` | `dev` | `dev` or `prod` |

### Default Admin

Username: `admin`, Password: `admin123` (seeded on first run if users table is empty).

---

## Design System (Light Glassmorphism)

### CSS Architecture

- **Global tokens**: `frontend/src/styles/global.css` — CSS custom properties for glassmorphism, brand colors, spacing, typography, Element Plus theme overrides
- **Unified page layout**: `.page-container` wrapper (padding 12px, flex column), `.page-header` (actions right-aligned), `.page-body` (flex: 1 for tables)
- **Page-specific**: scoped `<style>` in each `.vue` file, minimal overrides

### Theme

| Token | Value | Usage |
|-------|-------|-------|
| `--baas-primary` | `#6366F1` | Indigo brand accent |
| `--glass-bg` | `rgba(255,255,255,0.85)` | Card/surface backgrounds |
| `--glass-blur` | `blur(16px)` | Frosted glass effect |
| `--glass-border` | `1px solid rgba(0,0,0,0.06)` | Subtle card borders |
| `--glass-shadow` | layered soft shadow | Card elevation |
| `--baas-text-primary` | `#0F172A` | Main text color |

### Key Layout Rules

- Sidebar: glass panel `rgba(255,255,255,0.75)` + blur(20px), 240px width
- Header: `rgba(255,255,255,0.70)` + blur(20px), 44px height
- Tab bar: `rgba(255,255,255,0.50)` + blur(12px), 38px height
- Content padding: 8px (global) + 12px (per page) = ~20px per side total
- Border-radius: base 8px, large 10px, small 6px
- `/home` route does NOT create a tab in the tab bar

### Sidebar Menu Structure

```
首页（置顶，无分类）
[动态自定义菜单]（无分类，与首页平级）
── 开发 ──
数据表管理, 应用开发, 流程管理, 流程实例, 我的待办, 菜单管理, 数据源管理
── 系统管理 ──
用户管理, 角色管理, 组织管理, 公告管理
```

---

## Coding Conventions

### Go
- **No ORM** — raw SQL via `database/sql` + `squirrel` query builder
- **No GORM** — tables created with explicit DDL in `migration.go`
- Models are plain structs in their domain package (not a central models dir), with JSON tags
- Repositories take `*sql.DB`, return models, use `squirrel` for query construction
- Handlers take repos via constructor injection; wire-up in `cmd/server/main.go`
- Each domain package has its own: `*_repo.go`, `*_handler.go`, `migration.go`, `models.go`
- Errors: use `pkg/errors` factory functions (`Internal`, `BadRequest`, `NotFound`, `Conflict`, `ValidationError`)
- HTTP responses: use `pkg/httpresp` (`Success`, `SuccessWithMeta`, `RespondError`, `Created`, `NoContent`)
- Logging: `log.Printf` with `[component]` prefix
- Context keys: `baas.CtxUserID`, `CtxUsername`, `CtxOrgID`
- SQLite `db.SetMaxOpenConns(1)` — single writer, WAL mode for concurrent reads
- All `created_at` / `updated_at` use SQLite `datetime('now')` (UTC); frontend converts to Beijing time on display

### TypeScript / Vue
- Composition API with `<script setup lang="ts">`
- Pinia stores with `defineStore('name', () => { … })` (setup syntax)
- Axios instance in `api/index.ts`: base URL `/api/v1`, interceptor injects token from localStorage, 401 → redirect login
- Routes: hash mode (`createWebHashHistory`)
- Auth guard in `router.beforeEach`: checks token, fetches `/auth/me` if user not loaded
- Lazy-loaded pages via `() => import('…')`
- Chinese locale for Element Plus
- Shared time formatting in `utils/time.ts`: `formatTime` (UTC→Beijing `YYYY-MM-DD HH:mm:ss`), `formatValue` (handles ISO strings and Unix timestamps)

---

## Key Patterns

### Adding a new widget type
1. Add to `frontend/src/components/registry.ts` (type, name, icon, defaultProps, defaultGrid, widget, editor)
2. Create `WidgetNameWidget.vue` + `WidgetNameWidgetEditor.vue` in `widgets/`
3. Export both from `widgets/index.ts`
4. No backend changes needed — DSL stores props as `map[string]any`

### Adding a new backend entity
1. Define struct in domain package (e.g., `internal/baas/`)
2. Create repository (`*_repo.go`) with CRUD methods using squirrel
3. Create handler (`*_handler.go`) with Gin handlers using httpresp
4. Add DDL migration to domain's `migration.go`
5. Register route in `internal/router/management_router.go`
6. Add to `Handlers` struct in `internal/router/router.go`
7. Wire in `cmd/server/main.go`

### Adding a new frontend page
1. Create `.vue` file in `frontend/src/pages/` using `.page-container` layout
2. Add route in `frontend/src/router/index.ts`
3. Add sidebar item in `frontend/src/layouts/MainLayout.vue`
4. Add title mapping in `tabs.ts` and `MainLayout.vue` pageTitleMap

### DDL for user-defined collections
- Handled by `schema_ddl.go` — generates `CREATE TABLE` from field definitions
- Rebuilds happen via DDL alter logic when fields change
- Dynamic CRUD uses `database/sql` with quoted identifiers (`"column_name"` for SQLite)
- System fields: `id` (INTEGER PK), `created_at` (TEXT), `updated_at` (TEXT)

---

## Current State

- All core features operational: collections CRUD, page builder with DSL, RBAC, workflow engine, data sources, announcements
- Dialog component: `DialogWidget.vue`, `DialogWidgetEditor.vue`, `DialogOverlay.vue`
- Event actions: `openDialog`, `closeDialog`, `startWorkflow`, `approveTask`, `rejectTask`, `reload`, `refresh`, `toggle`, `setProp`, `emit`
- Homepage dashboard with pending tasks and announcements
- Light glassmorphism design system applied throughout
- Unified page layout (`page-container` pattern) for all admin CRUD pages
- All time fields stored as UTC in SQLite, formatted to Beijing time (UTC+8) on frontend display
