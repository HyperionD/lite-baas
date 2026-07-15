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