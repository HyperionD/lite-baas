package datasource

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestManager_GetClient_LocalReturnsSQLite(t *testing.T) {
	local, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { local.Close() })
	m := NewManager("secret", local)

	c, err := m.GetClient(0) // 0 = 本地默认
	if err != nil {
		t.Fatalf("GetClient(0): %v", err)
	}
	if c.Dialect.Driver() != "sqlite3" {
		t.Fatalf("driver = %q", c.Dialect.Driver())
	}
	if c.DB == nil {
		t.Fatal("local DB nil")
	}
}

func TestManager_TestInvalidDSN(t *testing.T) {
	local, _ := sql.Open("sqlite3", ":memory:")
	t.Cleanup(func() { local.Close() })
	m := NewManager("secret", local)
	ds := &DataSource{Driver: "mysql", Host: "127.0.0.1", Port: 1, DBName: "x", Username: "u", Password: "p"}
	if err := m.Test(ds); err == nil {
		t.Fatal("expected connection error to unreachable port 1")
	}
}