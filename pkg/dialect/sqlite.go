package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type SQLiteDialect struct{}

func (SQLiteDialect) Driver() string                   { return "sqlite3" }
func (SQLiteDialect) PlaceholderStyle() PlaceholderStyle { return Question }
func (SQLiteDialect) NowExpr() string                 { return "datetime('now')" }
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