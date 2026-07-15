package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type PostgresDialect struct{}

func (PostgresDialect) Driver() string                   { return "postgres" }
func (PostgresDialect) PlaceholderStyle() PlaceholderStyle { return Dollar }
func (PostgresDialect) NowExpr() string                 { return "CURRENT_TIMESTAMP" }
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