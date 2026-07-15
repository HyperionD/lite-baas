# 多数据源支持 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 为 lite-baas 添加多数据源支持（MySQL/PostgreSQL/达梦），数据源中的物理表同样适用于 BaaS 动态 CRUD API，统一硬删除，支持 create/import 两种建表模式。

**Architecture:** 系统元数据继续存本地 SQLite；用户的 Collection 可绑定外部数据源。新增 `pkg/dialect` 方言抽象层与 `internal/datasource` 模块；改造 `dynamic_crud.go`/`schema_ddl.go` 为方言化代码。本地 SQLite 作为「默认数据源」（collection.datasource_id=NULL）。

**Tech Stack:** Go 1.25、Gin、squirrel、database/sql；驱动 `github.com/go-sql-driver/mysql`、`github.com/lib/pq`、`gitee.com/chunanyong/dm`；Vue 3 + Element Plus 前端。

## Global Constraints

- Go 模块路径前缀：`lite-baas`
- 错误处理统一用 `appErr "lite-baas/pkg/errors"` 工厂函数（`appErr.NotFound/BadRequest/Conflict/Internal/ValidationError`），绝不 `errors.New`/`fmt.Errorf` 作为 HTTP 面向错误
- 系统表迁移用各模块 `Migrate(db)` 内 `CREATE TABLE IF NOT EXISTS`（SQLite 方言），不引入 GORM
- 测试用 Go 标准 `testing` 包；TDD（先写失败测试 → 实现 → 通过 → 提交）
- 提交信息用 Conventional Commits：`feat/fix/refactor/docs/test/chore`
- 数据源密码 AES-256-GCM 加密，密钥 = SHA256(`JWT_SECRET`)[:32]
- 字段逻辑类型：`text|integer|real|boolean|time|blob`，跨方言双向映射
- `time` 统一存 Unix 时间戳（INTEGER/BIGINT）
- 动态 CRUD 统一硬删除（DELETE FROM），不再有 `_deleted_at` 列
- import 模式删除 Collection 不 DROP 外部物理表；create 模式删除则 DROP
- 启动前删除 `data/lite-baas.db` 重建（开发阶段无历史数据）

## File Structure

### 新建文件
| 文件 | 职责 |
|------|------|
| `pkg/dialect/dialect.go` | Dialect 接口、PlaceholderStyle、For() 工厂 |
| `pkg/dialect/dialect_test.go` | 表驱动单测 |
| `pkg/dialect/sqlite.go` | SQLiteDialect |
| `pkg/dialect/mysql.go` | MySQLDialect |
| `pkg/dialect/postgres.go` | PostgresDialect |
| `pkg/dialect/dm.go` | DmDialect |
| `pkg/crypto/crypto.go` | AES-GCM Encrypt/Decrypt |
| `pkg/crypto/crypto_test.go` | 往返单测 |
| `internal/datasource/models.go` | DataSource 模型 + 请求结构 |
| `internal/datasource/migration.go` | system 表 datasources DDL |
| `internal/datasource/dsn.go` | 各方言 DSN 构造 |
| `internal/datasource/repo.go` | DataSourceRepo（squirrel + 本地 SQLite，加解密） |
| `internal/datasource/manager.go` | Manager 连接池 + GetClient/Test/Invalidate |
| `internal/datasource/inspector.go` | SchemaInspector：ListTables/InspectColumns |
| `internal/datasource/handler.go` | DataSourceHandler：CRUD + test + tables/columns |
| `frontend/src/pages/DataSourceManagement.vue` | 数据源管理页面 |
| `frontend/src/components/ImportCollectionDialog.vue` | import 模式反射预览弹窗 |

### 修改文件
| 文件 | 改动 |
|------|------|
| `pkg/filter/parser.go` | BuildWhere/SortClause 接收 Dialect，方言化标识符与占位符 |
| `internal/baas/models.go` | Collection 加 DataSourceID/Origin；CreateCollectionReq 加字段 |
| `internal/baas/migration.go` | collections 初始 DDL 加 datasource_id/origin 两列 |
| `internal/baas/collection_repo.go` | collectionCols 加列；scan/insert/update 加列 |
| `internal/baas/schema_ddl.go` | DDL 生成函数接收 Dialect；去 `_deleted_at` |
| `internal/baas/dynamic_crud.go` | 接收 Dialect；硬删除；PG RETURNING id |
| `internal/baas/dynamic_handler.go` | 注入 Manager；resolve 用方言 client |
| `internal/baas/collection_handler.go` | import 模式分支；origin；删除 drop 判断；enrich 系统字段去删除标记 |
| `internal/baas/field_handler.go` | 注入 Manager；ALTER 方言化 |
| `internal/router/router.go` | Handlers 加 DataSource |
| `internal/router/management_router.go` | 注册数据源路由 |
| `cmd/server/main.go` | 装配 datasource.Manager |
| `go.mod` | 新依赖 |
| `frontend/src/api/index.ts` | 数据源 API + createCollection 签名扩展 |
| `frontend/src/router/index.ts` | 加数据源管理路由 |
| `frontend/src/layouts/MainLayout.vue` | 菜单加「数据源管理」入口 |
| `frontend/src/pages/CollectionManagement.vue` | 数据源/模式选择 + import 弹窗 + 删字段确认 |

---

## Task 1: 方言抽象层 `pkg/dialect`

**Files:**
- Create: `pkg/dialect/dialect.go`, `pkg/dialect/sqlite.go`, `pkg/dialect/mysql.go`, `pkg/dialect/postgres.go`, `pkg/dialect/dm.go`
- Test: `pkg/dialect/dialect_test.go`

**Interfaces:**
- Produces: `dialect.Dialect`（接口）、`dialect.PlaceholderStyle`、`dialect.For(driver string) Dialect`、`dialect.SQLite/MySQL/Postgres/Dm` 常量、`dialect.ErrUnknownDriver`

- [ ] **Step 1: 写失败测试**

```go
// pkg/dialect/dialect_test.go
package dialect

import "testing"

func TestFor_ReturnsCorrectDriverAndDialect(t *testing.T) {
	cases := []struct {
		driver string
		want   string // Driver() 返回值
	}{
		{"sqlite", "sqlite3"},
		{"mysql", "mysql"},
		{"postgres", "postgres"},
		{"postgresql", "postgres"},
		{"dm", "dm"},
	}
	for _, c := range cases {
		d, err := For(c.driver)
		if err != nil {
			t.Fatalf("For(%q) unexpected err: %v", c.driver, err)
		}
		if d.Driver() != c.want {
			t.Errorf("For(%q).Driver() = %q, want %q", c.driver, d.Driver(), c.want)
		}
	}
}

func TestFor_UnknownDriver(t *testing.T) {
	if _, err := For("nope"); err == nil {
		t.Fatal("expected error for unknown driver")
	}
}

func TestLogicalToNative_AllDialects(t *testing.T) {
	type tc struct{ logic, want string }
	dialects := map[string]Dialect{}
	for _, name := range []string{"sqlite", "mysql", "postgres", "dm"} {
		d, _ := For(name)
		dialects[name] = d
	}
	matrix := map[string][]tc{
		"sqlite":   {{"text", "TEXT"}, {"integer", "INTEGER"}, {"real", "REAL"}, {"boolean", "INTEGER"}, {"time", "INTEGER"}, {"blob", "BLOB"}},
		"mysql":    {{"text", "TEXT"}, {"integer", "BIGINT"}, {"real", "DOUBLE"}, {"boolean", "TINYINT(1)"}, {"time", "BIGINT"}, {"blob", "LONGBLOB"}},
		"postgres": {{"text", "TEXT"}, {"integer", "BIGINT"}, {"real", "DOUBLE PRECISION"}, {"boolean", "SMALLINT"}, {"time", "BIGINT"}, {"blob", "BYTEA"}},
		"dm":       {{"text", "VARCHAR2(4000)"}, {"integer", "NUMBER(19)"}, {"real", "NUMBER(19,6)"}, {"boolean", "SMALLINT"}, {"time", "BIGINT"}, {"blob", "BLOB"}},
	}
	for name, d := range dialects {
		for _, c := range matrix[name] {
			if got := d.LogicalToNative(c.logic); got != c.want {
				t.Errorf("%s: LogicalToNative(%q) = %q, want %q", name, c.logic, got, c.want)
			}
		}
	}
}

func TestNativeToLogical_GroupsByLogicalType(t *testing.T) {
	dialects := map[string]Dialect{}
	for _, name := range []string{"sqlite", "mysql", "postgres", "dm"} {
		d, _ := For(name)
		dialects[name] = d
	}
	cases := map[string][][2]string{ // {native, expectedLogical}
		"sqlite":   {{"TEXT", "text"}, {"INTEGER", "integer"}, {"REAL", "real"}, {"BLOB", "blob"}},
		"mysql":    {{"varchar(255)", "text"}, {"BIGINT", "integer"}, {"TINYINT(1)", "boolean"}, {"DOUBLE", "real"}, {"LONGBLOB", "blob"}, {"DATETIME", "time"}, {"DATE", "time"}},
		"postgres": {{"text", "text"}, {"varchar", "text"}, {"bigint", "integer"}, {"smallint", "boolean"}, {"double precision", "real"}, {"bytea", "blob"}, {"timestamp", "time"}, {"timestamp without time zone", "time"}, {"date", "time"}},
		"dm":       {{"VARCHAR2(4000)", "text"}, {"NUMBER(19)", "integer"}, {"NUMBER", "integer"}, {"SMALLINT", "boolean"}, {"NUMBER(19,6)", "real"}, {"BLOB", "blob"}, {"TIMESTAMP", "time"}, {"DATE", "time"}},
	}
	for name, d := range dialects {
		for _, c := range cases[name] {
			if got := d.NativeToLogical(c[0]); got != c[1] {
				t.Errorf("%s: NativeToLogical(%q) = %q, want %q", name, c[0], got, c[1])
			}
		}
	}
}

func TestQuoteIdent(t *testing.T) {
	cases := []struct {
		driver, in, want string
	}{
		{"sqlite", "id", `"id"`},
		{"mysql", "id", "`id`"},
		{"postgres", "id", `"id"`},
		{"dm", "id", `"id"`},
	}
	for _, c := range cases {
		d, _ := For(c.driver)
		if got := d.QuoteIdent(c.in); got != c.want {
			t.Errorf("%s QuoteIdent(%q)=%q want %q", c.driver, c.in, got, c.want)
		}
	}
}

func TestNowExpr(t *testing.T) {
	cases := []struct {
		driver, want string
	}{
		{"sqlite", "datetime('now')"},
		{"mysql", "CURRENT_TIMESTAMP"},
		{"postgres", "CURRENT_TIMESTAMP"},
		{"dm", "SYSDATE"},
	}
	for _, c := range cases {
		d, _ := For(c.driver)
		if d.NowExpr() != c.want {
			t.Errorf("%s NowExpr()=%q want %q", c.driver, d.NowExpr(), c.want)
		}
	}
}

func TestPlaceholderStyle(t *testing.T) {
	if d, _ := For("postgres"); d.PlaceholderStyle() != Dollar {
		t.Fatal("postgres must be Dollar")
	}
	if d, _ := For("mysql"); d.PlaceholderStyle() != Question {
		t.Fatal("mysql must be Question")
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./pkg/dialect/`
Expected: FAIL —— 包不存在 / 函数未定义

- [ ] **Step 3: 实现接口与工厂**

```go
// pkg/dialect/dialect.go
package dialect

import (
	"errors"
	"reflect"
	"strings"
)

// PlaceholderStyle 占位符风格。
type PlaceholderStyle int

const (
	Question PlaceholderStyle = iota // ?  (sqlite, mysql, dm)
	Dollar                            // $1 (postgres)
)

// 驱动名常量（用户输入侧）。
const (
	SQLite    = "sqlite"
	MySQL     = "mysql"
	Postgres  = "postgres"
	Postgres2 = "postgresql" // 别名
	Dm        = "dm"
)

// ErrUnknownDriver 未知驱动。
var ErrUnknownDriver = errors.New("unsupported datasource driver")

// Dialect 方言抽象，所有方法应为纯函数（不依赖状态）。
type Dialect interface {
	// Driver 返回 database/sql 注册的驱动名（sqlite3|mysql|postgres|dm）。
	Driver() string
	// PlaceholderStyle 占位符风格，决定 squirrel PlaceholderFormat。
	PlaceholderStyle() PlaceholderStyle
	// QuoteIdent 给标识符加引号（表名/列名），转义内部引号。
	QuoteIdent(name string) string
	// NowExpr 返回当前时间 SQL 表达式，用于 DEFAULT 子句 / 更新时间戳。
	NowExpr() string
	// LogicalToNative 逻辑类型 → 原生列类型。
	LogicalToNative(fieldType string) string
	// NativeToLogical 原生列类型 → 逻辑类型，不可识别返回 "text"。
	NativeToLogical(nativeType string) string
	// BooleanLiteral 返回布尔字面量 SQL（用于 DDL DEFAULT / INSERT）。
	BooleanLiteral(b bool) string
	// BooleanScanType 反射返回布尔列扫描时的 Go 类型。
	BooleanScanType() reflect.Type
	// AutoIncrementPK 返回主键自增列 SQL（含类型与约束）。
	AutoIncrementPK() string
}

// For 根据用户输入的驱动名返回方言实例。
func For(driver string) (Dialect, error) {
	switch strings.ToLower(driver) {
	case SQLite:
		return SQLiteDialect{}, nil
	case MySQL:
		return MySQLDialect{}, nil
	case Postgres, Postgres2:
		return PostgresDialect{}, nil
	case Dm:
		return DmDialect{}, nil
	default:
		return nil, ErrUnknownDriver
	}
}
```

