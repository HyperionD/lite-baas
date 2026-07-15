package datasource

import (
	"database/sql"
	"fmt"
	"log"
)

// Migrate 执行 datasources 系统表迁移。
func Migrate(db *sql.DB) error {
	ddl := `CREATE TABLE IF NOT EXISTS datasources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		driver TEXT NOT NULL,
		host TEXT DEFAULT '',
		port INTEGER DEFAULT 0,
		db_name TEXT DEFAULT '',
		username TEXT DEFAULT '',
		password TEXT NOT NULL,
		ssl_mode TEXT DEFAULT '',
		conn_params TEXT DEFAULT '',
		status TEXT DEFAULT 'active',
		created_at DATETIME DEFAULT (datetime('now')),
		updated_at DATETIME DEFAULT (datetime('now'))
	)`
	if _, err := db.Exec(ddl); err != nil {
		return fmt.Errorf("migration [datasources] failed: %w", err)
	}
	log.Printf("[migration] datasources ✓")
	return nil
}