package rbac

import (
	"database/sql"
	"fmt"
	"log"
)

// Migrate 执行 rbac 模块的数据库迁移。
func Migrate(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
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
			"create indexes",
			`CREATE INDEX IF NOT EXISTS idx_users_organization_id ON users(organization_id);
			 CREATE INDEX IF NOT EXISTS idx_roles_organization_id ON roles(organization_id);`,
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
