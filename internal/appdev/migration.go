package appdev

import (
	"database/sql"
	"fmt"
	"log"
)

// Migrate 执行 appdev 模块所有系统表 DDL。
func Migrate(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			"create pages",
			`CREATE TABLE IF NOT EXISTS pages (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				slug TEXT NOT NULL UNIQUE,
				description TEXT DEFAULT '',
				status TEXT DEFAULT 'draft',
				draft_dsl TEXT DEFAULT '',
				published_dsl TEXT DEFAULT '',
				published_at DATETIME,
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create menus",
			`CREATE TABLE IF NOT EXISTS menus (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				path TEXT DEFAULT '',
				icon TEXT DEFAULT '',
				parent_id INTEGER,
				sort_order INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create idx_menus_parent_id",
			`CREATE INDEX IF NOT EXISTS idx_menus_parent_id ON menus(parent_id)`,
		},
		{
			"create idx_pages_status",
			`CREATE INDEX IF NOT EXISTS idx_pages_status ON pages(status)`,
		},
		{
			"drop legacy page_components",
			`DROP TABLE IF EXISTS page_components`,
		},
	}

	for _, m := range migrations {
		if _, err := db.Exec(m.sql); err != nil {
			return fmt.Errorf("migration [%s] failed: %w", m.name, err)
		}
		log.Printf("[migration] %s ✓", m.name)
	}

	// 单独处理 ALTER TABLE，因为 SQLite 不支持 IF NOT EXISTS
	if err := addColumnIfNotExists(db, "menus", "is_header", "INTEGER DEFAULT 0"); err != nil {
		return fmt.Errorf("add column menus.is_header failed: %w", err)
	}
	log.Printf("[migration] add menu is_header column ✓")

	if err := addColumnIfNotExists(db, "menus", "permission_code", "TEXT"); err != nil {
		return fmt.Errorf("add column menus.permission_code failed: %w", err)
	}
	log.Printf("[migration] add menu permission_code column ✓")

	return nil
}

// addColumnIfNotExists 检查 SQLite 表是否存在某列，不存在则添加。
func addColumnIfNotExists(db *sql.DB, tableName, columnName, columnDef string) error {
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?",
		tableName, columnName,
	).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil // 列已存在
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableName, columnName, columnDef))
	return err
}
