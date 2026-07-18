package baas

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"lite-baas/pkg/dialect"
)

// typeDefault 返回该字段类型的默认值表达式（用于 DDL 的 DEFAULT 子句）。
func typeDefault(f Field, d dialect.Dialect) string {
	if f.DefaultValue != nil && *f.DefaultValue != "" {
		return *f.DefaultValue
	}
	switch f.FieldType {
	case "text":
		return "''"
	case "integer", "time":
		return "0"
	case "real":
		return "0.0"
	case "boolean":
		return d.BooleanLiteral(false)
	case "blob":
		return "NULL"
	default:
		return "''"
	}
}

// typeDefaultValue 返回该字段类型在应用层的默认值（用于新建记录时补空字段）。
func typeDefaultValue(f Field) any {
	if f.DefaultValue != nil && *f.DefaultValue != "" {
		def := *f.DefaultValue
		if f.FieldType == "integer" || f.FieldType == "time" {
			if n, err := strconv.ParseInt(def, 10, 64); err == nil {
				return n
			}
			return nil
		}
		if f.FieldType == "real" {
			if n, err := strconv.ParseFloat(def, 64); err == nil {
				return n
			}
			return nil
		}
		if f.FieldType == "boolean" {
			if n, err := strconv.Atoi(def); err == nil {
				return n
			}
			return nil
		}
		return def
	}
	switch f.FieldType {
	case "text":
		return ""
	case "integer", "time":
		return int64(0)
	case "real":
		return 0.0
	case "boolean":
		return 0
	case "blob":
		return nil
	default:
		return ""
	}
}

// generateCreateTableSQL 根据字段定义生成方言化 CREATE TABLE DDL。
func generateCreateTableSQL(tableName string, fields []Field, d dialect.Dialect) string {
	var cols []string
	cols = append(cols, d.AutoIncrementPK())

	for _, f := range fields {
		nativeType := d.LogicalToNative(f.FieldType)
		col := fmt.Sprintf("%s %s", d.QuoteIdent(f.ColumnName), nativeType)
		def := typeDefault(f, d)
		if isLiteralDefault(def) && !mySQLTypeNoDefault(nativeType, d) {
			col += " NOT NULL DEFAULT " + def
		}
		if f.Unique {
			col += " UNIQUE"
		}
		cols = append(cols, col)
	}

	cols = append(cols, fmt.Sprintf("created_at %s DEFAULT (%s)", d.LogicalToNative("time"), d.NowExpr()))
	cols = append(cols, fmt.Sprintf("updated_at %s DEFAULT (%s)", d.LogicalToNative("time"), d.NowExpr()))

	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s\n)", d.QuoteIdent(tableName), strings.Join(cols, ",\n  "))
}

// generateAddColumnSQL 生成方言化 ALTER TABLE ADD COLUMN。
func generateAddColumnSQL(tableName string, f Field, d dialect.Dialect) string {
	nativeType := d.LogicalToNative(f.FieldType)
	col := fmt.Sprintf("%s %s", d.QuoteIdent(f.ColumnName), nativeType)
	def := typeDefault(f, d)
	if isLiteralDefault(def) && !mySQLTypeNoDefault(nativeType, d) {
		col += " NOT NULL DEFAULT " + def
	}
	if f.Unique {
		col += " UNIQUE"
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", d.QuoteIdent(tableName), col)
}

// generateBackfillSQL 为非常量默认值字段生成 UPDATE 回填语句。
func generateBackfillSQL(tableName string, f Field, d dialect.Dialect) string {
	def := typeDefault(f, d)
	if isLiteralDefault(def) {
		return ""
	}
	col := d.QuoteIdent(f.ColumnName)
	return fmt.Sprintf("UPDATE %s SET %s = %s WHERE %s IS NULL",
		d.QuoteIdent(tableName), col, stripDefaultParens(def), col)
}

// generateCreateIndexSQL 生成方言化 CREATE INDEX。
func generateCreateIndexSQL(tableName, columnName string, d dialect.Dialect) string {
	idxName := fmt.Sprintf("idx_%s_%s", tableName, columnName)
	return fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s(%s)",
		d.QuoteIdent(idxName), d.QuoteIdent(tableName), d.QuoteIdent(columnName))
}

// generateDropColumnSQL 生成方言化 ALTER TABLE DROP COLUMN。
func generateDropColumnSQL(tableName, columnName string, d dialect.Dialect) string {
	return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", d.QuoteIdent(tableName), d.QuoteIdent(columnName))
}

// generateDropTableSQL 生成方言化 DROP TABLE IF EXISTS。
func generateDropTableSQL(tableName string, d dialect.Dialect) string {
	return fmt.Sprintf("DROP TABLE IF EXISTS %s", d.QuoteIdent(tableName))
}

// stripDefaultParens 去除表达式默认值的外层括号。
func stripDefaultParens(def string) string {
	def = strings.TrimSpace(def)
	if strings.HasPrefix(def, "(") && strings.HasSuffix(def, ")") {
		return strings.TrimSpace(def[1 : len(def)-1])
	}
	return def
}

// isLiteralDefault 判断默认值是否为 SQL 字面常量。
func isLiteralDefault(def string) bool {
	def = strings.TrimSpace(def)
	if def == "" || strings.EqualFold(def, "NULL") {
		return true
	}
	if _, err := strconv.ParseFloat(def, 64); err == nil {
		return true
	}
	if strings.HasPrefix(def, "'") && strings.HasSuffix(def, "'") {
		return true
	}
	return false
}

// sanitizeSlug 将字符串转为安全的标识符。
func sanitizeSlug(s string) string {
	s = strings.ToLower(s)
	reg := regexp.MustCompile(`[^a-z0-9_]+`)
	s = reg.ReplaceAllString(s, "_")
	s = strings.Trim(s, "_")
	if s == "" {
		s = "unnamed"
	}
	return s
}

// mySQLTypeNoDefault 判断 MySQL 中该类型是否禁止 DEFAULT 子句。
// MySQL 不允许 TEXT、BLOB、GEOMETRY、JSON 列有默认值。
// 其他数据库无此限制。
func mySQLTypeNoDefault(nativeType string, d dialect.Dialect) bool {
	if d.Driver() != "mysql" {
		return false
	}
	upper := strings.ToUpper(nativeType)
	return strings.Contains(upper, "TEXT") ||
		strings.Contains(upper, "BLOB") ||
		strings.Contains(upper, "GEOMETRY") ||
		strings.Contains(upper, "JSON")
}

// isReserved 检查字段名是否为系统保留字。
func isReserved(colName string) bool {
	reserved := map[string]bool{
		"id": true, "created_at": true, "updated_at": true,
	}
	return reserved[colName]
}