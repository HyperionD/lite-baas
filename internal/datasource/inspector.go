package datasource

import (
	"database/sql"
	"fmt"
	"strings"
)

// Column 反射出的列信息。
type Column struct {
	Name          string
	DataType      string
	IsNullable    bool
	ColumnDefault *string
}

// Inspector 表结构反射器，无状态。
type Inspector struct{}

// ListTables 列出数据源中用户表（排除系统表）。
func (Inspector) ListTables(c *Client) ([]string, error) {
	switch c.Dialect.Driver() {
	case "sqlite3":
		rows, err := c.DB.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "mysql":
		rows, err := c.DB.Query(`SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "postgres":
		rows, err := c.DB.Query(`SELECT tablename FROM pg_tables WHERE schemaname = current_schema()`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	case "dm":
		rows, err := c.DB.Query(`SELECT table_name FROM user_tables`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanStrings(rows)
	default:
		return nil, fmt.Errorf("ListTables: unsupported driver %q", c.Dialect.Driver())
	}
}

// InspectColumns 反射表列信息。
func (Inspector) InspectColumns(c *Client, table string) ([]Column, error) {
	switch c.Dialect.Driver() {
	case "sqlite3":
		rows, err := c.DB.Query(fmt.Sprintf(`PRAGMA table_info("%s")`, strings.ReplaceAll(table, `"`, `""`)))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var cols []Column
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull int
			var dflt sql.NullString
			var pk int
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
				return nil, err
			}
			col := Column{Name: name, DataType: ctype, IsNullable: notnull == 0}
			if dflt.Valid {
				d := dflt.String
				col.ColumnDefault = &d
			}
			cols = append(cols, col)
		}
		return cols, rows.Err()
	case "mysql":
		q := `SELECT column_name, data_type, is_nullable, column_default
		      FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = ?
		      ORDER BY ordinal_position`
		rows, err := c.DB.Query(q, table)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	case "postgres":
		q := `SELECT column_name, data_type, is_nullable, column_default
		      FROM information_schema.columns
		      WHERE table_schema = current_schema() AND table_name = $1
		      ORDER BY ordinal_position`
		rows, err := c.DB.Query(q, table)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	case "dm":
		q := `SELECT column_name, data_type, nullable, data_default FROM user_tab_columns WHERE table_name = ? ORDER BY column_id`
		rows, err := c.DB.Query(q, strings.ToUpper(table))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		return scanColumns(rows)
	default:
		return nil, fmt.Errorf("InspectColumns: unsupported driver %q", c.Dialect.Driver())
	}
}

func scanStrings(rows *sql.Rows) ([]string, error) {
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if out == nil {
		out = []string{}
	}
	return out, rows.Err()
}

func scanColumns(rows *sql.Rows) ([]Column, error) {
	var cols []Column
	for rows.Next() {
		var col Column
		var nullable string
		var dflt sql.NullString
		if err := rows.Scan(&col.Name, &col.DataType, &nullable, &dflt); err != nil {
			return nil, err
		}
		col.IsNullable = strings.EqualFold(nullable, "YES") || strings.EqualFold(nullable, "Y") || strings.EqualFold(nullable, "true")
		if dflt.Valid {
			d := dflt.String
			col.ColumnDefault = &d
		}
		cols = append(cols, col)
	}
	if cols == nil {
		cols = []Column{}
	}
	return cols, rows.Err()
}