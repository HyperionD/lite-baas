# 多数据源支持设计

日期：2026-07-15
状态：已确认

## 1. 背景与目标

当前系统的用户业务数据（Collection 对应的物理表）只支持本地 SQLite。需要新增多数据源支持，覆盖 MySQL / PostgreSQL / 达梦数据库。数据源中的数据同样适用于 BaaS 模块的动态 CRUD API。

## 2. 范围与原则

- **系统元数据**（collections、fields、users、pages、workflows、datasources、menus、roles、organizations…）始终存本地 SQLite，零改动。
- **用户业务数据**（Collection 对应的物理表）可绑定的外部数据源；动态 CRUD 通过方言层生成对应 SQL 执行。
- **本地 SQLite 自动成为「默认数据源」**：`collection.datasource_id = NULL` 表示使用本地 SQLite，向后兼容，老集合无感知。
- 统一硬删除，移除软删除机制。
- Collection 与物理表关系支持两种模式：`create`（新建物理表）与 `import`（导入已有表）。
- 字段类型用逻辑类型 `text|integer|real|boolean|time|blob` 双向映射原生类型，前端零改动。
- 删除字段需前端二次确认。
- import 模式下删除 Collection 时**不 DROP** 外部物理表，只删系统元数据，保护既有业务表。

## 3. 总体架构

```
浏览器 (Vue SPA)
  → Axios → /api/v1/*
    → Gin router → AuthMiddleware
      ├─ 系统元数据 → 本地 SQLite (不变)
      └─ 用户业务数据 → DataSourceManager.GetClient(dsID)
                         → *sql.DB + Dialect
                         → DynamicCRUD (方言化 SQL)
```

## 4. 新增包/模块

### 4.1 `pkg/dialect` — 方言抽象（纯函数，可单测）

```go
type PlaceholderStyle int
const (
    Question PlaceholderStyle = iota  // ?  (sqlite, mysql)
    Dollar                             // $1 (postgres)
)

type Dialect interface {
    Driver() string                          // sqlite3 | mysql | postgres | dm
    PlaceholderStyle() PlaceholderStyle
    QuoteIdent(name string) string           // "x" | `x` | "x" (达梦用双引号)
    NowExpr() string                         // datetime('now') | CURRENT_TIMESTAMP | SYSDATE
    LogicalToNative(fieldType string) string // 逻辑类型 → 原生列类型
    NativeToLogical(nativeType string) string// 反射原生类型 → 逻辑类型
    BooleanLiteral(b bool) string
    BooleanScanType() reflect.Type
    AutoIncrementPK() string                // 主键自增语法
    SupportsDropColumn() bool               // 全部 true
}
```

四个实现：`SQLiteDialect`、`MySQLDialect`、`PostgresDialect`、`DmDialect`。工厂 `dialect.For(driverName) Dialect`。

达梦特化：`VARCHAR2` 替代 `VARCHAR`、无原生 BOOLEAN（用 `SMALLINT`）、`TIMESTAMP` 作为 time 列类型、占位符 `?`（`gitee.com/chunanyong/dm` 驱动兼容）。

逻辑类型 → 原生类型 映射表（节选）：

| 逻辑 | SQLite | MySQL | PostgreSQL | 达梦 |
|------|--------|-------|------------|------|
| text | TEXT | TEXT | TEXT | VARCHAR2(4000) |
| integer | INTEGER | BIGINT | BIGINT | NUMBER(19) |
| real | REAL | DOUBLE | DOUBLE PRECISION | NUMBER(19,6) |
| boolean | INTEGER | TINYINT(1) | SMALLINT | SMALLINT |
| time | INTEGER | BIGINT | BIGINT | BIGINT（存 Unix 时间戳，与 SQLite 一致） |
| blob | BLOB | LONGBLOB | BYTEA | BLOB |

time 类型统一存 Unix 时间戳（INTEGER/BIGINT），与现状一致，避免跨方言日期类型差异。

反射时原生类型归一化逻辑（节选）：

