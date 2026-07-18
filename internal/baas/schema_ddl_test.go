package baas

import (
	"strings"
	"testing"

	"lite-baas/pkg/dialect"
)

func TestGenerateCreateTableSQL_SQLite_NoDeletedAt(t *testing.T) {
	fields := []Field{{ColumnName: "title", FieldType: "text"}}
	sql := generateCreateTableSQL("t1", fields, dialect.SQLiteDialect{})
	if strings.Contains(sql, "_deleted_at") {
		t.Error("DDL still contains _deleted_at")
	}
	if !strings.Contains(sql, `id INTEGER PRIMARY KEY AUTOINCREMENT`) {
		t.Errorf("missing sqlite pk: %s", sql)
	}
	if !strings.Contains(sql, `datetime('now')`) {
		t.Errorf("missing now expr: %s", sql)
	}
}

func TestGenerateCreateTableSQL_MySQL(t *testing.T) {
	fields := []Field{{ColumnName: "title", FieldType: "text"}}
	sql := generateCreateTableSQL("t1", fields, dialect.MySQLDialect{})
	if !strings.Contains(sql, "id BIGINT AUTO_INCREMENT PRIMARY KEY") {
		t.Errorf("missing mysql pk: %s", sql)
	}
	if !strings.Contains(sql, "CURRENT_TIMESTAMP") {
		t.Errorf("missing mysql now: %s", sql)
	}
	if !strings.Contains(sql, "`title`") {
		t.Errorf("missing backtick ident: %s", sql)
	}
}

func TestGenerateDropColumnSQL_Postgres(t *testing.T) {
	sql := generateDropColumnSQL("t1", "title", dialect.PostgresDialect{})
	want := `ALTER TABLE "t1" DROP COLUMN "title"`
	if sql != want {
		t.Errorf("got %q want %q", sql, want)
	}
}