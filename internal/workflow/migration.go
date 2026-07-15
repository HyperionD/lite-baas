package workflow

import (
	"database/sql"
	"fmt"
	"log"
)

// Migrate 执行 workflow 模块数据库迁移。
func Migrate(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			"create workflow_definitions",
			`CREATE TABLE IF NOT EXISTS workflow_definitions (
			  id                   INTEGER PRIMARY KEY AUTOINCREMENT,
			  name                 TEXT NOT NULL,
			  slug                 TEXT NOT NULL UNIQUE,
			  description          TEXT DEFAULT '',
			  status               TEXT NOT NULL DEFAULT 'draft',
			  definition           TEXT DEFAULT '{}',
			  published_definition TEXT DEFAULT '{}',
			  version              INTEGER NOT NULL DEFAULT 1,
			  published_at         DATETIME,
			  created_at           DATETIME NOT NULL,
			  updated_at           DATETIME NOT NULL
			)`,
		},
		{
			"create workflow_instances",
			`CREATE TABLE IF NOT EXISTS workflow_instances (
			  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
			  definition_id      INTEGER NOT NULL,
			  definition_version INTEGER NOT NULL DEFAULT 1,
			  business_key       TEXT DEFAULT '',
			  business_data      TEXT DEFAULT '{}',
			  status             TEXT NOT NULL DEFAULT 'running',
			  current_node_id    TEXT DEFAULT '',
			  initiated_by       INTEGER NOT NULL,
			  created_at         DATETIME NOT NULL,
			  updated_at         DATETIME NOT NULL,
			  completed_at       DATETIME,
			  FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
			)`,
		},
		{
			"create workflow_tasks",
			`CREATE TABLE IF NOT EXISTS workflow_tasks (
			  id            INTEGER PRIMARY KEY AUTOINCREMENT,
			  instance_id   INTEGER NOT NULL,
			  definition_id INTEGER NOT NULL,
			  node_id       TEXT NOT NULL,
			  node_name     TEXT DEFAULT '',
			  assignee_type TEXT NOT NULL DEFAULT 'user',
			  assignee_id   INTEGER NOT NULL,
			  status        TEXT NOT NULL DEFAULT 'pending',
			  comment       TEXT DEFAULT '',
			  form_data     TEXT DEFAULT '{}',
			  created_at    DATETIME NOT NULL,
			  completed_at  DATETIME,
			  FOREIGN KEY (instance_id) REFERENCES workflow_instances(id) ON DELETE CASCADE,
			  FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id) ON DELETE CASCADE
			)`,
		},
		{
			"create idx_instances_definition",
			`CREATE INDEX IF NOT EXISTS idx_instances_definition ON workflow_instances(definition_id)`,
		},
		{
			"create idx_instances_status",
			`CREATE INDEX IF NOT EXISTS idx_instances_status ON workflow_instances(status)`,
		},
		{
			"create idx_tasks_assignee",
			`CREATE INDEX IF NOT EXISTS idx_tasks_assignee ON workflow_tasks(assignee_type, assignee_id, status)`,
		},
		{
			"create idx_tasks_instance",
			`CREATE INDEX IF NOT EXISTS idx_tasks_instance ON workflow_tasks(instance_id)`,
		},
		{
			"drop workflow_triggers",
			`DROP TABLE IF EXISTS workflow_triggers`,
		},
	}

	for _, m := range migrations {
		if _, err := db.Exec(m.sql); err != nil {
			return fmt.Errorf("migration [%s] failed: %w", m.name, err)
		}
		log.Printf("[migration] %s ✓", m.name)
	}

	if err := ensureColumn(db, "workflow_instances", "source_collection", "TEXT DEFAULT ''"); err != nil {
		return err
	}

	return nil
}

func ensureColumn(db *sql.DB, table, column, columnDef string) error {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return fmt.Errorf("check column %s.%s: %w", table, column, err)
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dfltValue sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dfltValue, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, columnDef))
	if err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	log.Printf("[migration] ALTER TABLE %s ADD COLUMN %s %s ✓", table, column, columnDef)
	return nil
}