| 原生（含变体） | 逻辑 |
|---------------|------|
| varchar*, text, clob, longtext, nvarchar2, char* | text |
| int*, bigint*, smallint*, tinyint*, number(n) | integer |
| double*, float*, decimal*, number(n,m), real* | real |
| tinyint(1), bit, smallint(1) | boolean |
| blob, longblob, bytea, raw | blob |
| date, datetime, timestamp | time |

### 4.2 `pkg/crypto` — AES-GCM 加密

```go
func Encrypt(plaintext string, secret string) (string, error)  // base64 密文
func Decrypt(ciphertext string, secret string) (string, error)
```

密钥 = SHA256(secret)[:32]，AES-256-GCM。secret 来源为 `JWT_SECRET` 环境变量。

### 4.3 `internal/datasource` — 数据源模块

遵循现有「model → repo → handler → router → main 装配」模式。

**模型 `models.go`**

```go
type DataSource struct {
    ID         uint      `json:"id"`
    Name       string    `json:"name"`         // 唯一
    Driver     string    `json:"driver"`       // sqlite | mysql | postgres | dm
    Host       string    `json:"host"`
    Port       int       `json:"port"`
    DBName     string    `json:"db_name"`
    Username   string    `json:"username"`
    Password   string    `json:"password,omitempty"` // 请求体/响应体；内存明文；存库加密
    SSLMode    string    `json:"ssl_mode"`      // pg 专用
    ConnParams string    `json:"conn_params"`   // 附加连接参数 JSON
    Status     string    `json:"status"`        // active | error
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

type CreateDataSourceReq struct { ... }
type UpdateDataSourceReq struct { ... }
```

**Manager `manager.go`**

```go
type Manager struct {
    secret string
    local  *sql.DB                  // 本地 SQLite 作为默认数据源
    pool   map[uint]*Client         // dsID → client，懒加载
    mu     sync.RWMutex
}
type Client struct {
    DB      *sql.DB
    Dialect dialect.Dialect
    dsID    uint
}
func NewManager(secret string, localDB *sql.DB) *Manager
func (m *Manager) GetClient(dsID uint) (*Client, error)   // dsID==0 返回本地 SQLite
func (m *Manager) Test(ds *DataSource) error             // 临时连接测试，不进池
func (m *Manager) Invalidate(dsID uint)                  // 删除/更新时关闭并移出池
func (m *Manager) CloseAll()
```

连接 DSN 构造：每方言一个 DSN 生成函数（UTF-8、parseTime 等）。
连接池：`SetMaxOpenConns` 本地 SQLite 保持 1；外部库用合理上限（如 10）。

**SchemaInspector `inspector.go`**：依赖 `Client`，每方言一组反射查询 SQL：

- MySQL: `information_schema.tables` / `information_schema.columns`
- PostgreSQL: `pg_tables` / `information_schema.columns`
- 达梦: `USER_TABLES` / `USER_TAB_COLUMNS`
- SQLite: `sqlite_master` / `PRAGMA table_info`

```go
func ListTables(c *Client) ([]string, error)
func InspectColumns(c *Client, tableName string) ([]Column, error)
type Column struct {
    Name         string
    DataType     string
    IsNullable   bool
    ColumnDefault *string
}
```

反射出的 `Column` → 用 `dialect.NativeToLogical` 归一化为 Field（ColumnName=列名，FieldType=逻辑类型）。

**Repo `repo.go`**：squirrel + 本地 SQLite；`Create`/`Update` 前用 `crypto.Encrypt` 加密 Password；`FindBy*` 后用 `crypto.Decrypt` 解密回填到内存 struct（响应时通过 `json:"password,omitempty"` + 响应时清空，避免密码外泄；测试连接单独读取）。

**Handler `handler.go`**：

```
GET    /api/v1/datasources                          列表
POST   /api/v1/datasources                          创建
GET    /api/v1/datasources/:id                      详情
PUT    /api/v1/datasources/:id                      更新
DELETE /api/v1/datasources/:id                      删除（关闭连接池中 client）
POST   /api/v1/datasources/:id/test                 测试连接
GET    /api/v1/datasources/:id/tables                列出外部库的表
GET    /api/v1/datasources/:id/tables/:tname/columns 反射列结构（import 预览）
```

