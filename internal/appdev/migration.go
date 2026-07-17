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
		{
			"add menu is_header column",
			`ALTER TABLE menus ADD COLUMN is_header INTEGER DEFAULT 0`,
		},
		{
			"add menu permission_code column",
			`ALTER TABLE menus ADD COLUMN permission_code TEXT`,
		},
	}

	for _, m := range migrations {
		if _, err := db.Exec(m.sql); err != nil {
			return fmt.Errorf("migration [%s] failed: %w", m.name, err)
		}
		log.Printf("[migration] %s ✓", m.name)
	}

	return nil
}