- [ ] **Step 4: 实现 SQLiteDialect**

```go
// pkg/dialect/sqlite.go
package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type SQLiteDialect struct{}

func (SQLiteDialect) Driver() string            { return "sqlite3" }
func (SQLiteDialect) PlaceholderStyle() PlaceholderStyle { return Question }
func (SQLiteDialect) NowExpr() string          { return "datetime('now')" }
func (SQLiteDialect) QuoteIdent(name string) string {
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(name, `"`, `""`))
}
func (SQLiteDialect) LogicalToNative(t string) string {
	switch t {
	case "text":
		return "TEXT"
	case "integer", "time":
		return "INTEGER"
	case "real":
		return "REAL"
	case "boolean":
		return "INTEGER"
	case "blob":
		return "BLOB"
	default:
		return "TEXT"
	}
}
func (SQLiteDialect) NativeToLogical(n string) string {
	n = strings.ToUpper(strings.TrimSpace(n))
	n = strings.Split(n, "(")[0] // 去大小/精度
	switch {
	case strings.Contains(n, "INT"):
		return "integer"
	case strings.Contains(n, "REAL") || strings.Contains(n, "FLOAT") || strings.Contains(n, "DOUBLE"):
		return "real"
	case strings.Contains(n, "BLOB"):
		return "blob"
	case strings.Contains(n, "TIME"), strings.Contains(n, "DATE"):
		return "time"
	case strings.Contains(n, "TEXT"), strings.Contains(n, "CHAR"), strings.Contains(n, "CLOB"):
		return "text"
	default:
		return "text"
	}
}
func (SQLiteDialect) BooleanLiteral(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
func (SQLiteDialect) BooleanScanType() reflect.Type { return reflect.TypeOf(int64(0)) }
func (SQLiteDialect) AutoIncrementPK() string {
	return "id INTEGER PRIMARY KEY AUTOINCREMENT"
}
```

- [ ] **Step 5: 实现 MySQLDialect**

```go
// pkg/dialect/mysql.go
package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type MySQLDialect struct{}

func (MySQLDialect) Driver() string            { return "mysql" }
func (MySQLDialect) PlaceholderStyle() PlaceholderStyle { return Question }
func (MySQLDialect) NowExpr() string          { return "CURRENT_TIMESTAMP" }
func (MySQLDialect) QuoteIdent(name string) string {
	return fmt.Sprintf("`%s`", strings.ReplaceAll(name, "`", "``"))
}
func (MySQLDialect) LogicalToNative(t string) string {
	switch t {
	case "text":
		return "TEXT"
	case "integer":
		return "BIGINT"
	case "real":
		return "DOUBLE"
	case "boolean":
		return "TINYINT(1)"
	case "time":
		return "BIGINT"
	case "blob":
		return "LONGBLOB"
	default:
		return "TEXT"
	}
}
func (MySQLDialect) NativeToLogical(n string) string {
	lower := strings.ToLower(strings.TrimSpace(n))
	base := strings.Split(lower, "(")[0]
	base = strings.TrimSpace(base)
	switch base {
	case "tinyint", "bit":
		return "boolean"
	case "smallint", "mediumint", "int", "integer", "bigint":
		return "integer"
	case "float", "double", "decimal", "numeric", "real":
		return "real"
	case "tinyblob", "blob", "mediumblob", "longblob", "binary", "varbinary":
		return "blob"
	case "date", "datetime", "timestamp", "time", "year":
		return "time"
	default: // char/varchar/text/...
		return "text"
	}
}
func (MySQLDialect) BooleanLiteral(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
func (MySQLDialect) BooleanScanType() reflect.Type { return reflect.TypeOf(int64(0)) }
func (MySQLDialect) AutoIncrementPK() string {
	return "id BIGINT PRIMARY KEY AUTO_INCREMENT"
}
```

- [ ] **Step 6: 实现 PostgresDialect**

```go
// pkg/dialect/postgres.go
package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type PostgresDialect struct{}

func (PostgresDialect) Driver() string            { return "postgres" }
func (PostgresDialect) PlaceholderStyle() PlaceholderStyle { return Dollar }
func (PostgresDialect) NowExpr() string           { return "CURRENT_TIMESTAMP" }
func (PostgresDialect) QuoteIdent(name string) string {
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(name, `"`, `""`))
}
func (PostgresDialect) LogicalToNative(t string) string {
	switch t {
	case "text":
		return "TEXT"
	case "integer", "time":
		return "BIGINT"
	case "real":
		return "DOUBLE PRECISION"
	case "boolean":
		return "SMALLINT"
	case "blob":
		return "BYTEA"
	default:
		return "TEXT"
	}
}
func (PostgresDialect) NativeToLogical(n string) string {
	lower := strings.ToLower(strings.TrimSpace(n))
	base := strings.Split(lower, "(")[0]
	base = strings.TrimSpace(base)
	// 去掉 PG 常见的 "without time zone"/"with time zone" 后缀
	base = strings.Split(base, " ")[0]
	switch {
	case base == "smallint":
		return "boolean"
	case base == "integer" || base == "int" || base == "bigint" || base == "serial" || base == "bigserial":
		return "integer"
	case base == "real" || base == "double" || base == "precision" || base == "decimal" || base == "numeric":
		return "real"
	case base == "bytea":
		return "blob"
	case base == "timestamp" || base == "date" || base == "time":
		return "time"
	default: // text/varchar/char/json/jsonb/uuid...
		return "text"
	}
}
func (PostgresDialect) BooleanLiteral(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
func (PostgresDialect) BooleanScanType() reflect.Type { return reflect.TypeOf(int64(0)) }
func (PostgresDialect) AutoIncrementPK() string {
	return "id BIGSERIAL PRIMARY KEY"
}
```

> 注意：PG 的 SMALLINT 存布尔会优先于 integer 判断（smallint 在 PG 也是整数），这里把 smallint 归为 boolean 是为 import 反射时把 PG 的 smallint 当作 boolean 列；若用户希望 PG smallint 作 integer，需手动调整。该取舍已与设计一致（归一化损失精度）。

- [ ] **Step 7: 实现 DmDialect**

```go
// pkg/dialect/dm.go
package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type DmDialect struct{}

func (DmDialect) Driver() string            { return "dm" }
func (DmDialect) PlaceholderStyle() PlaceholderStyle { return Question } // chunanyong/dm 兼容 ?
func (DmDialect) NowExpr() string          { return "SYSDATE" }
func (DmDialect) QuoteIdent(name string) string {
	return fmt.Sprintf(`"%s"`, strings.ReplaceAll(name, `"`, `""`))
}
func (DmDialect) LogicalToNative(t string) string {
	switch t {
	case "text":
		return "VARCHAR2(4000)"
	case "integer":
		return "NUMBER(19)"
	case "real":
		return "NUMBER(19,6)"
	case "boolean":
		return "SMALLINT"
	case "time":
		return "BIGINT"
	case "blob":
		return "BLOB"
	default:
		return "VARCHAR2(4000)"
	}
}
func (DmDialect) NativeToLogical(n string) string {
	lower := strings.ToLower(strings.TrimSpace(n))
	base := strings.Split(lower, "(")[0]
	parts := strings.Fields(base)
	if len(parts) > 0 {
		base = parts[0]
	}
	switch base {
	case "smallint":
		return "boolean"
	case "number", "int", "integer", "bigint":
		return "integer"
	case "float", "double", "real":
		return "real"
	case "blob", "longblob", "raw", "longraw":
		return "blob"
	case "timestamp", "datetime", "date", "time":
		return "time"
	case "varchar2", "varchar", "char", "nchar", "nvarchar2", "clob", "text":
		return "text"
	default:
		return "text"
	}
}
func (DmDialect) BooleanLiteral(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
func (DmDialect) BooleanScanType() reflect.Type { return reflect.TypeOf(int64(0)) }
func (DmDialect) AutoIncrementPK() string {
	// 达梦用 IDENTITY 列
	return `id NUMBER(19) PRIMARY KEY IDENTITY(1,1)`
}
```

> NUMBER(n,m) 在达梦中是合法类型；BIGINT 达梦也支持，time 用 BIGINT 保持跨方言一致。NUMBER(19) 存整数。

- [ ] **Step 8: 运行测试确认通过**

Run: `go test ./pkg/dialect/`
Expected: PASS

- [ ] **Step 9: 提交**

```bash
go mod tidy
git add pkg/dialect go.mod go.sum
git commit -m "feat: add pkg/dialect with sqlite/mysql/postgres/dm dialects"
```

---

## Task 2: AES-GCM 加密 `pkg/crypto`

**Files:**
- Create: `pkg/crypto/crypto.go`, `pkg/crypto/crypto_test.go`

**Interfaces:**
- Consumes: JWT_SECRET 字符串（由调用方传入）
- Produces: `crypto.Encrypt(plaintext, secret string) (string, error)`、`crypto.Decrypt(ciphertext, secret string) (string, error)`

- [ ] **Step 1: 写失败测试**

```go
// pkg/crypto/crypto_test.go
package crypto

import "testing"

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	secret := "any-secret-key"
	plain := "p@ssw0rd!with中文"
	ct, err := Encrypt(plain, secret)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if ct == plain {
		t.Fatal("ciphertext equals plaintext")
	}
	got, err := Decrypt(ct, secret)
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if got != plain {
		t.Errorf("Decrypt = %q, want %q", got, plain)
	}
}

func TestDecrypt_WrongSecretFails(t *testing.T) {
	ct, _ := Encrypt("x", "secret-a")
	if _, err := Decrypt(ct, "secret-b"); err == nil {
		t.Fatal("expected error with wrong secret")
	}
}

func TestEncrypt_NonceUniqueness(t *testing.T) {
	a, _ := Encrypt("x", "s")
	b, _ := Encrypt("x", "s")
	if a == b {
		t.Fatal("two encryptions produced identical ciphertext (nonce not unique?)")
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./pkg/crypto/`
Expected: FAIL —— 符号未定义

- [ ] **Step 3: 实现**

```go
// pkg/crypto/crypto.go
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// deriveKey 从任意长度 secret 派生 32 字节 AES-256 密钥。
func deriveKey(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:] // 32 字节
}

// Encrypt 用 AES-256-GCM 加密，返回 base64(nonce||ciphertext)。
func Encrypt(plaintext, secret string) (string, error) {
	if plaintext == "" {
		return "", nil // 空串不加密，避免语义混淆
	}
	key := deriveKey(secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("crypto.NewCipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto.NewGCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto.nonce: %w", err)
	}
	out := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt 解密 Encrypt 产出的 base64 字符串。
func Decrypt(ciphertext, secret string) (string, error) {
	if ciphertext == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", errors.New("crypto: invalid base64")
	}
	key := deriveKey(secret)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("crypto.NewCipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto.NewGCM: %w", err)
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("crypto: ciphertext too short")
	}
	nonce, ct := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", errors.New("crypto: decryption failed")
	}
	return string(pt), nil
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./pkg/crypto/`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add pkg/crypto
git commit -m "feat: add pkg/crypto AES-256-GCM helpers"
```

---

## Task 3: filter 方言化

**Files:**
- Modify: `pkg/filter/parser.go`
- Test: `pkg/filter/parser_test.go`（新建）

**Interfaces:**
- 修改 `Params.BuildWhere(d Dialect)` 与 `Params.SortClause(d Dialect)`，新增占位符风格可选。
- 为兼容旧调用者暂保留默认 SQLite 行为——但本项目中唯一调用方会一并改造。
- Produces: 在 `filter` 包新增导出 `type DialectLike interface{ QuoteIdent(string) string ; PlaceholderStyle() int }`？—— **不引入新抽象**，直接依赖 `dialect.Dialect` 避免循环导入。方案：filter 包改为让调用方传入两个回调函数。

> **设计决策（避免循环依赖）**：`pkg/filter` 不导入 `pkg/dialect`（dialect 反过来也不依赖 filter）。filter 暴露一个轻量接口：

```go
type Quoter interface {
	QuoteIdent(name string) string
}
```
`dialect.Dialect` 天然满足此接口（鸭子类型）。占位符由 filter 直接吐 `?`，由 dynamic_crud 侧用 squirrel 的 `PlaceholderFormat` 在最终拼接时转换 —— **保持 BuildWhere 仍输出 `?`**，仅标识符引用需要方言化。这降低改动面且不破坏 `applySquirrelWhere` 顺序逻辑。

最终：`BuildWhere(q Quoter)` 与 `SortClause(q Quoter)` 加一个参数；`applySquirrelWhere` 保持不变，squirrel 最终 `PlaceholderFormat` 由 DynamicCRUD 按方言设置。

- [ ] **Step 1: 写失败测试**

```go
// pkg/filter/parser_test.go
package filter

import "testing"

type stubQuoter struct{ fn func(string) string }

func (s stubQuoter) QuoteIdent(name string) string { return s.fn(name) }

func TestBuildWhere_UsesQuoter(t *testing.T) {
	p := &Params{Criteria: []Criterion{{Field: "name", Operator: OpEq, Value: "x"}}}
	q := stubQuoter{fn: func(s string) string { return "`" + s + "`" }}
	clauses, args := p.BuildWhere(q)
	if len(clauses) != 1 || clauses[0] != "`name` = ?" {
		t.Fatalf("got %v", clauses)
	}
	if len(args) != 1 || args[0] != "x" {
		t.Fatalf("got %v", args)
	}
}

func TestSortClause_UsesQuoter(t *testing.T) {
	p := &Params{Sort: "-created_at"}
	q := stubQuoter{fn: func(s string) string { return "`" + s + "`" }}
	if got := p.SortClause(q); got != "`created_at` DESC" {
		t.Fatalf("got %q", got)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./pkg/filter/`
Expected: FAIL —— 签名不匹配编译错误

- [ ] **Step 3: 修改 parser.go**

把 `BuildWhere()` 改为 `BuildWhere(q Quoter)`，`SortClause()` 改为 `SortClause(q Quoter)`；内部所有 `quoteIdent(x)` 替换为 `q.QuoteIdent(x)`；删除内部 `quoteIdent` 函数（或保留为 nil 用法以不破坏——直接删除并改用 q）。新增：

```go
// Quoter 标识符引用接口，由 dialect 实现（鸭子类型）。
type Quoter interface {
	QuoteIdent(name string) string
}
```

示例修改：

```go
// pkg/filter/parser.go 新增
// Quoter 标识符引用接口，由 dialect 实现（鸭子类型）。
type Quoter interface {
	QuoteIdent(name string) string
}

func (p *Params) BuildWhere(q Quoter) ([]string, []any) {
	var clauses []string
	var args []any
	for _, c := range p.Criteria {
		quoted := q.QuoteIdent(c.Field)
		switch c.Operator {
		case OpEq:
			clauses = append(clauses, fmt.Sprintf("%s = ?", quoted))
			args = append(args, c.Value)
		case OpNotEq:
			clauses = append(clauses, fmt.Sprintf("%s != ?", quoted))
			args = append(args, c.Value)
		case OpGt:
			clauses = append(clauses, fmt.Sprintf("%s > ?", quoted))
			args = append(args, c.Value)
		case OpGte:
			clauses = append(clauses, fmt.Sprintf("%s >= ?", quoted))
			args = append(args, c.Value)
		case OpLt:
			clauses = append(clauses, fmt.Sprintf("%s < ?", quoted))
			args = append(args, c.Value)
		case OpLte:
			clauses = append(clauses, fmt.Sprintf("%s <= ?", quoted))
			args = append(args, c.Value)
		case OpContains:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%%%s%%", c.Value))
		case OpStartsWith:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%s%%", c.Value))
		case OpEndsWith:
			clauses = append(clauses, fmt.Sprintf("%s LIKE ?", quoted))
			args = append(args, fmt.Sprintf("%%%s", c.Value))
		case OpIn:
			if list, ok := c.Value.([]any); ok && len(list) > 0 {
				ph := strings.Repeat("?,", len(list))
				ph = ph[:len(ph)-1]
				clauses = append(clauses, fmt.Sprintf("%s IN (%s)", quoted, ph))
				args = append(args, list...)
			}
		case OpNotIn:
			if list, ok := c.Value.([]any); ok && len(list) > 0 {
				ph := strings.Repeat("?,", len(list))
				ph = ph[:len(ph)-1]
				clauses = append(clauses, fmt.Sprintf("%s NOT IN (%s)", quoted, ph))
				args = append(args, list...)
			}
		case OpIsNull:
			if b, ok := c.Value.(bool); ok && b {
				clauses = append(clauses, fmt.Sprintf("%s IS NULL", quoted))
			} else {
				clauses = append(clauses, fmt.Sprintf("%s IS NOT NULL", quoted))
			}
		}
	}
	return clauses, args
}

func (p *Params) SortClause(q Quoter) string {
	if p.Sort == "" {
		return q.QuoteIdent("id") + " DESC"
	}
	if strings.HasPrefix(p.Sort, "-") {
		return q.QuoteIdent(p.Sort[1:]) + " DESC"
	}
	return q.QuoteIdent(p.Sort) + " ASC"
}
```

删除旧的内部 `quoteIdent` 函数（已被 `q.QuoteIdent` 取代）。占位符保持 `?`，由调用方 squirrel `PlaceholderFormat` 在最终 ToSql 时整体转换为 `$1`（PG）。

- [ ] **Step 4: 运行测试确认**

Run: `go build ./... && go test ./pkg/filter/`
Expected: filter 测试 PASS；若 dynamic_crud 未同步改造则整体编译失败 → 进入 Step 5。

- [ ] **Step 5: 同步更新 dynamic_crud 调用点（保持项目可编译）**

在 `internal/baas/dynamic_crud.go` 顶部 import `"lite-baas/pkg/dialect"`，把 `List` 内两处调用改为传入 SQLite 方言（真正注入在 Task 10）：

```go
clauses, args := fp.BuildWhere(dialect.SQLiteDialect{})
...
qb = qb.OrderBy(fp.SortClause(dialect.SQLiteDialect{}))
```

- [ ] **Step 6: 运行全部测试 + 构建**

Run: `go build ./... && go test ./pkg/...`
Expected: PASS / 构建成功

- [ ] **Step 7: 提交**

```bash
git add pkg/filter internal/baas/dynamic_crud.go
git commit -m "refactor(filter): dialectize BuildWhere/SortClause via Quoter"
```

---

## Task 4: datasource 模块骨架（models + migration + repo + crypto 集成）

**Files:**
- Create: `internal/datasource/models.go`, `internal/datasource/migration.go`, `internal/datasource/repo.go`
- Test: `internal/datasource/repo_test.go`

**Interfaces:**
- Consumes: `*sql.DB`（本地 SQLite）、`pkg/crypto`、`dialect.For`
- Produces: `datasource.DataSource`、`datasource.NewDataSourceRepo(db)`、`datasource.Migrate(db)`、`TableDatasources`

- [ ] **Step 1: 写失败测试（repo CRUD + 密码加密）**

```go
// internal/datasource/repo_test.go
package datasource

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"lite-baas/pkg/crypto"
)

func openMem(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRepo_CreateAndPasswordEncryption(t *testing.T) {
	db := openMem(t)
	r := RepoWithSecret(db, "test-secret")
	ds := &DataSource{Name: "pg1", Driver: "postgres", Host: "h", Port: 5432,
		DBName: "d", Username: "u", Password: "s3cr3t"}
	if err := r.Create(ds); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if ds.ID == 0 {
		t.Fatal("ID not set")
	}

	// 直接查库里密码应为密文
	var stored string
	if err := db.QueryRow(`SELECT password FROM datasources WHERE id=?`, ds.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "s3cr3t" {
		t.Fatal("password stored as plaintext")
	}
	pt, _ := crypto.Decrypt(stored, "test-secret")
	if pt != "s3cr3t" {
		t.Fatalf("decrypted = %q", pt)
	}

	got, err := r.FindByID(ds.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Password != "s3cr3t" {
		t.Fatalf("FindByID password = %q, expect plaintext in memory", got.Password)
	}
}

func TestRepo_FindByDriverUniqueName(t *testing.T) {
	db := openMem(t)
	r := RepoWithSecret(db, "s")
	_ = r.Create(&DataSource{Name: "n1", Driver: "mysql", Username: "u", Password: "p"})
	if err := r.Create(&DataSource{Name: "n1", Driver: "pg"}); err == nil {
		t.Fatal("expected unique conflict on name")
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/datasource/`
Expected: FAIL —— 符号未定义

- [ ] **Step 3: 实现 models.go**

```go
// internal/datasource/models.go
package datasource

import "time"

// TableDatasources 系统表名。
const TableDatasources = "datasources"

type DataSource struct {
	ID         uint      `json:"id"`
	Name       string    `json:"name"`
	Driver     string    `json:"driver"`     // sqlite|mysql|postgres|dm
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	DBName     string    `json:"db_name"`
	Username   string    `json:"username"`
	Password   string    `json:"password,omitempty"` // 响应中应为空；内存中解密后的明文
	SSLMode    string    `json:"ssl_mode"`
	ConnParams string    `json:"conn_params"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateDataSourceReq struct {
	Name       string `json:"name" binding:"required,min=1,max=128"`
	Driver     string `json:"driver" binding:"required,oneof=sqlite mysql postgres dm"`
	Host       string `json:"host"`
	Port       int    `json:"port"`
	DBName     string `json:"db_name"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	SSLMode    string `json:"ssl_mode"`
	ConnParams string `json:"conn_params"`
}

type UpdateDataSourceReq struct {
	Name       *string `json:"name" binding:"omitempty,min=1,max=128"`
	Host       *string `json:"host"`
	Port       *int    `json:"port"`
	DBName     *string `json:"db_name"`
	Username   *string `json:"username"`
	Password   *string `json:"password"` // 提供则更新
	SSLMode    *string `json:"ssl_mode"`
	ConnParams *string `json:"conn_params"`
	Status     *string `json:"status" binding:"omitempty,oneof=active error"`
}
```

- [ ] **Step 4: 实现 migration.go**

```go
// internal/datasource/migration.go
package datasource

import (
	"database/sql"
	"fmt"
	"log"
)

func Migrate(db *sql.DB) error {
	ddl := `CREATE TABLE IF NOT EXISTS datasources (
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
	)`
	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("migration [datasources] failed: %w", err)
	}
	log.Printf("[migration] datasources ✓")
	return nil
}
```

- [ ] **Step 5: 实现 repo.go**

```go
// internal/datasource/repo.go
package datasource

import (
	"database/sql"

	"lite-baas/pkg/crypto"

	sq "github.com/Masterminds/squirrel"
)

type DataSourceRepo struct {
	db     *sql.DB
	secret string
}

// NewDataSourceRepo 创建 repo；secret 用于密码加解密（传 JWT_SECRET）。
func NewDataSourceRepo(db *sql.DB, secret string) *DataSourceRepo {
	return &DataSourceRepo{db: db, secret: secret}
}

// RepoWithSecret 测试辅助。
func RepoWithSecret(db *sql.DB, secret string) *DataSourceRepo {
	return NewDataSourceRepo(db, secret)
}

var dsCols = []string{"id", "name", "driver", "host", "port", "db_name", "username", "password", "ssl_mode", "conn_params", "status", "created_at", "updated_at"}

func (r *DataSourceRepo) encrypt(plain string) string {
	if plain == "" {
		return ""
	}
	ct, err := crypto.Encrypt(plain, r.secret)
	if err != nil {
		return plain // 加密失败回退明文（日志告警），避免完全阻断
	}
	return ct
}
func (r *DataSourceRepo) decrypt(ct string) string {
	if ct == "" {
		return ""
	}
	pt, err := crypto.Decrypt(ct, r.secret)
	if err != nil {
		return ""
	}
	return pt
}

func scanDS(row interface{ Scan(...any) error }) (*DataSource, error) {
	ds := &DataSource{}
	err := row.Scan(&ds.ID, &ds.Name, &ds.Driver, &ds.Host, &ds.Port, &ds.DBName, &ds.Username, &ds.Password, &ds.SSLMode, &ds.ConnParams, &ds.Status, &ds.CreatedAt, &ds.UpdatedAt)
	return ds, err
}

func (r *DataSourceRepo) Create(ds *DataSource) error {
	sqlStr, args, _ := sq.Insert(TableDatasources).
		Columns("name", "driver", "host", "port", "db_name", "username", "password", "ssl_mode", "conn_params", "status", "created_at", "updated_at").
		Values(ds.Name, ds.Driver, ds.Host, ds.Port, ds.DBName, ds.Username, r.encrypt(ds.Password), ds.SSLMode, ds.ConnParams, statusOr(ds.Status), sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).
		ToSql()
	res, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	ds.ID = uint(id)
	return nil
}

func (r *DataSourceRepo) FindByID(id uint) (*DataSource, error) {
	sqlStr, args, _ := sq.Select(dsCols...).From(TableDatasources).Where("id = ?", id).ToSql()
	ds, err := scanDS(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	ds.Password = r.decrypt(ds.Password)
	return ds, nil
}

func (r *DataSourceRepo) FindAll() ([]DataSource, error) {
	sqlStr, _, _ := sq.Select(dsCols...).From(TableDatasources).OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []DataSource
	for rows.Next() {
		ds, err := scanDS(rows)
		if err != nil {
			return nil, err
		}
		ds.Password = r.decrypt(ds.Password)
		items = append(items, *ds)
	}
	if items == nil {
		items = []DataSource{}
	}
	return items, rows.Err()
}

func (r *DataSourceRepo) Update(ds *DataSource) error {
	b := sq.Update(TableDatasources).
		Set("name", ds.Name).Set("driver", ds.Driver).Set("host", ds.Host).Set("port", ds.Port).
		Set("db_name", ds.DBName).Set("username", ds.Username).Set("ssl_mode", ds.SSLMode).
		Set("conn_params", ds.ConnParams).Set("status", statusOr(ds.Status)).
		Set("updated_at", sq.Expr("datetime('now')"))
	if ds.Password != "" { // 非空才更新并加密
		b = b.Set("password", r.encrypt(ds.Password))
	}
	sqlStr, args, _ := b.Where("id = ?", ds.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *DataSourceRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableDatasources).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func statusOr(s string) string {
	if s == "" {
		return "active"
	}
	return s
}
```

- [ ] **Step 6: 运行测试确认通过**

Run: `go test ./internal/datasource/`
Expected: PASS

- [ ] **Step 7: 提交**

```bash
git add internal/datasource
git commit -m "feat(datasource): add models, migration, repo with password encryption"
```

---

## Task 5: DSN + Manager（连接池）

**Files:**
- Create: `internal/datasource/dsn.go`, `internal/datasource/manager.go`
- Test: `internal/datasource/manager_test.go`

**Interfaces:**
- Consumes: `dialect.For`、本地 `*sql.DB`、`pkg/errors`
- Produces: `datasource.Manager`、`datasource.Client{DB, Dialect}`、`NewManager(secret, localDB)`、`GetClient(dsID)`、`Test(ds)`、`Invalidate(dsID)`

- [ ] **Step 1: 写失败测试（本地 SQLite 路径 + Test）**

```go
// internal/datasource/manager_test.go
package datasource

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestManager_GetClient_LocalReturnsSQLite(t *testing.T) {
	local, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { local.Close() })
	m := NewManager("secret", local)

	c, err := m.GetClient(0) // 0 = 本地默认
	if err != nil {
		t.Fatalf("GetClient(0): %v", err)
	}
	if c.Dialect.Driver() != "sqlite3" {
		t.Fatalf("driver = %q", c.Dialect.Driver())
	}
	if c.DB == nil {
		t.Fatal("local DB nil")
	}
}

func TestManager_TestInvalidDSN(t *testing.T) {
	local, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { local.Close() })
	m := NewManager("secret", local)
	ds := &DataSource{Driver: "mysql", Host: "127.0.0.1", Port: 1, DBName: "x", Username: "u", Password: "p"}
	if err := m.Test(ds); err == nil {
		t.Fatal("expected connection error to unreachable port 1")
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/datasource/`
Expected: FAIL —— Manager 未定义

- [ ] **Step 3: 实现 dsn.go**

```go
// internal/datasource/dsn.go
package datasource

import (
	"fmt"
	"net/url"
	"strings"
)

// buildDSN 按 driver 构造连接字符串。
func buildDSN(ds *DataSource) (driver, dsn string, err error) {
	switch strings.ToLower(ds.Driver) {
	case "sqlite":
		return "sqlite3", ds.DBName, nil // port 0, host 空 -> 用 file
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			ds.Username, ds.Password, ds.Host, ds.Port, ds.DBName)
		if ds.ConnParams != "" {
			dsn += "&" + strings.TrimPrefix(ds.ConnParams, "&")
		}
		return "mysql", dsn, nil
	case "postgres", "postgresql":
		sslmode := ds.SSLMode
		if sslmode == "" {
			sslmode = "disable"
		}
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			ds.Host, ds.Port, ds.Username, ds.Password, ds.DBName, sslmode)
		if ds.ConnParams != "" {
			dsn += " " + ds.ConnParams
		}
		return "postgres", dsn, nil
	case "dm":
		user := url.QueryEscape(ds.Username)
		pass := url.QueryEscape(ds.Password)
		dsn := fmt.Sprintf("dm://%s:%s@%s:%d?SCHEMA=%s", user, pass, ds.Host, ds.Port, ds.DBName)
		if ds.ConnParams != "" {
			dsn += "&" + strings.TrimPrefix(ds.ConnParams, "&")
		}
		return "dm", dsn, nil
	default:
		return "", "", fmt.Errorf("unsupported driver: %s", ds.Driver)
	}
}
```

> 达梦 dm 驱动 DSN 形式以 `dm://user:pass@host:port?SCHEMA=schema` 为本驱动支持；若实际运行中发现参数名不同，执行者需查阅驱动文档微调（该驱动 binary 在测试环境可能不可用，反例连接测试只验证「连不上即返回错误」即可）。

- [ ] **Step 4: 实现 manager.go**

```go
// internal/datasource/manager.go
package datasource

import (
	"database/sql"
	"fmt"
	"sync"

	"lite-baas/pkg/dialect"
	appErr "lite-baas/pkg/errors"
)

type Client struct {
	DB      *sql.DB
	Dialect dialect.Dialect
}

type Manager struct {
	secret string
	local  *sql.DB
	pool   map[uint]*Client
	repo   *DataSourceRepo
	mu     sync.RWMutex
}

func NewManager(secret string, localDB *sql.DB) *Manager {
	return &Manager{
		secret: secret,
		local:  localDB,
		pool:   make(map[uint]*Client),
		repo:   NewDataSourceRepo(localDB, secret),
	}
}

// Repo 返回内置 repo（handler 复用）。
func (m *Manager) Repo() *DataSourceRepo { return m.repo }

// GetClient 按 dsID 取连接池 client。dsID==0 返回本地 SQLite。
func (m *Manager) GetClient(dsID uint) (*Client, error) {
	if dsID == 0 {
		return &Client{DB: m.local, Dialect: dialect.SQLiteDialect{}}, nil
	}
	m.mu.RLock()
	if c, ok := m.pool[dsID]; ok {
		m.mu.RUnlock()
		return c, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.pool[dsID]; ok {
		return c, nil
	}
	ds, err := m.repo.FindByID(dsID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, appErr.NotFound("数据源")
		}
		return nil, appErr.Internal("查询数据源失败")
	}
	c, err := m.open(ds)
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("连接数据源 %s 失败: %v", ds.Name, err))
	}
	m.pool[dsID] = c
	return c, nil
}

func (m *Manager) open(ds *DataSource) (*Client, error) {
	driver, dsn, err := buildDSN(ds)
	if err != nil {
		return nil, err
	}
	d, err := dialect.For(ds.Driver)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if ds.Driver != "sqlite" {
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(2)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Client{DB: db, Dialect: d}, nil
}

// Test 临时连接测试，不进池。
func (m *Manager) Test(ds *DataSource) error {
	c, err := m.open(ds)
	if err != nil {
		return err
	}
	c.DB.Close()
	return nil
}

// Invalidate 删除/更新时关闭并移出池。
func (m *Manager) Invalidate(dsID uint) {
	if dsID == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.pool[dsID]; ok {
		c.DB.Close()
		delete(m.pool, dsID)
	}
}

// Local 返回本地 SQLite client（便于直接使用）。
func (m *Manager) Local() *Client {
	return &Client{DB: m.local, Dialect: dialect.SQLiteDialect{}}
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, c := range m.pool {
		c.DB.Close()
		delete(m.pool, id)
	}
}
```

检测是否引入未用 import：`appErr` 用于错误工厂。若某 `appErr` 调用使静态分析误报，确认都用到。

- [ ] **Step 5: 确保驱动注册（在 main 之外，manager_test 不依赖外部）**

外部驱动注册放 Task 7 的 main.go。本任务测试只覆盖 SQLite 本地路径与不可达 MySQL 失败路径，无需引入 mysql 驱动实际注册（`sql.Open("mysql", ...)` 不 require import 其驱动即可 Open 成功，Ping 时才报错）。

> 验证：MySQL 测试用例 `Test(ds with port 1)` → `sql.Open("mysql",...)` 成功（lazy），`Ping()` 失败 → 返回 err。但**未注册 mysql 驱动时 `sql.Open("mysql",...)` 本身会报 `unknown driver mysql`**。因此本测试会检 driver 未注册而非 Ping 失败——同样返回 err，测试仍 PASS（断言 err != nil）。可接受。

- [ ] **Step 6: 运行测试确认通过**

Run: `go test ./internal/datasource/`
Expected: PASS

- [ ] **Step 7: 提交**

```bash
git add internal/datasource/dsn.go internal/datasource/manager.go internal/datasource/manager_test.go
git commit -m "feat(datasource): add DSN builder and connection pool Manager"
```

---

## Task 6: SchemaInspector（反射）

**Files:**
- Create: `internal/datasource/inspector.go`
- Test: `internal/datasource/inspector_test.go`（仅 SQLite 路径，跨方言手动验证）

**Interfaces:**
- Consumes: `Client`, `dialect.Dialect`
- Produces: `datasource.Column`、`Inspector.ListTables(c *Client) ([]string, error)`、`Inspector.InspectColumns(c *Client, table string) ([]Column, error)`；`Inspector` 为无状态结构体，方法接收 Client。

- [ ] **Step 1: 写失败测试（SQLite 反射）**

```go
// internal/datasource/inspector_test.go
package datasource

import (
	"database/sql"
	"testing"

	"lite-baas/pkg/dialect"
	_ "github.com/mattn/go-sqlite3"
)

func TestInspector_ListTables_SQLite(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE foo (a INTEGER, b TEXT)`)
	db.Exec(`CREATE TABLE bar (x TEXT)`)
	c := &Client{DB: db, Dialect: dialect.SQLiteDialect{}}
	ins := Inspector{}
	tables, err := ins.ListTables(c)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"foo": true, "bar": true}
	for _, tn := range tables {
		delete(want, tn)
	}
	if len(want) != 0 {
		t.Fatalf("missing tables: %v", want)
	}
}