响应中 Password 字段始终为空。

**Migration `migration.go`**

```sql
CREATE TABLE IF NOT EXISTS datasources (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    driver TEXT NOT NULL,
    host TEXT DEFAULT '',
    port INTEGER DEFAULT 0,
    db_name TEXT DEFAULT '',
    username TEXT DEFAULT '',
    password TEXT NOT NULL,
    ssl_mode TEXT DEFAULT '',
    conn_params TEXT DEFAULT '',
    status TEXT DEFAULT 'active',
    created_at DATETIME DEFAULT (datetime('now')),
    updated_at DATETIME DEFAULT (datetime('now'))
);
```

## 5. 现有代码改动

### 5.1 Collection 关联数据源

- `collections` 表加列：`ALTER TABLE collections ADD COLUMN datasource_id INTEGER DEFAULT NULL`（加入 baas 的 migration 重建流程；因开发阶段直接删库重建，故直接在初始 DDL 里加入该列）。
- `Collection` struct 加 `DataSourceID *uint \`json:"datasource_id"\``。
- `Collection` struct 同时加 `Origin string \`json:"origin"\``（`create` | `import`，默认 `create`）。
- `collections` 表初始 DDL 追加 `datasource_id INTEGER DEFAULT NULL` 与 `origin TEXT DEFAULT 'create'` 两列。
- `CreateCollectionReq` 加：
  - `DatasourceID *uint \`json:"datasource_id"\``
  - `Mode string \`json:"mode"\`` — `create`（默认）| `import`
  - `SourceTable string \`json:"source_table"\`` — import 模式必填，外部已存在的表名
- 反射遇日期/时间原生类型（date/datetime/timestamp）统一归到逻辑 `time`；但 import 模式下 CRUD 读写尊重列原生类型（`database/sql` 驱动自动转换，`ScanMaps` 仍按原生扫描为 `map[string]any`）；create 模式下 `time` 仍以 Unix 时间戳存 INTEGER/BIGINT。

### 5.2 `internal/baas/dynamic_handler.go`

- `DataHandler` 构造接收 `*datasource.Manager`。
- `resolve()`：
  - `collection.DataSourceID == nil` → 用本地 `h.db` + `SQLiteDialect`，`NewDynamicCRUD(db, fields, dialect)`
  - 否则 `manager.GetClient(*collection.DataSourceID)` → `NewDynamicCRUD(client.DB, fields, client.Dialect)`
  - 错误（数据源不存在/连接失败）→ `appErr.Internal`；数据源不存在由 Manager 返回 `appErr.NotFound("数据源")`。

### 5.3 `internal/baas/dynamic_crud.go`（方言化 + 硬删除）

- `DynamicCRUD{ db, fields, dialect }`。
- `List`：
  - `sq.Select("*").From(dialect.QuoteIdent(tableName))`
  - 去掉 `"_deleted_at" IS NULL` 条件
  - squirrel 占位符格式按方言设置（PG `sq.Dollar`，其余 `sq.Question`）
  - 若需 `OrderBy`、分页继续用 squirrel
- `Get`：`WHERE "id" = ?`（标识符用 `dialect.QuoteIdent("id")`）
- `Create`：`sq.Insert(...).SetMap(validated)`；`LastInsertId()` 在 PG 上不可靠 → 对 PG/达梦改用 `RETURNING id`（见下节）
- `Update`：`sq.Update(...).SetMap(validated).Where(...)`
- `Delete`：`DELETE FROM tableName WHERE "id" = ?`（统一硬删除），去掉软删除逻辑

**LastInsertId 跨方言问题**：

- MySQL / SQLite / 达梦 支持 `result.LastInsertId()`
- PostgreSQL 不支持 → 改用 `INSERT ... RETURNING id`，`db.QueryRow` 扫描
- `DynamicCRUD.Create` 内部按 `dialect.PlaceholderStyle()` 分支处理：PG 走 `RETURNING`；其余走 `LastInsertId` + `Get`

