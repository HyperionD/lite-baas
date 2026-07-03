package handler

import (
	"fmt"
	"regexp"
	"strings"

	"lite-baas/internal/models"
)

// quoteName 用双引号包裹标识符，确保 SQLite 中特殊字符和 Unicode 列名安全。
func quoteName(name string) string {
	return fmt.Sprintf("\"%s\"", name)
}

// generateCreateTableSQL 根据字段定义生成 CREATE TABLE DDL 语句。
// 每张用户表自动包含 id (主键)、created_at、updated_at、_deleted_at (软删除) 列。
func generateCreateTableSQL(tableName string, fields []models.Field) string {
	var cols []string
	cols = append(cols, "id INTEGER PRIMARY KEY AUTOINCREMENT")

	for _, f := range fields {
		col := fmt.Sprintf("%s %s", quoteName(f.ColumnName), f.SQLiteType())
		if f.Required {
			col += " NOT NULL"
		}
		if f.Unique {
			col += " UNIQUE"
		}
		if f.DefaultValue != nil && *f.DefaultValue != "" {
			col += fmt.Sprintf(" DEFAULT %s", *f.DefaultValue)
		}
		cols = append(cols, col)
	}

	// 系统列
	cols = append(cols, "created_at DATETIME DEFAULT (datetime('now'))")
	cols = append(cols, "updated_at DATETIME DEFAULT (datetime('now'))")
	cols = append(cols, "_deleted_at DATETIME DEFAULT NULL")

	return fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (\n  %s\n)", tableName, strings.Join(cols, ",\n  "))
}

// generateAddColumnSQL 生成 ALTER TABLE ADD COLUMN 语句。
func generateAddColumnSQL(tableName string, f models.Field) string {
	col := fmt.Sprintf("%s %s", quoteName(f.ColumnName), f.SQLiteType())
	if f.Required {
		col += " NOT NULL"
	}
	if f.DefaultValue != nil && *f.DefaultValue != "" {
		col += fmt.Sprintf(" DEFAULT %s", *f.DefaultValue)
	}
	return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", tableName, col)
}

// generateCreateIndexSQL 生成 CREATE INDEX 语句。
func generateCreateIndexSQL(tableName, columnName string) string {
	idxName := fmt.Sprintf("idx_%s_%s", tableName, columnName)
	return fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s(%s)", idxName, tableName, columnName)
}

// sanitizeSlug 将字符串转为安全的标识符（小写字母、数字、下划线）。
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
