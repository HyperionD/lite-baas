package handler

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"lite-baas/internal/models"
)

// quoteName 用双引号包裹标识符，确保 SQLite 中特殊字符和 Unicode 列名安全。
func quoteName(name string) string {
	return fmt.Sprintf("\"%s\"", name)
}

// typeDefault 返回该字段类型的默认值表达式（用于 DDL 的 DEFAULT 子句）。
func typeDefault(f models.Field) string {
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

// typeDefaultValue 返回该字段类型在应用层的默认值（用于新建记录时补空字段）。
func typeDefaultValue(f models.Field) any {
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

// generateCreateTableSQL 根据字段定义生成 CREATE TABLE DDL 语句。
// 所有用户字段均为 NOT NULL，带类型默认值。
func generateCreateTableSQL(tableName string, fields []models.Field) string {
	var cols []string
	cols = append(cols, "id INTEGER PRIMARY KEY AUTOINCREMENT")

	for _, f := range fields {
		col := fmt.Sprintf("%s %s NOT NULL DEFAULT %s",
			quoteName(f.ColumnName), f.SQLiteType(), typeDefault(f))
		if f.Unique {
			col += " UNIQUE"
		}
		cols = append(cols, col)
	}

	cols = append(cols, "created_at DATETIME DEFAULT (datetime('now'))")
	cols = append(cols, "updated_at DATETIME DEFAULT (datetime('now'))")
	cols = append(cols, "_deleted_at DATETIME DEFAULT NULL")

	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s\n)", tableName, strings.Join(cols, ",\n  "))
}

// generateAddColumnSQL 生成 ALTER TABLE ADD COLUMN 语句。
func generateAddColumnSQL(tableName string, f models.Field) string {
	col := fmt.Sprintf("%s %s", quoteName(f.ColumnName), f.SQLiteType())

	def := typeDefault(f)
	if isLiteralDefault(def) {
		col += " NOT NULL DEFAULT " + def
	}

	if f.Unique {
		col += " UNIQUE"
	}

	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", tableName, col)
}

// generateBackfillSQL 为非常量默认值字段生成 UPDATE 回填语句。
func generateBackfillSQL(tableName string, f models.Field) string {
	def := typeDefault(f)
	if isLiteralDefault(def) {
		return ""
	}
	col := quoteName(f.ColumnName)
	return fmt.Sprintf("UPDATE %s SET %s = %s WHERE %s IS NULL",
		tableName, col, stripDefaultParens(def), col)
}

// stripDefaultParens 去除表达式默认值的外层括号。
func stripDefaultParens(def string) string {
	def = strings.TrimSpace(def)
	if strings.HasPrefix(def, "(") && strings.HasSuffix(def, ")") {
		return strings.TrimSpace(def[1 : len(def)-1])
	}
	return def
}

// isLiteralDefault 判断默认值是否为 SQLite 字面常量。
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

// generateCreateIndexSQL 生成 CREATE INDEX 语句。
func generateCreateIndexSQL(tableName, columnName string) string {
	idxName := fmt.Sprintf("idx_%s_%s", tableName, columnName)
	return fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s(%s)", idxName, tableName, columnName)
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

// isReserved 检查字段名是否为系统保留字。
func isReserved(colName string) bool {
	reserved := map[string]bool{
		"id": true, "created_at": true, "updated_at": true, "_deleted_at": true,
	}
	return reserved[colName]
}