### 5.4 `internal/baas/schema_ddl.go`（方言化）

所有 DDL 生成函数接收 `Dialect` 参数：

- `generateCreateTableSQL(tableName, fields, d)`：
  - 主键用 `d.AutoIncrementPK()`
  - 列类型用 `d.LogicalToNative(f.FieldType)`
  - 标识符用 `d.QuoteIdent()`
  - 默认时间戳用 `d.NowExpr()`
  - **去掉 `_deleted_at` 列**
- `generateAddColumnSQL(tableName, f, d)`：方言化
- `generateBackfillSQL(tableName, f, d)`：方言化
- `generateCreateIndexSQL(tableName, col, d)`：方言化
- `generateDropColumnSQL(tableName, col, d)`：`ALTER TABLE ... DROP COLUMN ...`（各方言统一支持，标识符引用方言化）

逻辑类型默认值（DDL 的 DEFAULT 子句）保持现有 `typeDefault`，但要方言化布尔字面量等。

### 5.5 `internal/baas/collection_handler.go`（import 模式 + 硬删除）

- `Create` 分支：
  - 取 `client`（根据 `req.DatasourceID`，nil 用本地）
  - `mode == "import"`：
    - 调用 `datasource.InspectColumns(client, req.SourceTable)` 反射列
    - 对每列用 `client.Dialect.NativeToLogical` 生成 Field
    - 存 fields 表（在事务内，沿用 `batchCreateFieldsTx`）
    - **不执行建表 DDL**
    - 存 collections 记录，`DbTableName = req.SourceTable`
  - `mode == "create"`（默认）：
    - 现有流程：`generateCreateTableSQL(tableName, fields, client.Dialect)` → 在 `client.DB` 执行
    - 存 collections + 事务内批量存 fields
    - 失败回滚 + `DROP TABLE IF EXISTS`（用 client）
- `Delete`：
  - 取 collection，判断是否 import 来源（`collection.IsImport` 由新增字段或推断：可加 `Origin string` 列区分；为简单起见用 `collection.DataSourceID != nil && ...` 仍不足 → 见下文）
  - **新增 `collections.origin` 列**（`create` | `import`，默认 `create`）以明确区分
  - 删除事务内删 fields + collections 元数据
  - 若 `origin == "create"`：在 client DB 上执行 `DROP TABLE IF EXISTS <tableName>`
  - 若 `origin == "import"`：不 DROP，只删元数据
- `enrichWithSystemFields` 去掉「删除标记」条目

### 5.6 `internal/baas/field_handler.go`

- `Add`：`generateAddColumnSQL(collection.DbTableName, field, client.Dialect)` 在 client DB 执行；回填、索引同理。
- `Delete`：
  - 删除前返回的字段详情带 `requires_confirm: true` 标记（其实由前端固定弹窗确认，后端 DELETE 接口照常执行 `ALTER TABLE DROP COLUMN` 方言化 SQL）
  - 删 fields 表记录
- `Update`：现状仅改元数据，不改列结构；保持不变。

### 5.7 `cmd/server/main.go`

```go
dsManager := datasource.NewManager(cfg.JWTSecret, db)
// 装配到 DataHandler / CollectionHandler / FieldHandler
dataH := baas.NewDataHandler(db, collectionRepo, dsManager)
collectionH := baas.NewCollectionHandler(db, collectionRepo, fieldRepo, dsManager)
fieldH := baas.NewFieldHandler(db, collectionRepo, fieldRepo, dsManager)
```

`datasource.Migrate(db)` 加入迁移顺序。

### 5.8 软删除机制移除

- 移除代码中所有 `_deleted_at` 相关逻辑。
- 删除 `data/lite-baas.db` 重建。

## 6. 路由总览（新增部分）

