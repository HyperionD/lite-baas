# AGENTS.md

# 技术规范
## 编码与架构原则
- 分析问题、架构、模块组合时，遵循「第一性原理」
- 编码时，遵循 DRY、KISS、SOLID、YAGNI 原则
- 单个类/函数/文件超过 500 行，识别、分解、分离

## Project: lite-baas

A low-code BaaS platform for building internal data-management tools — define data collections via UI, generate CRUD APIs automatically, compose app pages with a drag-and-drop DSL builder. Ships as a single Go binary with embedded Vue 3 frontend.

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

---

## Directory Layout

```
lite-baas/
  cmd/server/main.go          # Entry point: config → DB → repos → handlers → router → Run
  internal/
    config/config.go           # Env-var config (PORT, DB_PATH, JWT_SECRET, …)
    database/
      database.go              # Init SQLite, WAL, foreign_keys, migrations, seed
      migration.go             # Explicit DDL (NO GORM — raw CREATE TABLE IF NOT EXISTS)
      tables.go                # System table name constants
      seed.go                  # Default admin user (admin / admin123)
    models/                    # Plain structs (User, Page, Collection, Field, DSL, Menu, …)
    repository/                # SQL access layer — squirrel builder + db.QueryRow/Exec
      user_repo.go, collection_repo.go, field_repo.go, page_repo.go, menu_repo.go, …
    handler/
      auth_handler.go          # Login, Register, Me, RefreshToken
      collection_handler.go    # Collection CRUD
      field_handler.go         # Field CRUD (nested under collections)
      dynamic_handler.go       # Generic CRUD for user-defined collections
      dynamic_crud.go          # Dynamic SQL CRUD engine
      page_handler.go          # Page + DSL (draft/publish)
      user_handler.go, role_handler.go, org_handler.go, menu_handler.go
      response.go              # envelope{data, error, meta} + Success/Created/RespondError
      schema_ddl.go            # DDL generation from collection/field definitions
      dsl_resolver.go          # DSL resolution for page rendering
      dsl_validator.go         # DSL validation
      binding_parser.go        # Request binding utilities
    middleware/
      auth.go                  # JWT Bearer extraction + user load
      middleware.go            # Logger, CORS
    router/
      router.go                # Gin engine setup, public + authed + app + data route groups
      management_router.go     # /api/v1/collections, /pages, /users, /roles, /orgs, /menus
    frontend/frontend.go       # //go:embed dist/* → embedded SPA fileserver
  pkg/
    errors/errors.go           # AppError type: NotFound, BadRequest, ValidationError, Conflict, Internal, Unauthorized, Forbidden
    filter/parser.go           # Django-style query param parser: ?field__gte=val&sort=-field&page=1&page_size=20
    pagination/pagination.go   # Pagination helpers
    dbutil/tx.go, scanner.go   # Transaction + scan utilities
  frontend/                    # Vue 3 SPA (separate npm project)
    src/
      main.ts                  # App bootstrap: Vue → ElementPlus → Pinia → Router
      App.vue                  # Root: MainLayout for authed routes, raw router-view for login
      router/index.ts          # Hash-mode routes + beforeEach auth guard
      api/index.ts             # Axios instance + all API functions
      stores/auth.ts, tabs.ts  # Pinia stores
      pages/                   # Page components (LoginPage, CollectionManagement, PageBuilder, …)
      components/
        registry.ts            # Widget registry: table, form, chart, statistic, button
        ComponentRenderer.vue  # Dynamic component resolver
        widgets/               # Widget + WidgetEditor pairs (Table, Form, Chart, Statistic, Button)
      layouts/MainLayout.vue   # Sidebar + header + content layout
      composables/useEventBus.ts
      utils/canvas.ts
      styles/global.css        # CSS custom properties theme + resets
  data/                        # SQLite DB files (gitignored)
  bin/                         # Build output (gitignored)
  Makefile
```

---

## Architecture

### Data Flow

```
User (browser)
  → Vue SPA (Element Plus)
    → Axios → /api/v1/*
      → Gin router → AuthMiddleware (JWT)
        → Handler → Repository (squirrel SQL) → SQLite
```

### Collection System (core abstraction)

