package datasource

import (
	"database/sql"
	"testing"

	"lite-baas/pkg/dialect"
	_ "github.com/mattn/go-sqlite3"
)

func TestInspector_ListTables_SQLite(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE foo (a INTEGER, b TEXT)`)
	db.Exec(`CREATE TABLE bar (x TEXT)`)
	c := &Client{DB: db, Dialect: dialect.SQLiteDialect{}}
	ins := Inspector{}
	tables, err := ins.ListTables(c)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"foo": true, "bar": true}
	for _, tn := range tables {
		delete(want, tn)
	}
	if len(want) != 0 {
		t.Fatalf("missing tables: %v", want)
	}
}

func TestInspector_InspectColumns_SQLite(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { db.Close() })
	db.Exec(`CREATE TABLE t1 (id INTEGER PRIMARY KEY, name TEXT NOT NULL, age INTEGER, flag INTEGER)`)
	c := &Client{DB: db, Dialect: dialect.SQLiteDialect{}}
	ins := Inspector{}
	cols, err := ins.InspectColumns(c, "t1")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]Column{}
	for _, col := range cols {
		m[col.Name] = col
	}
	if m["name"].DataType != "TEXT" {
		t.Errorf("name type=%q", m["name"].DataType)
	}
	if m["name"].IsNullable {
		t.Error("name should be NOT NULL")
	}
}