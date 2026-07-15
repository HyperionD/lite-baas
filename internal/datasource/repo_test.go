package datasource

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
	"lite-baas/pkg/crypto"
)

func openMem(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestRepo_CreateAndPasswordEncryption(t *testing.T) {
	db := openMem(t)
	r := RepoWithSecret(db, "test-secret")
	ds := &DataSource{Name: "pg1", Driver: "postgres", Host: "h", Port: 5432,
		DBName: "d", Username: "u", Password: "s3cr3t"}
	if err := r.Create(ds); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if ds.ID == 0 {
		t.Fatal("ID not set")
	}

	// 直接查库里密码应为密文
	var stored string
	if err := db.QueryRow(`SELECT password FROM datasources WHERE id=?`, ds.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "s3cr3t" {
		t.Fatal("password stored as plaintext")
	}
	pt, _ := crypto.Decrypt(stored, "test-secret")
	if pt != "s3cr3t" {
		t.Fatalf("decrypted = %q", pt)
	}

	got, err := r.FindByID(ds.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Password != "s3cr3t" {
		t.Fatalf("FindByID password = %q, expect plaintext in memory", got.Password)
	}
}

func TestRepo_FindByDriverUniqueName(t *testing.T) {
	db := openMem(t)
	r := RepoWithSecret(db, "s")
	if err := r.Create(&DataSource{Name: "n1", Driver: "mysql", Username: "u", Password: "p"}); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if err := r.Create(&DataSource{Name: "n1", Driver: "pg"}); err == nil {
		t.Fatal("expected unique conflict on name")
	}
}