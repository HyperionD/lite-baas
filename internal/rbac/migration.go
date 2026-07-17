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
		{
			"create permissions",
			`CREATE TABLE IF NOT EXISTS permissions (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				code TEXT NOT NULL UNIQUE,
				name TEXT NOT NULL,
				description TEXT DEFAULT '',
				module TEXT DEFAULT '',
				is_system INTEGER DEFAULT 0,
				created_at DATETIME DEFAULT (datetime('now'))
			)`,
		},
		{
			"create user_roles",
			`CREATE TABLE IF NOT EXISTS user_roles (
				user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
				role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
				PRIMARY KEY (user_id, role_id)
			)`,
		},
		{
			"create role_permissions",
			`CREATE TABLE IF NOT EXISTS role_permissions (
				role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
				permission_code TEXT NOT NULL,
				PRIMARY KEY (role_id, permission_code)
			)`,
		},
		{
			"create object_permissions",
			`CREATE TABLE IF NOT EXISTS object_permissions (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
				object_type TEXT NOT NULL,
				object_identifier TEXT NOT NULL,
				action TEXT NOT NULL,
				created_at DATETIME DEFAULT (datetime('now')),
				UNIQUE(role_id, object_type, object_identifier, action)
			)`,
		},
		{
			"create indexes for permissions",
			`CREATE INDEX IF NOT EXISTS idx_user_roles_user_id ON user_roles(user_id);
			 CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);
			 CREATE INDEX IF NOT EXISTS idx_role_permissions_role_id ON role_permissions(role_id);
			 CREATE INDEX IF NOT EXISTS idx_object_permissions_role_id ON object_permissions(role_id);
			 CREATE INDEX IF NOT EXISTS idx_object_permissions_lookup ON object_permissions(object_type, object_identifier);`,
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