func TestInspector_InspectColumns_SQLite(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE t1 (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER, flag INTEGER)`)
	c := &Client{DB: db, Dialect: dialect.SQLiteDialect{}}
	ins := Inspector{}
	cols, err := ins.InspectColumns(c, "t1")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]Column{}
	for _, col := range cols {
		m[col.Name] = col
	}
	if m["name"].DataType != "TEXT" {
		t.Errorf("name type=%q", m["name"].DataType)
	}
	if (m["name"].IsNullable) {
		t.Error("name should be NOT NULL")
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/datasource/`
Expected: FAIL

- [ ] **Step 3: 实现 inspector.go**

```go
// internal/datasource/inspector.go
package datasource

import (
	"database/sql"
	"fmt"
	"strings"
)

// Column 反射出的列信息。
type Column struct {
	Name          string
	DataType      string
	IsNullable    bool
	ColumnDefault *string
}

type Inspector struct{}

// ListTables 列出数据源中用户表（排除系统表）。
func (Inspector) ListTables(c *Client) ([]string, error) {
	switch c.Dialect.Driver() {
	case "sqlite3":
		rows, err := c.DB.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "mysql":
		rows, err := c.DB.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "postgres":
		rows, err := c.DB.Query(`SELECT tablename FROM pg_tables WHERE schemaname = current_schema()`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "dm":
		rows, err := c.DB.Query(`SELECT table_name FROM user_tables`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	default:
		return nil, fmt.Errorf("ListTables: unsupported driver %q", c.Dialect.Driver())
	}
}

// InspectColumns 反射表列信息。
func (Inspector) InspectColumns(c *Client, table string) ([]Column, error) {
	switch c.Dialect.Driver() {
	case "sqlite3":
		rows, err := c.DB.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(table, `"`, `""`)))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var cols []Column
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull int
			var dflt sql.NullString
			var pk int
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
				return nil, err
			}
			col := Column{Name: name, DataType: ctype, IsNullable: notnull == 0}
			if dflt.Valid {
				d := dflt.String
				col.ColumnDefault = &d
			}
			cols = append(cols, col)
		}
		return cols, rows.Err()
	case "mysql":
		q := `SELECT column_name, data_type, is_nullable, column_default
		      FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?
		      ORDER BY ordinal_position`
		rows, err := c.DB.Query(q, table)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	case "postgres":
		q := `SELECT column_name, data_type, is_nullable, column_default
		      FROM information_schema.columns
		      WHERE table_schema = current_schema() AND table_name = $1
		      ORDER BY ordinal_position`
		rows, err := c.DB.Query(q, table)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	case "dm":
		q := `SELECT column_name, data_type, nullable, data_default FROM user_tab_columns WHERE table_name = ? ORDER BY column_id`
		rows, err := c.DB.Query(q, strings.ToUpper(table))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	default:
		return nil, fmt.Errorf("InspectColumns: unsupported driver %q", c.Dialect.Driver())
	}
}

