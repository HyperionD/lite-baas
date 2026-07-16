package baas

import (
	"database/sql"
	"fmt"
	"log"
)

// Migrate 执行 baas 模块系统表迁移（collections, fields）。
func Migrate(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			"create collections",
			`CREATE TABLE IF NOT EXISTS collections (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				table_name TEXT NOT NULL UNIQUE,
				api_slug TEXT NOT NULL,
				description TEXT DEFAULT '',
				is_system INTEGER DEFAULT 0,
				datasource_id INTEGER DEFAULT NULL,
				origin TEXT DEFAULT 'create',
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create fields",
			`CREATE TABLE IF NOT EXISTS fields (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				collection_id INTEGER NOT NULL,
				name TEXT NOT NULL,
				column_name TEXT NOT NULL,
				field_type TEXT NOT NULL,
				required INTEGER DEFAULT 0,
				"unique" INTEGER DEFAULT 0,
				default_value TEXT,
				max_length INTEGER,
				sort_order INTEGER DEFAULT 0,
				is_indexed INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create indexes",
			`CREATE INDEX IF NOT EXISTS idx_fields_collection_id ON fields(collection_id);`,
		},
		{
			"create announcements",
			`CREATE TABLE IF NOT EXISTS announcements (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				title TEXT NOT NULL,
				content TEXT NOT NULL DEFAULT '',
				status TEXT NOT NULL DEFAULT 'draft',
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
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
