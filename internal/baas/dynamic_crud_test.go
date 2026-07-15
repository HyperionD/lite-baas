package baas

import (
	"database/sql"
	"testing"

	"lite-baas/pkg/dialect"
	"lite-baas/pkg/filter"
	_ "github.com/mattn/go-sqlite3"
)

func TestDynamicCRUD_CreateGetUpdateHardDelete(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE t1 ("id" INTEGER PRIMARY KEY AUTOINCREMENT, "title" TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP)`)
	fields := []Field{{ColumnName: "title", FieldType: "text", Name: "title"}}
	crud := NewDynamicCRUD(db, fields, dialect.SQLiteDialect{})

	created, err := crud.Create("t1", map[string]any{"title": "hello"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	id := created["id"]
	if id == nil {
		t.Fatal("no id after create")
	}

	got, err := crud.Get("t1", id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got["title"] != "hello" {
		t.Fatalf("title=%v", got["title"])
	}

	_, err = crud.Update("t1", id, map[string]any{"title": "world"})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got2, _ := crud.Get("t1", id)
	if got2["title"] != "world" {
		t.Fatalf("after update title=%v", got2["title"])
	}

	if err := crud.Delete("t1", id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := crud.Get("t1", id); err == nil {
		t.Fatal("record still exists after hard delete")
	}

	_, total, err := crud.List("t1", &filter.Params{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if total != 0 {
		t.Fatalf("after hard delete total=%d want 0", total)
	}
}