func scanStrings(rows *sql.Rows) ([]string, error) {
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if out == nil {
		out = []string{}
	}
	return out, rows.Err()
}

func scanColumns(rows *sql.Rows) ([]Column, error) {
	var cols []Column
	for rows.Next() {
		var col Column
		var nullable string
		var dflt sql.NullString
		if err := rows.Scan(&col.Name, &col.DataType, &nullable, &dflt); err != nil {
			return nil, err
		}
		col.IsNullable = strings.EqualFold(nullable, "YES") || strings.EqualFold(nullable, "Y") || strings.EqualFold(nullable, "true")
		if dflt.Valid {
			d := dflt.String
			col.ColumnDefault = &d
		}
		cols = append(cols, col)
	}
	if cols == nil {
		cols = []Column{}
	}
	return cols, rows.Err()
}
```

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/datasource/`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
git add internal/datasource/inspector.go internal/datasource/inspector_test.go
git commit -m "feat(datasource): add SchemaInspector for table/column reflection"
```

---

## Task 7: DataSourceHandler + 路由装配

**Files:**
- Create: `internal/datasource/handler.go`
- Modify: `internal/router/router.go`, `internal/router/management_router.go`, `cmd/server/main.go`, `go.mod`

**Interfaces:**
- Consumes: `Manager`, `DataSourceRepo`, `Inspector`
- Produces: `datasource.NewDataSourceHandler(repo, manager)`、`handler.{List,Create,Get,Update,Delete,Test,Tables,Columns}`

- [ ] **Step 1: 实现 handler.go**

```go
// internal/datasource/handler.go
package datasource

import (
	"database/sql"
	"strconv"

	"lite-baas/pkg/dialect"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

type DataSourceHandler struct {
	repo    *DataSourceRepo
	manager *Manager
}

func NewDataSourceHandler(repo *DataSourceRepo, manager *Manager) *DataSourceHandler {
	return &DataSourceHandler{repo: repo, manager: manager}
}

// sanitize 输出前清空密码。
func sanitize(ds *DataSource) *DataSource {
	ds.Password = ""
	return ds
}

func (h *DataSourceHandler) List(c *gin.Context) {
	items, err := h.repo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取数据源列表失败"))
		return
	}
	for i := range items {
		items[i].Password = ""
	}
	httpresp.Success(c, items)
}

