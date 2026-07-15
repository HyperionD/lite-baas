package dialect

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

var dmNumberScaleRE = regexp.MustCompile(`(?i)^number\(\s*\d+\s*,\s*([0-9]+)\s*\)`)

type DmDialect struct{}

func (DmDialect) Driver() string                   { return "dm" }
func (DmDialect) PlaceholderStyle() PlaceholderStyle { return Question } // chunanyong/dm 兼容 ?
func (DmDialect) NowExpr() string                  { return "SYSDATE" }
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
	// NUMBER(p,s) with scale > 0 → real
	if base == "number" || strings.HasPrefix(lower, "number(") {
		if m := dmNumberScaleRE.FindStringSubmatch(lower); len(m) > 1 && m[1] != "0" {
			return "real"
		}
		return "integer"
	}
	switch base {
	case "smallint":
		return "boolean"
	case "int", "integer", "bigint":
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