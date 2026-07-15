package datasource

import (
	"fmt"
	"net/url"
	"strings"
)

// buildDSN 按 driver 构造连接字符串。
func buildDSN(ds *DataSource) (driver, dsn string, err error) {
	switch strings.ToLower(ds.Driver) {
	case "sqlite":
		return "sqlite3", ds.DBName, nil
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			ds.Username, ds.Password, ds.Host, ds.Port, ds.DBName)
		if ds.ConnParams != "" {
			dsn += "&" + strings.TrimPrefix(ds.ConnParams, "&")
		}
		return "mysql", dsn, nil
	case "postgres", "postgresql":
		sslmode := ds.SSLMode
		if sslmode == "" {
			sslmode = "disable"
		}
		dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			ds.Host, ds.Port, ds.Username, ds.Password, ds.DBName, sslmode)
		if ds.ConnParams != "" {
			dsn += " " + ds.ConnParams
		}
		return "postgres", dsn, nil
	case "dm":
		user := url.QueryEscape(ds.Username)
		pass := url.QueryEscape(ds.Password)
		dsn := fmt.Sprintf("dm://%s:%s@%s:%d?SCHEMA=%s", user, pass, ds.Host, ds.Port, ds.DBName)
		if ds.ConnParams != "" {
			dsn += "&" + strings.TrimPrefix(ds.ConnParams, "&")
		}
		return "dm", dsn, nil
	default:
		return "", "", fmt.Errorf("unsupported driver: %s", ds.Driver)
	}
}