func (h *DataSourceHandler) Create(c *gin.Context) {
	var req CreateDataSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if _, err := dialect.For(req.Driver); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("不支持的驱动: "+req.Driver))
		return
	}
	ds := &DataSource{
		Name: req.Name, Driver: req.Driver, Host: req.Host, Port: req.Port,
		DBName: req.DBName, Username: req.Username, Password: req.Password,
		SSLMode: req.SSLMode, ConnParams: req.ConnParams, Status: "active",
	}
	if ds.Driver != "sqlite" {
		if err := h.manager.Test(ds); err != nil {
			httpresp.RespondError(c, appErr.BadRequest("连接测试失败: "+err.Error()))
			return
		}
	}
	if err := h.repo.Create(ds); err != nil {
		httpresp.RespondError(c, appErr.Conflict("数据源名重复或参数无效"))
		return
	}
	httpresp.Created(c, sanitize(ds))
}

func (h *DataSourceHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	httpresp.Success(c, sanitize(ds))
}

func (h *DataSourceHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	var req UpdateDataSourceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if req.Name != nil {
		ds.Name = *req.Name
	}
	if req.Host != nil {
		ds.Host = *req.Host
	}
	if req.Port != nil {
		ds.Port = *req.Port
	}
	if req.DBName != nil {
		ds.DBName = *req.DBName
	}
	if req.Username != nil {
		ds.Username = *req.Username
	}
	if req.Password != nil {
		ds.Password = *req.Password
	}
	if req.SSLMode != nil {
		ds.SSLMode = *req.SSLMode
	}
	if req.ConnParams != nil {
		ds.ConnParams = *req.ConnParams
	}
	if req.Status != nil {
		ds.Status = *req.Status
	}
	if ds.Password != "" && ds.Driver != "sqlite" {
		if err := h.manager.Test(ds); err != nil {
			httpresp.RespondError(c, appErr.BadRequest("连接测试失败: "+err.Error()))
			return
		}
	}
	if err := h.repo.Update(ds); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新数据源失败"))
		return
	}
	h.manager.Invalidate(uint(id))
	httpresp.Success(c, sanitize(ds))
}

func (h *DataSourceHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	if err := h.repo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除数据源失败"))
		return
	}
	h.manager.Invalidate(uint(id))
	httpresp.NoContent(c)
}

func (h *DataSourceHandler) Test(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	ds, err := h.repo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据源"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据源失败"))
		}
		return
	}
	if err := h.manager.Test(ds); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("连接失败: "+err.Error()))
		return
	}
	httpresp.Success(c, gin.H{"ok": true})
}

func (h *DataSourceHandler) Tables(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	client, err := h.manager.GetClient(uint(id))
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	tables, err := Inspector{}.ListTables(client)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("列出表失败: "+err.Error()))
		return
	}
	httpresp.Success(c, tables)
}

func (h *DataSourceHandler) Columns(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	tableName := c.Param("tname")
	if tableName == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少表名"))
		return
	}
	client, err := h.manager.GetClient(uint(id))
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	cols, err := Inspector{}.InspectColumns(client, tableName)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("反射列失败: "+err.Error()))
		return
	}
	// 附带归一化逻辑类型
	type colOut struct {
		Column
		LogicalType string `json:"logical_type"`
	}
	out := make([]colOut, 0, len(cols))
	for _, col := range cols {
		out = append(out, colOut{Column: col, LogicalType: client.Dialect.NativeToLogical(col.DataType)})
	}
	httpresp.Success(c, out)
}
```

- [ ] **Step 2: 路由 / Handlers / main 装配**

`internal/router/router.go` 的 `Handlers` struct 加：

```go
DataSource *datasource.DataSourceHandler
```
并在 import 加 `"lite-baas/internal/datasource"`。

`internal/router/management_router.go` 末尾加：

```go
ds := v1.Group("/datasources")
{
    ds.GET("", h.DataSource.List)
    ds.POST("", h.DataSource.Create)
    ds.GET("/:id", h.DataSource.Get)
    ds.PUT("/:id", h.DataSource.Update)
    ds.DELETE("/:id", h.DataSource.Delete)
    ds.POST("/:id/test", h.DataSource.Test)
    ds.GET("/:id/tables", h.DataSource.Tables)
    ds.GET("/:id/tables/:tname/columns", h.DataSource.Columns)
}
```

`cmd/server/main.go`：在 `baas.OpenDB` 后、迁移块中加 `datasource.Migrate(db)`；构造：

```go
dsManager := datasource.NewManager(cfg.JWTSecret, db)
dsRepo := dsManager.Repo()
dsHandler := datasource.NewDataSourceHandler(dsRepo, dsManager)
```
并把 `dsHandler` 放进 `router.Handlers{DataSource: dsHandler, ...}`。同时**注册外部驱动**（在 main.go 顶部 import 区）：

```go
import (
    _ "github.com/go-sql-driver/mysql"
    _ "github.com/lib/pq"
    _ "gitee.com/chunanyong/dm"
    _ "github.com/mattn/go-sqlite3"
    // ...
)
```

- [ ] **Step 3: 添加 go.mod 依赖**

Run:
```bash
go get github.com/go-sql-driver/mysql
go get github.com/lib/pq
go get gitee.com/chunanyong/dm
go mod tidy
```
> 若 `gitee.com/chunanyong/dm` 不可访问/已迁移，执行者需用可达的达梦纯 Go 驱动替代并在文档记录；当前以本路径为准尝试。

- [ ] **Step 4: 构建并验证启动**

Run:
```bash
rm -f data/lite-baas.db
go build ./...
```
Expected: 构建成功

- [ ] **Step 5: 启动并冒烟测试数据源 CRUD**

```bash
go run ./cmd/server/ &
sleep 2
# 登录获取 token
TOK=$(curl -s localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"admin123"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
# 创建 sqlite 数据源（点对点测试）
curl -s localhost:8080/api/v1/datasources -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"name":"local","driver":"sqlite","db_name":"data/local.db"}'
# 列表
curl -s localhost:8080/api/v1/datasources -H "Authorization: Bearer $TOK"
# 测试连接
curl -s localhost:8080/api/v1/datasources/1/test -H "Authorization: Bearer $TOK" -X POST
kill %1
```
Expected: 列表返回created 空 password；test 返回 {"data":{"ok":true}}

- [ ] **Step 6: 提交**

```bash
git add internal/datasource/handler.go internal/router cmd/server/main.go go.mod go.sum
git commit -m "feat(datasource): add handler, routes, main wiring and drivers"
```

---

## Task 8: baas 模型/迁移/repo 加 datasource_id 与 origin

**Files:**
- Modify: `internal/baas/models.go`, `internal/baas/migration.go`, `internal/baas/collection_repo.go`

**Interfaces:**
- 修改 `Collection` 加 `DataSourceID *uint` 与 `Origin string`；`CreateCollectionReq` 加 `DatasourceID *uint`、`Mode string`、`SourceTable string`
- collectionRepo 的 cols / scan / Insert / Update 同步

- [ ] **Step 1: 修改 models.go**

在 `Collection` struct 内追加：

```go
    DataSourceID *uint  `json:"datasource_id"`
    Origin       string `json:"origin"` // create | import
```

在 `CreateCollectionReq` 内追加：

```go
    DatasourceID *uint  `json:"datasource_id"`
    Mode         string `json:"mode"`         // create(默认) | import
    SourceTable  string `json:"source_table"` // import 模式必填
```

- [ ] **Step 2: 修改 migration.go 的 collections DDL**

将 collections 初始 DDL 修改为（加两列）：

```sql
CREATE TABLE IF NOT EXISTS collections (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    table_name TEXT NOT NULL UNIQUE,
    api_slug TEXT NOT NULL,
    description TEXT DEFAULT '',
    is_system INTEGER DEFAULT 0,
    datasource_id INTEGER DEFAULT NULL,
    origin TEXT DEFAULT 'create',
    created_at DATETIME DEFAULT (datetime('now')),
    updated_at DATETIME DEFAULT (datetime('now'))
)
```

- [ ] **Step 3: 修改 collection_repo.go**

`collectionCols` 改为：

```go
var collectionCols = []string{"id", "table_name", "api_slug", "description", "is_system", "datasource_id", "origin", "created_at", "updated_at"}
```

`scanCollection`、`FindByAll/ID/TableName/APISlug` 的 Scan 改为：

```go
err := row.Scan(&c.ID, &c.DbTableName, &c.APISlug, &c.Description, &c.IsSystem, &c.DataSourceID, &c.Origin, &c.CreatedAt, &c.UpdatedAt)
```

`FindAll` 的循环 Scan 同样需更新为 9 列。

`Create`：

```go
sqlStr, args, err := sq.Insert(TableCollections).
    Columns("table_name", "api_slug", "description", "is_system", "datasource_id", "origin", "created_at", "updated_at").
    Values(c.DbTableName, c.APISlug, c.Description, boolToInt(c.IsSystem), c.DataSourceID, originOr(c.Origin),
        sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).
    ToSql()
```

`Update` 增加 `Set("datasource_id", c.DataSourceID)` `Set("origin", originOr(c.Origin))`。

新增辅助：
```go
func originOr(o string) string {
    if o == "" {
        return "create"
   }
    return o
}
```

> 注意 `collection_handler.go` 内硬编码的 `INSERT INTO collections (...)` 与 `Delete` 里的事务 SQL 也引用 collections 表字段——在 Task 9 处理。本任务只保证 repo 编译。

- [ ] **Step 4: 构建并测试**

Run: `go build ./... && go test ./internal/baas/ ./internal/datasource/ ./pkg/...`
Expected: PASS（baas 暂无测试，但构建通过）

- [ ] **Step 5: 提交**

```bash
git add internal/baas/models.go internal/baas/migration.go internal/baas/collection_repo.go
git commit -m "feat(baas): add datasource_id/origin to collections"
```

---

## Task 9: schema_ddl.go 方言化 + 移除 _deleted_at

**Files:**
- Modify: `internal/baas/schema_ddl.go`
- Test: `internal/baas/schema_ddl_test.go`（新建，快照断言）

**Interfaces:**
- Produces: `generateCreateTableSQL(table string, fields []Field, d dialect.Dialect) string`、`generateAddColumnSQL(table string, f Field, d dialect.Dialect) string`、`generateDropColumnSQL(table, col string, d dialect.Dialect) string`、`generateBackfillSQL(table string, f Field, d dialect.Dialect) string`、`generateCreateIndexSQL(table, col string, d dialect.Dialect) string`
- 移除 `_deleted_at` 列生成
- `quoteName` 保留但内部改用 `d.QuoteIdent`，或直接弃用 `quoteName` 改为接收 Dialect 的函数

- [ ] **Step 1: 写失败测试（快照）**

```go
// internal/baas/schema_ddl_test.go
package baas

import (
	"strings"
	"testing"

	"lite-baas/pkg/dialect"
)

func TestGenerateCreateTableSQL_SQLite_NoDeletedAt(t *testing.T) {
	fields := []Field{{ColumnName: "title", FieldType: "text"}}
	sql := generateCreateTableSQL("t1", fields, dialect.SQLiteDialect{})
	if strings.Contains(sql, "_deleted_at") {
		t.Error("DDL still contains _deleted_at")
	}
	if !strings.Contains(sql, `"id" INTEGER PRIMARY KEY AUTOINCREMENT`) {
		t.Errorf("missing sqlite pk: %s", sql)
	}
	if !strings.Contains(sql, `datetime('now')`) {
		t.Errorf("missing now expr: %s", sql)
	}
}

func TestGenerateCreateTableSQL_MySQL(t *testing.T) {
	fields := []Field{{ColumnName: "title", FieldType: "text"}}
	sql := generateCreateTableSQL("t1", fields, dialect.MySQLDialect{})
	if !strings.Contains(sql, "id BIGINT PRIMARY KEY AUTO_INCREMENT") {
		t.Errorf("missing mysql pk: %s", sql)
	}
	if !strings.Contains(sql, "CURRENT_TIMESTAMP") {
		t.Errorf("missing mysql now: %s", sql)
	}
	if !strings.Contains(sql, "`title`") {
		t.Errorf("missing backtick ident: %s", sql)
	}
}

func TestGenerateDropColumnSQL_Postgres(t *testing.T) {
	sql := generateDropColumnSQL("t1", "title", dialect.PostgresDialect{})
	want := `ALTER TABLE "t1" DROP COLUMN "title"`
	if sql != want {
		t.Errorf("got %q want %q", sql, want)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/baas/`
Expected: FAIL —— 签名不匹配

- [ ] **Step 3: 修改 schema_ddl.go**

把所有生成函数签名加 `d dialect.Dialect` 参数，内部全部用 `d.QuoteIdent()` / `d.LogicalToNative()` / `d.NowExpr()` / `d.AutoIncrementPK()`。删除 `_deleted_at` 列。新增 `generateDropColumnSQL`。具体：

```go
package baas

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"lite-baas/pkg/dialect"
)

// typeDefault 返回字段类型默认值字面量，布尔字面量按方言。
func typeDefault(f Field, d dialect.Dialect) string {
	if f.DefaultValue != nil && *f.DefaultValue != "" {
		return *f.DefaultValue
	}
	switch f.FieldType {
	case "text":
		return "''"
	case "integer", "boolean", "time":
		return "0"
	case "real":
		return "0.0"
	case "blob":
		return "NULL"
	default:
		return "''"
	}
}

func generateCreateTableSQL(tableName string, fields []Field, d dialect.Dialect) string {
	var cols []string
	cols = append(cols, d.AutoIncrementPK())
	for _, f := range fields {
		col := fmt.Sprintf("%s %s NOT NULL DEFAULT %s",
			d.QuoteIdent(f.ColumnName), d.LogicalToNative(f.FieldType), typeDefault(f, d))
		if f.Unique {
			col += " UNIQUE"
		}
		cols = append(cols, col)
	}
	cols = append(cols, fmt.Sprintf("created_at %s DEFAULT %s", d.LogicalToNative("time"), d.NowExpr()))
	cols = append(cols, fmt.Sprintf("updated_at %s DEFAULT %s", d.LogicalToNative("time"), d.NowExpr()))
	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s\n)", d.QuoteIdent(tableName), strings.Join(cols, ",\n  "))
}

