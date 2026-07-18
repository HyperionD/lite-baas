package dialect

import "testing"

func TestFor_ReturnsCorrectDriverAndDialect(t *testing.T) {
	cases := []struct {
		driver string
		want   string // Driver() 返回值
	}{
		{"sqlite", "sqlite3"},
		{"mysql", "mysql"},
		{"postgres", "postgres"},
		{"postgresql", "postgres"},
		{"dm", "dm"},
	}
	for _, c := range cases {
		d, err := For(c.driver)
		if err != nil {
			t.Fatalf("For(%q) unexpected err: %v", c.driver, err)
		}
		if d.Driver() != c.want {
			t.Errorf("For(%q).Driver() = %q, want %q", c.driver, d.Driver(), c.want)
		}
	}
}

func TestFor_UnknownDriver(t *testing.T) {
	if _, err := For("nope"); err == nil {
		t.Fatal("expected error for unknown driver")
	}
}

func TestLogicalToNative_AllDialects(t *testing.T) {
	type tc struct{ logic, want string }
	dialects := map[string]Dialect{}
	for _, name := range []string{"sqlite", "mysql", "postgres", "dm"} {
		d, _ := For(name)
		dialects[name] = d
	}
	matrix := map[string][]tc{
		"sqlite":   {{"text", "TEXT"}, {"integer", "INTEGER"}, {"real", "REAL"}, {"boolean", "INTEGER"}, {"time", "INTEGER"}, {"blob", "BLOB"}},
		"mysql":    {{"text", "VARCHAR(4000)"}, {"integer", "BIGINT"}, {"real", "DOUBLE"}, {"boolean", "TINYINT(1)"}, {"time", "BIGINT"}, {"blob", "LONGBLOB"}},
		"postgres": {{"text", "TEXT"}, {"integer", "BIGINT"}, {"real", "DOUBLE PRECISION"}, {"boolean", "SMALLINT"}, {"time", "BIGINT"}, {"blob", "BYTEA"}},
		"dm":       {{"text", "VARCHAR2(4000)"}, {"integer", "NUMBER(19)"}, {"real", "NUMBER(19,6)"}, {"boolean", "SMALLINT"}, {"time", "BIGINT"}, {"blob", "BLOB"}},
	}
	for name, d := range dialects {
		for _, c := range matrix[name] {
			if got := d.LogicalToNative(c.logic); got != c.want {
				t.Errorf("%s: LogicalToNative(%q) = %q, want %q", name, c.logic, got, c.want)
			}
		}
	}
}

func TestNativeToLogical_GroupsByLogicalType(t *testing.T) {
	dialects := map[string]Dialect{}
	for _, name := range []string{"sqlite", "mysql", "postgres", "dm"} {
		d, _ := For(name)
		dialects[name] = d
	}
	cases := map[string][][2]string{ // {native, expectedLogical}
		"sqlite":   {{"TEXT", "text"}, {"INTEGER", "integer"}, {"REAL", "real"}, {"BLOB", "blob"}},
		"mysql":    {{"varchar(255)", "text"}, {"BIGINT", "integer"}, {"TINYINT(1)", "boolean"}, {"DOUBLE", "real"}, {"LONGBLOB", "blob"}, {"DATETIME", "time"}, {"DATE", "time"}},
		"postgres": {{"text", "text"}, {"varchar", "text"}, {"bigint", "integer"}, {"smallint", "boolean"}, {"double precision", "real"}, {"bytea", "blob"}, {"timestamp", "time"}, {"timestamp without time zone", "time"}, {"date", "time"}},
		"dm":       {{"VARCHAR2(4000)", "text"}, {"NUMBER(19)", "integer"}, {"NUMBER", "integer"}, {"SMALLINT", "boolean"}, {"NUMBER(19,6)", "real"}, {"BLOB", "blob"}, {"TIMESTAMP", "time"}, {"DATE", "time"}},
	}
	for name, d := range dialects {
		for _, c := range cases[name] {
			if got := d.NativeToLogical(c[0]); got != c[1] {
				t.Errorf("%s: NativeToLogical(%q) = %q, want %q", name, c[0], got, c[1])
			}
		}
	}
}

func TestQuoteIdent(t *testing.T) {
	cases := []struct {
		driver, in, want string
	}{
		{"sqlite", "id", `"id"`},
		{"mysql", "id", "`id`"},
		{"postgres", "id", `"id"`},
		{"dm", "id", `"id"`},
	}
	for _, c := range cases {
		d, _ := For(c.driver)
		if got := d.QuoteIdent(c.in); got != c.want {
			t.Errorf("%s QuoteIdent(%q)=%q want %q", c.driver, c.in, got, c.want)
		}
	}
}

func TestNowExpr(t *testing.T) {
	cases := []struct {
		driver, want string
	}{
		{"sqlite", "datetime('now')"},
		{"mysql", "CURRENT_TIMESTAMP"},
		{"postgres", "CURRENT_TIMESTAMP"},
		{"dm", "SYSDATE"},
	}
	for _, c := range cases {
		d, _ := For(c.driver)
		if d.NowExpr() != c.want {
			t.Errorf("%s NowExpr()=%q want %q", c.driver, d.NowExpr(), c.want)
		}
	}
}

func TestPlaceholderStyle(t *testing.T) {
	if d, _ := For("postgres"); d.PlaceholderStyle() != Dollar {
		t.Fatal("postgres must be Dollar")
	}
	if d, _ := For("mysql"); d.PlaceholderStyle() != Question {
		t.Fatal("mysql must be Question")
	}
}