# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 项目概述

lite-baas 是一个 Go 语言开发的低代码 BaaS（Backend as a Service）平台。用户通过管理界面定义数据模型（Collection + Field），系统自动创建 SQLite 数据表并生成完整的 CRUD RESTful API，支持 Django 风格的过滤查询、排序、分页和软删除。

- **后端**: Go 1.21+ / Gin / GORM v2 / SQLite (WAL 模式)
- **前端**: Vue 3 + Element Plus + Vite（独立项目，在 `frontend/` 目录）
- **架构**: handler（含业务逻辑） → repository → models（三层，无独立 service 层）
- **设计理念**: 简单直接——取消冗余抽象层，handler 内聚业务逻辑，中文注释

## 常用命令

```bash
# 设置 Go 环境（当前机器需要）
export PATH=/home/sac01700/go/bin:$PATH
export GOPROXY=https://goproxy.cn,direct

# 下载依赖
go mod tidy

# 编译
go build ./...                        # 检查所有包
go build -o bin/lite-baas cmd/server/main.go

# 启动服务（开发模式）
PORT=8080 DB_PATH=data/lite-baas.db go run cmd/server/main.go

# 使用 Makefile
make build      # 编译二进制
make run        # 下载依赖 + 启动服务
make clean      # 清理编译产物和数据
```

## 项目结构

```
lite-baas/
├── cmd/server/main.go              # 入口：初始化 DB → 创建 handler → 注册路由 → Hydrate 动态路由 → 启动
├── internal/
│   ├── config/config.go            # 环境变量配置（PORT, DB_PATH, LOG_MODE）
│   ├── database/database.go        # SQLite 连接，WAL 模式，系统表自动迁移
│   ├── models/                     # ★ 所有 struct 定义（GORM 模型 + 请求体）
│   │   ├── project.go              #   Project, CreateProjectReq, UpdateProjectReq
│   │   ├── collection.go           #   Collection, CreateCollectionReq, UpdateCollectionReq
│   │   └── field.go                #   Field, CreateFieldReq, UpdateFieldReq
│   ├── repository/                 # 数据访问层，封装 GORM 操作
│   │   ├── project_repo.go
│   │   ├── collection_repo.go
│   │   └── field_repo.go
│   ├── handler/                    # ★ HTTP 处理器 + 业务逻辑（无独立 service 层）
│   │   ├── response.go             #   标准 JSON 响应工具（Success, Created, Error 等）
│   │   ├── project_handler.go      #   项目 CRUD（逻辑内联）
│   │   ├── collection_handler.go   #   集合 CRUD + Schema 管理 + DDL 执行
│   │   ├── field_handler.go        #   字段 CRUD + ALTER TABLE
│   │   ├── schema_ddl.go           #   DDL 生成函数（CREATE/ALTER TABLE）
│   │   ├── dynamic_crud.go         #   ★ 任意用户表通用 CRUD（map-based）
│   │   └── dynamic_handler.go      #   ★ 通用 CRUD HTTP handler 工厂
│   ├── router/
│   │   ├── router.go               #   Gin 引擎 + 管理 API 路由
│   │   ├── management_router.go    #   管理路由注册
│   │   └── dynamic_router.go       #   ★ 动态路由注册（启动恢复 + 运行时热注册）
│   └── middleware/middleware.go     #   CORS + 请求日志
├── pkg/
│   ├── errors/errors.go           # 统一错误类型 AppError（含 HTTP 状态码）
│   ├── pagination/pagination.go   # 分页参数提取 + Meta 结构
│   └── filter/parser.go           # ★ Django 风格查询过滤器（?field__gt=10&field__contains=text）
├── CLAUDE.md
├── Makefile
└── go.mod
```

## 核心机制

### 1. 动态 API 生成流程

用户创建集合时：
1. `collection_handler.go` 接收 Field 定义 → 生成 DDL → `CREATE TABLE p{project_id}_{slug}` → 写入系统表
2. `dynamic_router.go` 热注册 5 条 Gin 路由：`GET/POST /api/v1/data/{project}/{api_slug}` + `GET/PUT/DELETE /api/v1/data/{project}/{api_slug}/:id`
3. `dynamic_handler.go` + `dynamic_crud.go` 接管所有请求，用 `map[string]any` + `db.Table(tableName)` 操作任意用户表

启动时 `dynamic_router.Hydrate()` 从数据库加载所有集合并恢复路由。

### 2. API 设计

| 分类 | 路径前缀 | 用途 | 示例 |
|------|---------|------|------|
| 管理 API | `/api/v1/projects/*` | Admin UI — 管理项目/集合/字段元数据 | `POST /api/v1/projects/1/collections` |
| 数据 API | `/api/v1/data/*` | 自动生成 — 终端用户 CRUD 数据 | `GET /api/v1/data/blog/posts?浏览量__gte=100` |

### 3. 查询语法

数据 API 支持 Django 风格查询参数：
- `?field__eq=val`, `?field__gt=10`, `?field__gte=10`, `?field__lt=100`
- `?field__contains=text`（模糊搜索 LIKE %text%）
- `?field__startswith=prefix`, `?field__endswith=suffix`
- `?field__in=a,b,c`（IN 列表）, `?field__isnull=true`
- `?sort=field` (升序) / `?sort=-field` (降序)
- `?page=1&page_size=20`

所有列名用双引号包裹，支持中文等 Unicode 列名。过滤字段使用白名单验证（基于 Field 定义），防止非法列名注入。

### 4. 用户表结构

每张用户创建的物理表自动包含系统列：
- `id INTEGER PRIMARY KEY AUTOINCREMENT`
- `created_at DATETIME` / `updated_at DATETIME`
- `_deleted_at DATETIME` — 软删除标记。所有查询默认过滤 `_deleted_at IS NULL`
- 物理表名格式：`p{project_id}_{slug}`（为多租户预留隔离）

### 5. Schema 变更策略

- ✅ 添加字段：`ALTER TABLE ADD COLUMN "字段名" TYPE`
- ✅ 删除字段：`ALTER TABLE DROP COLUMN "字段名"`（SQLite 3.35+）
- ❌ 修改字段类型：MVP 不支持，提示用户删除后重建

## 系统表 Schema

- `projects`: id, name, slug（唯一）, description, status（active/archived）
- `collections`: id, project_id, name, slug, db_table_name（物理表名 p{pid}_{slug}）, api_slug
- `fields`: id, collection_id, name, column_name, field_type（string/text/integer/float/boolean/datetime/json）, required, unique, default_value, max_length

## 当前状态

- [x] Phase 1: Go 项目骨架 + 项目管理 CRUD
- [x] Phase 2: Schema 引擎（Collection/Field CRUD + DDL 建表/改表 + 中文注释 + Unicode 列名）
- [x] Phase 3: 动态 CRUD 引擎（filter 过滤器 + 通用 handler + 动态路由 + 软删除）
- [ ] Phase 4: Vue 3 管理后台（Element Plus 前端）