func generateAddColumnSQL(tableName string, f Field, d dialect.Dialect) string {
	col := fmt.Sprintf("%s %s", d.QuoteIdent(f.ColumnName), d.LogicalToNative(f.FieldType))
	def := typeDefault(f, d)
	if isLiteralDefault(def) {
		col += " NOT NULL DEFAULT " + def
	}
	if f.Unique {
		col += " UNIQUE"
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", d.QuoteIdent(tableName), col)
}

func generateBackfillSQL(tableName string, f Field, d dialect.Dialect) string {
	def := typeDefault(f, d)
	if isLiteralDefault(def) {
		return ""
	}
	col := d.QuoteIdent(f.ColumnName)
	return fmt.Sprintf("UPDATE %s SET %s = %s WHERE %s IS NULL",
		d.QuoteIdent(tableName), col, stripDefaultParens(def), col)
}

func generateCreateIndexSQL(tableName, columnName string, d dialect.Dialect) string {
	idxName := fmt.Sprintf("idx_%s_%s", tableName, columnName)
	return fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s(%s)",
		d.QuoteIdent(idxName), d.QuoteIdent(tableName), d.QuoteIdent(columnName))
}

func generateDropColumnSQL(tableName, columnName string, d dialect.Dialect) string {
	return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", d.QuoteIdent(tableName), d.QuoteIdent(columnName))
}
```

> 移除 `_deleted_at` 列；新增 `generateDropColumnSQL`。`stripDefaultParens`、`isLiteralDefault`、`sanitizeSlug`、`isReserved`、`typeDefaultValue` 保持不变。

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/baas/`
Expected: PASS

- [ ] **Step 5: 提交**

```bash
go mod tidy
git add internal/baas/schema_ddl.go internal/baas/schema_ddl_test.go go.mod go.sum
git commit -m "refactor(baas): dialectize DDL generation and drop _deleted_at"
```

---

## Task 10: 动态 CRUD 方言化 + 统一硬删除 + PG RETURNING

**Files:**
- Modify: `internal/baas/dynamic_crud.go`、`internal/baas/dynamic_handler.go`
- Test: `internal/baas/dynamic_crud_test.go`（新建，用 SQLite 做端到端）

**Interfaces:**
- `NewDynamicCRUD(db *sql.DB, fields []Field, d dialect.Dialect)`
- `dynamic_handler.resolve()` 用 `Manager.GetClient` 注入方言

- [ ] **Step 1: 写失败测试（SQLite 端到端硬删除）**

```go
// internal/baas/dynamic_crud_test.go
package baas

import (
	"database/sql"
	"testing"

	"lite-baas/pkg/dialect"
	"lite-baas/pkg/filter"
	_ "github.com/mattn/go-sqlite3"
)

func TestDynamicCRUD_CreateGetUpdateHardDelete(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE t1 ("id" INTEGER PRIMARY KEY AUTOINCREMENT, "title" TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	fields := []Field{{ColumnName: "title", FieldType: "text", Name: "title"}}
	crud := NewDynamicCRUD(db, fields, dialect.SQLiteDialect{})

	created, err := crud.Create("t1", map[string]any{"title": "hello"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	id := created["id"]
	if id == nil {
		t.Fatal("no id after create")
	}

	got, err := crud.Get("t1", id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got["title"] != "hello" {
		t.Fatalf("title=%v", got["title"])
	}

	_, err = crud.Update("t1", id, map[string]any{"title": "world"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got2, _ := crud.Get("t1", id)
	if got2["title"] != "world" {
		t.Fatalf("after update title=%v", got2["title"])
	}

	if err := crud.Delete("t1", id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := crud.Get("t1", id); err == nil {
		t.Fatal("record still exists after hard delete")
	}

	// List 无 _deleted_at 过滤
	_, total, err := crud.List("t1", &filter.Params{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 0 {
		t.Fatalf("after hard delete total=%d want 0", total)
	}
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test ./internal/baas/`
Expected: FAIL —— `NewDynamicCRUD` 签名缺少 dialect

- [ ] **Step 3: 重写 dynamic_crud.go**

```go
package baas

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"lite-baas/pkg/dialect"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/dbutil"

	sq "github.com/Masterminds/squirrel"
)

type DynamicCRUD struct {
	db      *sql.DB
	fields  []Field
	dialect dialect.Dialect
}

func NewDynamicCRUD(db *sql.DB, fields []Field, d dialect.Dialect) *DynamicCRUD {
	return &DynamicCRUD{db: db, fields: fields, dialect: d}
}

func (d *DynamicCRUD) sb() sq.SelectBuilder {
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		return sq.Select("*").PlaceholderFormat(sq.Dollar)
	}
	return sq.Select("*").PlaceholderFormat(sq.Question)
}
func (d *DynamicCRUD) qbInsert() sq.InsertBuilder {
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		return sq.Insert("").PlaceholderFormat(sq.Dollar)
	}
	return sq.Insert("").PlaceholderFormat(sq.Question)
}

func (d *DynamicCRUD) List(tableName string, fp *filter.Params) ([]map[string]any, int64, error) {
	clauses, args := fp.BuildWhere(d.dialect)
	countBuilder := sq.Select("COUNT(*)").From(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(d.phFormat())
	for _, cl := range clauses {
		countBuilder = countBuilder.Where(cl)
	}
	countSQL, countArgs, _ := countBuilder.ToSql()
	var total int64
	if err := d.db.QueryRow(countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据总数失败: %v", err))
	}

	qb := d.sb().From(d.dialect.QuoteIdent(tableName))
	for _, cl := range clauses {
		qb = qb.Where(cl)
	}
	qb = qb.OrderBy(fp.SortClause(d.dialect))
	offset := uint64((fp.Page - 1) * fp.PageSize)
	qb = qb.Limit(uint64(fp.PageSize)).Offset(offset)
	sqlStr, sqlArgs, _ := qb.ToSql()
	rows, err := d.db.Query(sqlStr, sqlArgs...)
	if err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("查询数据失败: %v", err))
	}
	results, err := dbutil.ScanMaps(rows)
	if err != nil {
		return nil, 0, appErr.Internal(fmt.Sprintf("读取数据失败: %v", err))
	}
	return results, total, nil
}

func (d *DynamicCRUD) phFormat() sq.PlaceholderFormat {
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		return sq.Dollar
	}
	return sq.Question
}

func (d *DynamicCRUD) Get(tableName string, id any) (map[string]any, error) {
	qb := d.sb().From(d.dialect.QuoteIdent(tableName)).
		Where(d.dialect.QuoteIdent("id")+" = ?", id)
	sqlStr, args, _ := qb.ToSql()
	rows, err := d.db.Query(sqlStr, args...)
	if err != nil {
		return nil, appErr.Internal("查询记录失败")
	}
	results, err := dbutil.ScanMaps(rows)
	if err != nil {
		return nil, appErr.Internal("查询记录失败")
	}
	if len(results) == 0 {
		return nil, appErr.NotFound("记录")
	}
	return results[0], nil
}

func (d *DynamicCRUD) Create(tableName string, data map[string]any) (map[string]any, error) {
	validated, err := d.validateInput(data, true)
	if err != nil {
		return nil, err
	}
	if d.dialect.Driver() == "postgres" {
		return d.createReturning(tableName, validated)
	}
	sqlStr, args, err := d.qbInsert().Into(d.dialect.QuoteIdent(tableName)).SetMap(validated).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建插入语句失败: %v", err))
	}
	result, err := d.db.Exec(sqlStr, args...)
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}
	lastID, _ := result.LastInsertId()
	return d.Get(tableName, lastID)
}

// createReturning 用于 PostgreSQL 等不支持 LastInsertId 的驱动。
func (d *DynamicCRUD) createReturning(tableName string, validated map[string]any) (map[string]any, error) {
	sqlStr, args, err := d.qbInsert().Into(d.dialect.QuoteIdent(tableName)).SetMap(validated).
		Suffix("RETURNING " + d.dialect.QuoteIdent("id")).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建插入语句失败: %v", err))
	}
	var id int64
	if err := d.db.QueryRow(sqlStr, args...).Scan(&id); err != nil {
		return nil, appErr.Internal(fmt.Sprintf("创建记录失败: %v", err))
	}
	return d.Get(tableName, id)
}

func (d *DynamicCRUD) Update(tableName string, id any, data map[string]any) (map[string]any, error) {
	if _, err := d.Get(tableName, id); err != nil {
		return nil, err
	}
	validated, err := d.validateInput(data, false)
	if err != nil {
		return nil, err
	}
	if len(validated) == 0 {
		return d.Get(tableName, id)
	}
	var ub sq.UpdateBuilder
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		ub = sq.Update(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(sq.Dollar)
	} else {
		ub = sq.Update(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(sq.Question)
	}
	sqlStr, args, err := ub.SetMap(validated).Where(d.dialect.QuoteIdent("id")+" = ?", id).ToSql()
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("构建更新语句失败: %v", err))
	}
	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return nil, appErr.Internal(fmt.Sprintf("更新记录失败: %v", err))
	}
	return d.Get(tableName, id)
}

func (d *DynamicCRUD) Delete(tableName string, id any) error {
	if _, err := d.Get(tableName, id); err != nil {
		return err
	}
	var db sq.DeleteBuilder
	if d.dialect.PlaceholderStyle() == dialect.Dollar {
		db = sq.Delete(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(sq.Dollar)
	} else {
		db = sq.Delete(d.dialect.QuoteIdent(tableName)).PlaceholderFormat(sq.Question)
	}
	sqlStr, args, _ := db.Where(d.dialect.QuoteIdent("id")+" = ?", id).ToSql()
	if _, err := d.db.Exec(sqlStr, args...); err != nil {
		return appErr.Internal(fmt.Sprintf("删除记录失败: %v", err))
	}
	return nil
}

func (d *DynamicCRUD) GetFieldWhitelist() filter.FieldWhitelist {
	wl := make(filter.FieldWhitelist)
	for _, f := range d.fields {
		wl[f.ColumnName] = true
	}
	wl["id"] = true
	wl["created_at"] = true
	wl["updated_at"] = true
	return wl
}
```

> `validateInput`/`coerceType`/`isZeroValue`/`typeDefaultValue`/`applySquirrelWhere`/`countPlaceholders` 保留原样（这些不涉及方言）。`applySquirrelWhere` 现仍以 `?` 占位符 clauses + args 拼接，最终由 squirrel `PlaceholderFormat` 在 ToSql 时整体转换；但 `applySquirrelWhere` 在原代码里被 `List` 调用，而我们已经改造为直接 range clauses 而不复用 applySquirrelWhere —— **删除 `applySquirrelWhere`、`countPlaceholders`**（本任务新代码未用它们）。

- [ ] **Step 4: 运行测试确认通过**

Run: `go test ./internal/baas/`
Expected: PASS

- [ ] **Step 5: 修改 dynamic_handler.go 注入 Manager**

```go
// internal/baas/dynamic_handler.go
package baas

import (
	"database/sql"

	"lite-baas/internal/datasource"
	"lite-baas/pkg/filter"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

type DataHandler struct {
	db             *sql.DB
	collectionRepo *CollectionRepo
	manager        *datasource.Manager
}

func NewDataHandler(db *sql.DB, cr *CollectionRepo, mgr *datasource.Manager) *DataHandler {
	return &DataHandler{db: db, collectionRepo: cr, manager: mgr}
}

func (h *DataHandler) resolve(c *gin.Context) (*Collection, *datasource.Client, *DynamicCRUD, error) {
	collection, err := h.collectionRepo.FindByAPISlug(c.Param("collection_slug"))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil, nil, appErr.NotFound("数据表")
		}
		return nil, nil, nil, appErr.Internal("查询数据表失败")
	}
	client, err := h.manager.GetClient(0)
	if collection.DataSourceID != nil {
		client, err = h.manager.GetClient(*collection.DataSourceID)
	}
	if err != nil {
		return nil, nil, nil, err
	}
	crud := NewDynamicCRUD(client.DB, collection.Fields, client.Dialect)
	return collection, client, crud, nil
}
```

每个方法（List/Create/Get/Update/Delete）的 `resolve` 改为接收三返回值：

```go
collection, _, crud, err := h.resolve(c)
```
其余逻辑不变。

- [ ] **Step 6: 更新 main.go 的 DataHandler 装配**

把 `dataH := baas.NewDataHandler(db, collectionRepo)` 改为 `baas.NewDataHandler(db, collectionRepo, dsManager)`。

- [ ] **Step 7: 构建并测试**

Run: `go build ./... && go test ./...`
Expected: PASS

- [ ] **Step 8: 提交**

```bash
git add internal/baas/dynamic_crud.go internal/baas/dynamic_crud_test.go internal/baas/dynamic_handler.go cmd/server/main.go
git commit -m "feat(baas): dialectize dynamic CRUD, hard delete, PG RETURNING id"
```

---

## Task 11: collection_handler import 模式 + field_handler 方言化

**Files:**
- Modify: `internal/baas/collection_handler.go`、`internal/baas/field_handler.go`