Users define **Collections** (data tables) with **Fields**. The system:
1. Creates a physical SQLite table from the field definitions (`schema_ddl.go`)
2. Provides generic CRUD at `/api/v1/data/:collection_slug` via `dynamic_crud.go`
3. Column names are generated from field names (sanitized, quoted for SQLite)

### Page Builder (DSL system)

Pages store layout as JSON DSL (draft + published). Components are:
- `table` — data table bound to a collection
- `form` — create/edit form bound to a collection
- `chart` — data visualization
- `statistic` — summary stat card
- `button` — action trigger with event system
- `dialog` — (planned, see `DIALOG_COMPONENT_DESIGN.md`)

Each component has a **widget** (runtime render) and an **editor** (builder config panel).

### Event System

DSL pages support inter-component events. Events are defined in `PageDSL.Events[]` with named `EventAction`s targeting components (`reload`, `refresh`, `toggle`, `setProp`, `emit`, `openDialog`).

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
| Authed management | `/api/v1/*` (collections, pages, users, roles, orgs, menus) | JWT |
| App rendering | `/api/v1/app/pages/:slug` | JWT |
| Data CRUD | `/api/v1/data/:collection_slug` | JWT |
| User menu | `/api/v1/me/menus` | JWT |

### Query Filtering (Django-style)

`?field__gte=10&field__contains=hello&field__in=1,2,3&sort=-created_at&page=1&page_size=20`

Supported operators: `eq`, `neq`, `gt`, `gte`, `lt`, `lte`, `contains`, `startswith`, `endswith`, `in`, `isnull`.

---

## Build & Run

```bash
# Development (separate processes)
make run           # Go server at :8080
make frontend-dev  # Vite dev server at :5173

# Production (single binary)
make build         # npm build + go build → bin/lite-baas
make serve         # build + ./bin/lite-baas

# Clean
make clean         # rm -rf bin/ data/ internal/frontend/dist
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

## Coding Conventions

### Go
- **No ORM** — raw SQL via `database/sql` + `squirrel` query builder
- **No GORM** — tables created with explicit DDL in `migration.go`
- Models are plain structs in `internal/models/`, with JSON + binding tags
- Repositories take `*sql.DB`, return models, use `squirrel` for query construction
- Handlers take repos via constructor injection; wire-up in `main.go`
- Errors: use `pkg/errors` factory functions, never `errors.New` / `fmt.Errorf` for HTTP-facing errors
- Logging: `log.Printf` with `[component]` prefix
- Context keys: `middleware.CtxUserID`, `CtxUsername`, `CtxOrgID`
- SQLite `db.SetMaxOpenConns(1)` — single writer, WAL mode for concurrent reads

### TypeScript / Vue
- Composition API with `<script setup lang="ts">`
- Pinia stores with `defineStore('name', () => { … })` (setup syntax)
- Axios instance: base URL `/api/v1`, interceptor injects token from localStorage
- Routes: hash mode (`createWebHashHistory`)
- Auth guard in `router.beforeEach`: checks token, fetches `/auth/me` if user not loaded
- Lazy-loaded pages via `() => import('…')`
- Chinese locale for Element Plus

---

## Key Patterns

### Adding a new widget type
1. Add to `frontend/src/components/registry.ts` (type, name, icon, defaultProps, defaultGrid, widget, editor)
2. Create `WidgetNameWidget.vue` + `WidgetNameWidgetEditor.vue` in `widgets/`
3. Export both from `widgets/index.ts`
4. No backend changes needed — DSL stores props as `map[string]any`

### Adding a new system entity
1. Define model in `internal/models/`
2. Create repository in `internal/repository/`
3. Create handler in `internal/handler/`
4. Register route in `internal/router/management_router.go`
5. Add to `Handlers` struct in `router.go`
6. Wire in `cmd/server/main.go`

### DDL for user-defined collections
- Handled by `schema_ddl.go` — generates `CREATE TABLE` from field definitions
- Rebuilds happen via DDL alter logic when fields change
- Dynamic CRUD uses `database/sql` with quoted identifiers (`"column_name"` for SQLite)

---

## Current State

- Dialog component is implemented: `DialogWidget.vue`, `DialogWidgetEditor.vue`, `DialogOverlay.vue`
- Event actions `openDialog` / `closeDialog` are supported in both PageBuilder and runtime event bus
