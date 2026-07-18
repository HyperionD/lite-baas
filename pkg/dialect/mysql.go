package dialect

import (
	"fmt"
	"reflect"
	"strings"
)

type MySQLDialect struct{}

func (MySQLDialect) Driver() string                   { return "mysql" }
func (MySQLDialect) PlaceholderStyle() PlaceholderStyle { return Question }
func (MySQLDialect) NowExpr() string                 { return "CURRENT_TIMESTAMP" }
func (MySQLDialect) QuoteIdent(name string) string {
	return fmt.Sprintf("`%s`", strings.ReplaceAll(name, "`", "``"))
}
func (MySQLDialect) LogicalToNative(t string) string {
	switch t {
	case "text":
		return "VARCHAR(4000)"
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
	// MySQL 列定义语法：AUTO_INCREMENT 必须在 PRIMARY KEY 之前
	return "id BIGINT AUTO_INCREMENT PRIMARY KEY"
}