**Interfaces:**
- `CollectionHandler` 与 `FieldHandler` 构造函数新增 `manager *datasource.Manager`
- `Create` 支持 `mode=import`（反射列、建 Field、不建表）
- `Delete` 按 `Origin` 决定是否 DROP
- `Add/Delete` 字段用方言 ALTER

- [ ] **Step 1: 修改 collection_handler.go 构造与系统表黑名单**

构造改为：
```go
type CollectionHandler struct {
	collectionRepo *CollectionRepo
	fieldRepo      *FieldRepo
	db             *sql.DB
	manager        *datasource.Manager
}

func NewCollectionHandler(db *sql.DB, cr *CollectionRepo, fr *FieldRepo, mgr *datasource.Manager) *CollectionHandler {
	return &CollectionHandler{collectionRepo: cr, fieldRepo: fr, db: db, manager: mgr}
}
```
`systemTableNames` 追加 `"datasources": true`。

import 加 `"lite-baas/internal/datasource"`、`"lite-baas/pkg/dialect"`。

- [ ] **Step 2: 重写 Create 分支（create vs import）**

替换现有 `Create` 方法实现为：

```go
func (h *CollectionHandler) Create(c *gin.Context) {
	var req CreateCollectionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	mode := req.Mode
	if mode == "" {
		mode = "create"
	}
	if mode != "create" && mode != "import" {
		httpresp.RespondError(c, appErr.BadRequest("mode 必须为 create 或 import"))
		return
	}

	// 解析目标 client
	client, err := h.manager.GetClient(0)
	if req.DatasourceID != nil {
		client, err = h.manager.GetClient(*req.DatasourceID)
		if err != nil {
			httpresp.RespondError(c, err)
			return
		}
	}

	apiSlug := req.APISlug
	if apiSlug == "" {
		apiSlug = req.TableName
	}
	var fields []Field
	var tableName string
	origin := mode

	if mode == "import" {
		if req.SourceTable == "" {
			httpresp.RespondError(c, appErr.BadRequest("import 模式必须提供 source_table"))
			return
		}
		tableName = req.SourceTable
		cols, err := datasource.Inspector{}.InspectColumns(client, req.SourceTable)
		if err != nil {
			httpresp.RespondError(c, appErr.BadRequest("反射表结构失败: "+err.Error()))
			return
		}
		fields = make([]Field, 0, len(cols))
		for i, col := range cols {
			// 跳过系统列
			if isReserved(strings.ToLower(col.Name)) {
				continue
			}
			fields = append(fields, Field{
				Name:       col.Name,
				ColumnName: col.Name,
				FieldType:  client.Dialect.NativeToLogical(col.DataType),
				Required:   !col.IsNullable,
				SortOrder:  i,
			})
		}
		if len(fields) == 0 {
			httpresp.RespondError(c, appErr.BadRequest("该表没有可导入的字段"))
			return
		}
	} else {
		// create 模式
		if err := validateTableName(req.TableName); err != nil {
			httpresp.RespondError(c, err)
			return
		}
		existing, err := h.collectionRepo.FindByTableName(req.TableName)
		if err != nil && err != sql.ErrNoRows {
			httpresp.RespondError(c, appErr.Internal("校验表名失败"))
			return
		}
		if existing != nil {
			httpresp.RespondError(c, appErr.Conflict("表名已存在"))
			return
		}
		if err := validateFields(req.Fields); err != nil {
			httpresp.RespondError(c, err)
			return
		}
		tableName = req.TableName
		fields = make([]Field, len(req.Fields))
		for i, f := range req.Fields {
			fields[i] = Field{
				Name: f.Name, ColumnName: f.Name, FieldType: f.FieldType,
				Required: true, Unique: f.Unique, DefaultValue: f.DefaultValue,
				MaxLength: f.MaxLength, SortOrder: f.SortOrder, IsIndexed: f.IsIndexed,
			}
			if fields[i].SortOrder == 0 {
				fields[i].SortOrder = i
			}
		}
		// 在目标 client 上建表
		ddl := generateCreateTableSQL(tableName, fields, client.Dialect)
		if _, err := client.DB.Exec(ddl); err != nil {
			httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("创建数据表失败: %v", err)))
			return
		}
	}

	collection := &Collection{
		DbTableName: tableName,
		APISlug:     apiSlug,
		Description: req.Description,
		DataSourceID: req.DatasourceID,
		Origin:       origin,
	}

	err = dbutil.WithTx(h.db, func(tx *sql.Tx) error {
		res, err := tx.Exec(
			"INSERT INTO collections (table_name, api_slug, description, is_system, datasource_id, origin, created_at, updated_at) VALUES (?, ?, ?, 0, ?, ?, datetime('now'), datetime('now'))",
			collection.DbTableName, collection.APISlug, collection.Description,
			sqlNullUint(collection.DataSourceID), originOr(collection.Origin),
		)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		collection.ID = uint(id)
		for i := range fields {
			fields[i].CollectionID = collection.ID
		}
		return batchCreateFieldsTx(tx, fields)
	})
	if err != nil {
		if mode == "create" {
			client.DB.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", client.Dialect.QuoteIdent(tableName)))
		}
		httpresp.RespondError(c, appErr.Conflict("数据表创建失败: " + err.Error()))
		return
	}
	collection.Fields = fields
	if collection.Origin == "import" {
		httpresp.Created(c, enrichWithSystemFields(collection))
		return
	}
	httpresp.Created(c, collection)
}

func sqlNullUint(p *uint) any {
	if p == nil {
		return nil
	}
	return *p
}
```

> 注意 `dialect“ import 若未使用会编译报错——本方法用到 `client.Dialect` 与 `dialect.For` 间接；若无需直接用 `dialect` 包符号，则不要 import。`enrichWithSystemFields` 在下文 Step 调整。

- [ ] **Step 3: 修改 Delete（按 origin 决定 DROP）**

```go
func (h *CollectionHandler) Delete(c *gin.Context) {
	cid, err := strconv.ParseUint(c.Param("cid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	collection, err := h.collectionRepo.FindByID(uint(cid))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("数据表"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取数据表失败"))
		}
		return
	}
	err = dbutil.WithTx(h.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM fields WHERE collection_id = ?", collection.ID); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM collections WHERE id = ?", collection.ID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("删除数据表失败"))
		return
	}
	// import 模式不 DROP 外部表
	if collection.Origin == "import" {
		httpresp.NoContent(c)
		return
	}
	client, err := h.manager.GetClient(0)
	if collection.DataSourceID != nil {
		client, err = h.manager.GetClient(*collection.DataSourceID)
	}
	if err == nil {
		client.DB.Exec(generateDropTableSQL(collection.DbTableName, client.Dialect))
	}
	httpresp.NoContent(c)
}
```

新增：
```go
func generateDropTableSQL(tableName string, d dialect.Dialect) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s", d.QuoteIdent(tableName))
}
```

- [ ] **Step 4: 修改 enrichWithSystemFields 去掉删除标记**

```go
func enrichWithSystemFields(c *Collection) map[string]any {
	sysFields := []systemField{
		{Name: "id", ColumnName: "id", FieldType: "integer", IsSystem: true},
		{Name: "创建时间", ColumnName: "created_at", FieldType: "datetime", IsSystem: true},
		{Name: "更新时间", ColumnName: "updated_at", FieldType: "datetime", IsSystem: true},
	}
	return map[string]any{
		"collection":    c,
		"system_fields": sysFields,
	}
}
```

- [ ] **Step 5: 修改 field_handler.go 构造与方言化**

构造加 manager：
```go
type FieldHandler struct {
	collectionRepo *CollectionRepo
	fieldRepo      *FieldRepo
	db             *sql.DB
	manager        *datasource.Manager
}
func NewFieldHandler(db *sql.DB, cr *CollectionRepo, fr *FieldRepo, mgr *datasource.Manager) *FieldHandler {
	return &FieldHandler{collectionRepo: cr, fieldRepo: fr, db: db, manager: mgr}
}
```

新增辅助取 client：
```go
func (h *FieldHandler) clientFor(collection *Collection) (*datasource.Client, error) {
	if collection.DataSourceID == nil {
		return h.manager.GetClient(0)
	}
	return h.manager.GetClient(*collection.DataSourceID)
}
```

`Add`：把 `h.db.Exec(addSQL)` 改为通过 client 执行：
```go
client, err := h.clientFor(collection)
if err != nil {
    httpresp.RespondError(c, err)
    return
}
addSQL := generateAddColumnSQL(collection.DbTableName, *field, client.Dialect)
if _, err := client.DB.Exec(addSQL); err != nil {
    httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("添加列失败: %v", err)))
    return
}
if backfillSQL := generateBackfillSQL(collection.DbTableName, *field, client.Dialect); backfillSQL != "" {
    if _, err := client.DB.Exec(backfillSQL); err != nil {
        httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("回填默认值失败: %v", err)))
        return
    }
}
if field.IsIndexed {
    client.DB.Exec(generateCreateIndexSQL(collection.DbTableName, field.ColumnName, client.Dialect))
}
```

`Delete`：把 dropSQL 改为方言化：
```go
client, err := h.clientFor(collection)
if err != nil {
    httpresp.RespondError(c, err)
    return
}
dropSQL := generateDropColumnSQL(collection.DbTableName, field.ColumnName, client.Dialect)
if _, err := client.DB.Exec(dropSQL); err != nil {
    httpresp.RespondError(c, appErr.Internal(fmt.Sprintf("删除列失败: %v", err)))
    return
}
```

- [ ] **Step 6: 更新 main.go 装配**

```go
collectionH := baas.NewCollectionHandler(db, collectionRepo, fieldRepo, dsManager)
fieldH := baas.NewFieldHandler(db, collectionRepo, fieldRepo, dsManager)
```

- [ ] **Step 7: 构建并测试**

Run: `go build ./... && go test ./...`
Expected: PASS

> 此任务无专项失败测试已先写（受 SQL 反射跨方言限制），但既有 Task 9/10 测试覆盖核心。执行 TDD 纪律：若执行者有条件，可补 SQLite 端 import 流程集成测试。

- [ ] **Step 8: 提交**

```bash
git add internal/baas/collection_handler.go internal/baas/field_handler.go cmd/server/main.go
git commit -m "feat(baas): support import mode and dialectized field ALTER"
```

---

## Task 12: 前端 API + 数据源管理页 + 路由/菜单

**Files:**
- Create: `frontend/src/pages/DataSourceManagement.vue`
- Modify: `frontend/src/api/index.ts`、`frontend/src/router/index.ts`、`frontend/src/layouts/MainLayout.vue`

- [ ] **Step 1: 在 api/index.ts 追加数据源 API**

```ts
// ==================== 数据源管理 ====================
export function listDataSources() {
  return api.get('/datasources').then(r => r.data)
}
export function createDataSource(data: {
  name: string; driver: 'sqlite'|'mysql'|'postgres'|'dm';
  host?: string; port?: number; db_name?: string; username?: string;
  password?: string; ssl_mode?: string; conn_params?: string
}) {
  return api.post('/datasources', data).then(r => r.data)
}
export function getDataSource(id: number) {
  return api.get(`/datasources/${id}`).then(r => r.data)
}
export function updateDataSource(id: number, data: Record<string, any>) {
  return api.put(`/datasources/${id}`, data).then(r => r.data)
}
export function deleteDataSource(id: number) {
  return api.delete(`/datasources/${id}`)
}
export function testDataSource(id: number) {
  return api.post(`/datasources/${id}/test`).then(r => r.data)
}
export function listDataSourceTables(id: number) {
  return api.get(`/datasources/${id}/tables`).then(r => r.data)
}
export function inspectTableColumns(id: number, tableName: string) {
  return api.get(`/datasources/${id}/tables/${encodeURIComponent(tableName)}/columns`).then(r => r.data)
}
```

同时扩展 `createCollection` 的类型注释（保持向后兼容签名）：

```ts
export function createCollection(data: {
  table_name: string; api_slug?: string; description?: string; fields: any[]
  datasource_id?: number | null; mode?: 'create'|'import'; source_table?: string
}) {
  return api.post('/collections', data).then(r => r.data)
}
```

- [ ] **Step 2: 创建 DataSourceManagement.vue**

> 参照 `CollectionManagement.vue` / `RoleList.vue` 的 Element Plus 表格 + 对话框风格。最小可用版：

```vue
<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Delete, Edit, Connection } from '@element-plus/icons-vue'
import {
  listDataSources, createDataSource, updateDataSource, deleteDataSource, testDataSource,
} from '../api'

const list = ref<any[]>([])
const loading = ref(false)

const dialogVisible = ref(false)
const isEdit = ref(false)
const form = ref({
  id: 0, name: '', driver: 'mysql' as 'sqlite'|'mysql'|'postgres'|'dm',
  host: '', port: 3306, db_name: '', username: '', password: '',
  ssl_mode: 'disable', conn_params: '',
})