```
/api/v1/datasources                            CRUD
/api/v1/datasources/:id/test                   测试连接
/api/v1/datasources/:id/tables                 列出外部库的表
/api/v1/datasources/:id/tables/:tname/columns  反射列结构
```

collection 的 `data/:collection_slug` 路由不变。

## 7. 前端改动

### 7.1 数据源管理页 `pages/DataSourceManagement.vue`

- 列表 / 新增 / 编辑 / 删除 / 测试连接
- 表单字段：名称、类型(sqlite/mysql/postgresql/dm)、主机、端口、数据库名、用户名、密码、SSL模式、连接参数(JSON)
- 侧边栏菜单加「数据源管理」入口（归入系统管理区域）

### 7.2 CollectionManagement 集成

- 创建 collection 表单新增：
  - 「数据源」下拉：默认「本地 SQLite」，可选已注册的外部数据源
  - 「模式」单选：`create`（默认）/ `import`
  - import 模式：选数据源 → 下拉加载该数据源的表（`/datasources/:id/tables`）→ 选表后调用 columns 接口预览列结构 → 确认提交
- 删除字段按钮加 `ElMessageBox.confirm` 二次确认（提示「将删除外部库该列及数据」）

### 7.3 API `api/index.ts`

新增：
```ts
listDataSources()
createDataSource(data)
getDataSource(id)
updateDataSource(id, data)
deleteDataSource(id)
testDataSource(id)
listDataSourceTables(id)
inspectTableColumns(id, tableName)
```

### 7.4 `collections.createCollection` 签名扩展

追加 `datasource_id?: number`、`mode?: 'create'|'import'`、`source_table?: string`。

## 8. 错误处理

- 数据源连接失败：Manager 返回 `appErr.Internal` 或 `appErr.BadRequest`，handler 用 `httpresp.RespondError`
- 数据源不存在：`GetClient` 返回 `appErr.NotFound("数据源")`
- 反射失败：表不存在或无权限 → `appErr.BadRequest` 携带原始数据库错误
- 加密失败：log + 返回 `appErr.Internal`，不静默
- import 表已存在 collection 记录（同 datasource_id + 同 table_name）：`appErr.Conflict`

## 9. 验收标准

1. 本地 SQLite 默认数据源下，collection create/import + CRUD 与现有行为一致（除统一硬删除）
2. 注册 MySQL 数据源 → 测试连接通过 → 创建 collection（create 模式）→ 物理表出现在 MySQL → CRUD 正常；Create 能正确回查 id
3. import 模式导入 MySQL 已有表 → Field 自动生成 → CRUD 读写已有数据正常
4. PostgreSQL、达梦各走一次上述流程；PG 的 Create 通过 `RETURNING id` 正确取回 id
5. 删除 import 来源的 collection → 外部物理表仍在；删除 create 来源的 collection → 物理表被 DROP
6. 删除字段需前端二次确认
7. 数据源密码在 SQLite 中为 base64 密文，响应中不含密码
8. `make build` 单二进制正常

## 10. 驱动依赖

go.mod 新增：

- `github.com/go-sql-driver/mysql`
- `github.com/lib/pq`
- `gitee.com/chunanyong/dm`（达梦，纯 Go，与 SQLite 的 CGO 共存）

注册 `database/sql`：
- `_ "github.com/go-sql-driver/mysql"`
- `_ "github.com/lib/pq"`
- `_ "gitee.com/chunanyong/dm"`

## 11. 测试策略

- `pkg/dialect`：表驱动单测，验证四种方言的逻辑类型映射、标识符引用、NowExpr、占位符。
- `pkg/crypto`：加解密往返单测。
- `internal/datasource`：Manager 的本地 SQLite 路径可用真实 SQLite 单测；外部库依赖手动/集成测试。
- 方言化 DDL：snapshot 单测，固定字段定义生成各方言 DDL 字符串断言。

## 12. 非目标（本轮不做）

- 系统元数据迁移到 MySQL/PG/达梦（即 B 选项）
- 数据源级别的账号权限配置
- 跨数据源 JOIN
- 读写分离
- 连接池高级调参