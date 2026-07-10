package database

import (
	"database/sql"
	"fmt"
	"log"
)

// runMigrations 显式执行所有系统表 DDL，替代 GORM AutoMigrate。
func runMigrations(db *sql.DB) error {
	// 注意：顺序很关键 —— 先创建被引用的表（organizations），再创建引用它的表（users, roles）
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
			"create organizations",
			`CREATE TABLE IF NOT EXISTS organizations (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL UNIQUE,
				slug TEXT NOT NULL UNIQUE,
				description TEXT DEFAULT '',
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create users",
			`CREATE TABLE IF NOT EXISTS users (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				username TEXT NOT NULL UNIQUE,
				password_hash TEXT NOT NULL,
				email TEXT DEFAULT '',
				display_name TEXT DEFAULT '',
				organization_id INTEGER,
				status TEXT DEFAULT 'active',
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create roles",
			`CREATE TABLE IF NOT EXISTS roles (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				slug TEXT NOT NULL UNIQUE,
				description TEXT DEFAULT '',
				is_system INTEGER DEFAULT 0,
				organization_id INTEGER,
				created_at DATETIME DEFAULT (datetime('now')),
				updated_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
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
			"create indexes",
			`CREATE INDEX IF NOT EXISTS idx_fields_collection_id ON fields(collection_id);
			 CREATE INDEX IF NOT EXISTS idx_users_organization_id ON users(organization_id);
			 CREATE INDEX IF NOT EXISTS idx_roles_organization_id ON roles(organization_id);
			 CREATE INDEX IF NOT EXISTS idx_menus_parent_id ON menus(parent_id);
			 CREATE INDEX IF NOT EXISTS idx_pages_status ON pages(status);`,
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

	return nil
}