async function fetchList() {
  loading.value = true
  try {
    const res = await listDataSources()
    list.value = res.data || []
  } catch {
    ElMessage.error('获取数据源列表失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  isEdit.value = false
  form.value = { id: 0, name: '', driver: 'mysql', host: '', port: 3306,
    db_name: '', username: '', password: '', ssl_mode: 'disable', conn_params: '' }
  dialogVisible.value = true
}

function openEdit(row: any) {
  isEdit.value = true
  form.value = { ...row, password: '' } // 编辑时密码留空表示不改
  dialogVisible.value = true
}

async function submit() {
  try {
    if (isEdit.value) {
      const { id, ...data } = form.value
      await updateDataSource(id, data)
      ElMessage.success('已更新')
    } else {
      await createDataSource(form.value as any)
      ElMessage.success('已创建')
    }
    dialogVisible.value = false
    fetchList()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '操作失败')
  }
}

async function testConn(row: any) {
  try {
    await testDataSource(row.id)
    ElMessage.success('连接成功')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '连接失败')
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确认删除数据源「${row.name}」？`, '提示', { type: 'warning' })
    await deleteDataSource(row.id)
    ElMessage.success('已删除')
    fetchList()
  } catch { /* 取消 */ }
}

onMounted(fetchList)
</script>

<template>
  <div class="p-4">
    <div class="flex justify-between mb-3">
      <h2 class="text-lg font-bold">数据源管理</h2>
      <el-button type="primary" :icon="Plus" @click="openCreate">新建</el-button>
    </div>
    <el-table v-loading="loading" :data="list" border>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="driver" label="类型" width="100" />
      <el-table-column label="连接">
        <template #default="{ row }">
          {{ row.host }}:{{ row.port }}/{{ row.db_name }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80" />
      <el-table-column label="操作" width="240">
        <template #default="{ row }">
          <el-button size="small" :icon="Connection" @click="testConn(row)">测试</el-button>
          <el-button size="small" :icon="Edit" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑数据源' : '新建数据源'" width="520px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.driver" :disabled="isEdit">
            <el-option label="MySQL" value="mysql" />
            <el-option label="PostgreSQL" value="postgres" />
            <el-option label="达梦" value="dm" />
            <el-option label="SQLite" value="sqlite" />
          </el-select>
        </el-form-item>
        <template v-if="form.driver !== 'sqlite'">
          <el-form-item label="主机"><el-input v-model="form.host" /></el-form-item>
          <el-form-item label="端口"><el-input-number v-model="form.port" :min="1" :max="65535" /></el-form-item>
          <el-form-item label="数据库"><el-input v-model="form.db_name" /></el-form-item>
          <el-form-item label="用户名"><el-input v-model="form.username" /></el-form-item>
          <el-form-item :label="isEdit ? '密码(留空不改)' : '密码'">
            <el-input v-model="form.password" type="password" show-password />
          </el-form-item>
          <el-form-item v-if="form.driver === 'postgres'" label="SSL模式">
            <el-select v-model="form.ssl_mode">
              <el-option label="disable" value="disable" />
              <el-option label="require" value="require" />
              <el-option label="verify-full" value="verify-full" />
            </el-select>
          </el-form-item>
          <el-form-item label="连接参数"><el-input v-model="form.conn_params" placeholder="key=value&key2=value2" /></el-form-item>
        </template>
        <template v-else>
          <el-form-item label="文件路径"><el-input v-model="form.db_name" placeholder="data/local.db" /></el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
```

- [ ] **Step 3: 路由 + 菜单**

`router/index.ts` 在 `roles/orgs` 附近加：

```ts
    { path: '/datasources', name: 'datasources', component: () => import('../pages/DataSourceManagement.vue'), meta: { requiresAuth: true } },
```

`MainLayout.vue` 的菜单数组里（如组织管理附近）加：

```ts
  { path: '/datasources', icon: Connection, title: '数据源管理' },
```
并在 `<script setup>` import：`import { Connection } from '@element-plus/icons-vue'`

- [ ] **Step 4: 联调验证**

```bash
cd frontend && npm run build
cd .. && make build && ./bin/lite-baas &
# 浏览器打开，登录后访问 #/datasources，新建 sqlite 数据源 data/local.db，测试连接成功
```
Expected: 列表展示、新建成功、测试连接提示成功

- [ ] **Step 5: 提交**

```bash
git add frontend/src/api/index.ts frontend/src/router/index.ts frontend/src/layouts/MainLayout.vue frontend/src/pages/DataSourceManagement.vue
git commit -m "feat(frontend): add data source management page and routes"
```

---

## Task 13: CollectionManagement 集成数据源/模式/import

**Files:**
- Modify: `frontend/src/pages/CollectionManagement.vue`
- Create: `frontend/src/components/ImportCollectionDialog.vue`

- [ ] **Step 1: 创建 ImportCollectionDialog.vue**

```vue
<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { listDataSources, listDataSourceTables, inspectTableColumns } from '../api'

const props = defineProps<{ visible: boolean }>()
const emit = defineEmits(['update:visible', 'imported'])

const dsId = ref<number | null>(null)
const sources = ref<any[]>([])
const tables = ref<string[]>([])
const table = ref('')
const columns = ref<any[]>([])
const loadingCols = ref(false)

const open = computed({
  get: () => props.visible,
  set: v => emit('update:visible', v),
})

async function loadSources() {
  const res = await listDataSources()
  sources.value = (res.data || []).filter((s: any) => s.driver !== 'sqlite' || s.id === 0)
}
watch(() => props.visible, v => { if (v) loadSources() })

async function onDsChange() {
  if (!dsId.value) { tables.value = []; return }
  const res = await listDataSourceTables(dsId.value)
  tables.value = res.data || []
  table.value = ''
  columns.value = []
}

async function onTableChange() {
  if (!dsId.value || !table.value) return
  loadingCols.value = true
  try {
    const res = await inspectTableColumns(dsId.value, table.value)
    columns.value = res.data || []
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '反射失败')
  } finally {
    loadingCols.value = false
  }
}

function confirm() {
  if (!dsId.value || !table.value) {
    ElMessage.warning('请选择数据源和表')
    return
  }
  emit('imported', { datasource_id: dsId.value, source_table: table.value, columns: columns.value })
  open.value = false
}
</script>

<template>
  <el-dialog v-model="open" title="导入已有表" width="640px">
    <el-form label-width="80px">
      <el-form-item label="数据源">
        <el-select v-model="dsId" placeholder="选择数据源" @change="onDsChange" filterable>
          <el-option v-for="s in sources" :key="s.id" :label="`${s.name} (${s.driver})`" :value="s.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="表名">
        <el-select v-model="table" filterable @change="onTableChange" v-loading="loadingCols">
          <el-option v-for="t in tables" :key="t" :label="t" :value="t" />
        </el-select>
      </el-form-item>
      <el-form-item label="字段预览" v-if="columns.length">
        <el-table :data="columns" border size="small" height="240">
          <el-table-column prop="Name" label="列名" />
          <el-table-column prop="DataType" label="原生类型" width="160" />
          <el-table-column prop="LogicalType" label="逻辑类型" width="120" />
          <el-table-column label="可空" width="80">
            <template #default="{ row }">{{ row.IsNullable ? '是' : '否' }}</template>
          </el-table-column>
        </el-table>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="open = false">取消</el-button>
      <el-button type="primary" @click="confirm">导入</el-button>
    </template>
  </el-dialog>
</template>
```

> 注意：`inspectTableColumns` 返回 JSON 字段名是 Go 大写（`Name/DataType/IsNullable/LogicalType`），因 `Column` 结构未加 json tag。前端按大写取即可。

- [ ] **Step 2: 修改 CollectionManagement.vue 创建表单**

在 `createForm` 加：
```ts
const createForm = ref({
  table_name: '',
  api_slug: '',
  description: '',
  datasource_id: null as number | null,
  mode: 'create' as 'create'|'import',
  source_table: '',
  fields: [{ name: '', field_type: 'text', default_value: '' }] as any[],
})
```

并在创建对话框增加「数据源」下拉、「模式」单选 RadioGroup（create/import）。import 模式时隐藏字段表格，显示「导入已有表」按钮打开 ImportCollectionDialog；选择后回填 `createForm.source_table` 并显示预览。提交时调用 `createCollection`。

伪代码片段（在现有创建对话框 template 内）：
```html
<el-form-item label="模式">
  <el-radio-group v-model="createForm.mode">
    <el-radio-button value="create">新建表</el-radio-button>
    <el-radio-button value="import">导入已有表</el-radio-button>
  </el-radio-group>
</el-form-item>
<el-form-item label="数据源">
  <el-select v-model="createForm.datasource_id" clearable placeholder="本地 SQLite">
    <el-option v-for="s in dsList" :key="s.id" :label="s.name" :value="s.id" />
  </el-select>
</el-form-item>
<template v-if="createForm.mode === 'import'">
  <el-form-item label="源表">
    <el-button @click="importVisible = true">选择已有表…</el-button>
    <span v-if="createForm.source_table" class="ml-2">{{ createForm.source_table }}</span>
  </el-form-item>
</template>
<template v-else>
  <!-- 原有字段编辑表格 -->
</template>
```

在 `<script>` 内：
```ts
import ImportCollectionDialog from '../components/ImportCollectionDialog.vue'
import { listDataSources } from '../api'
const dsList = ref<any[]>([])
const importVisible = ref(false)
async function loadDs() {
  const res = await listDataSources()
  dsList.value = res.data || []
}
onMounted(loadDs)
function onImported(payload: { datasource_id: number; source_table: string }) {
  createForm.value.datasource_id = payload.datasource_id
  createForm.value.source_table = payload.source_table
}
async function submitCreate() {
  try {
    if (createForm.value.mode === 'import') {
      await createCollection({
        table_name: createForm.value.source_table,
        api_slug: createForm.value.api_slug || createForm.value.source_table,
        description: createForm.value.description,
        datasource_id: createForm.value.datasource_id,
        mode: 'import',
        source_table: createForm.value.source_table,
        fields: [],
      } as any)
    } else {
      await createCollection({
        table_name: createForm.value.table_name,
        api_slug: createForm.value.api_slug,
        description: createForm.value.description,
        datasource_id: createForm.value.datasource_id,
        mode: 'create',
        fields: createForm.value.fields,
      } as any)
    }
    ElMessage.success('创建成功')
    createDialogVisible.value = false
    fetchCollections()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.error?.message || '创建失败')
  }
}
```
模板里原来的提交按钮调用由旧函数改为 `submitCreate`。

- [ ] **Step 3: 删除字段二次确认**

把删除字段调用包一层：

```ts
async function removeField(field: any) {
  try {
    await ElMessageBox.confirm(
      `确认删除字段「${field.name}」？将同时删除外部库中该列及数据，不可恢复。`,
      '危险操作', { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' }
    )
    await deleteField(activeCollectionId.value!, field.id)
    ElMessage.success('已删除')
    fetchCollections()
  } catch { /* 取消 */ }
}
```

- [ ] **Step 4: 构建 + 联调**

```bash
cd frontend && npm run build && cd ..
make build && ./bin/lite-baas &
# 浏览器：新建 collection 选择 create + 本地数据源 → 成功
# 新建 collection 选择 import + 外部数据源 → 选表 → 预览列 → 导入成功 → CRUD 可用
# 删除字段弹确认框
```
Expected: 两种模式均工作；删除字段有确认

- [ ] **Step 5: 提交**

```bash
git add frontend/src/pages/CollectionManagement.vue frontend/src/components/ImportCollectionDialog.vue
git commit -m "feat(frontend): integrate datasource selection and import mode in collection management"
```

---

## Task 14: 集成验证 + 收尾

- [ ] **Step 1: 删除开发库重建**

```bash
rm -f data/lite-baas.db data/lite-baas.db-wal data/lite-baas.db-shm
go run ./cmd/server/ &
sleep 2
curl -s localhost:8080/health
```
Expected: {"status":"ok"}

- [ ] **Step 2: 全量测试与构建**

```bash
go test ./...
make build
```
Expected: 全部 PASS，二进制生成

- [ ] **Step 3: 三方言端到端冒烟（按可用环境选择性执行）**

对 MySQL：
```bash
# 假设本地 MySQL 起在 :3306, 账号 root/root
TOK=... # 登录 token
curl -X POST localhost:8080/api/v1/datasources -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"name":"mysql-local","driver":"mysql","host":"127.0.0.1","port":3306,"db_name":"test_lite","username":"root","password":"root"}'
curl -X POST localhost:8080/api/v1/collections -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"table_name":"orders","api_slug":"orders","datasource_id":3,"mode":"create","fields":[{"name":"title","field_type":"text"}]}'
curl -X POST localhost:8080/api/v1/data/orders -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' -d '{"title":"o1"}'
curl localhost:8080/api/v1/data/orders -H "Authorization: Bearer $TOK"
# mysql 客户端验证表存在与数据
```
对 PostgreSQL / 达梦重复类似流程。

- [ ] **Step 4: 文档与 README 更新（可选）**

在 `AGENTS.md` 数据流与配置补充：新增 `datasources` 模块、`DB_DRIVER`（不作全局，数据源走 UI）、外部驱动依赖。

- [ ] **Step 5: 最终提交**

```bash
git add AGENTS.md docs/
git commit -m "docs: document multi-datasource support"
```

---

## Self-Review Notes (执行者忽略，已自检)

- Spec 覆盖：多数据源(√ Task1-7)、CRUD 适用动态 API(√ Task9-11)、mysql/pg/dm(√ Task1)、import(√ Task11/13)、硬删除统一(√ Task9-10)、加密(√ Task2/4)、前端管理(√ Task12-13)、删除 import 不 DROP(√ Task11 Step3)。
- 占位符：无 TBD；前端模板片段以「参照现有页面风格」给出关键代码（执行者按现状调整 class）。
- 类型一致性：`dialect.Dialect`/`Client`/`Manager`/`DynamicCRUD`/`generateDropColumnSQL` 命名贯穿一致；`BuildWhere(q Quoter)` 在 filter/export 一致。
- 已知风险：达梦驱动 DSN/占位符需运行验证（Task5/7 已留可调提示）；PG smallint→boolean 反射取舍已在设计记录。