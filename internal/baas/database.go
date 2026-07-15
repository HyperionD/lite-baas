package baas

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// OpenDB 打开 SQLite 连接，开启 WAL 模式和外键约束，返回 db 实例。
// 不执行迁移和种子数据（归各模块 Migrate/Seed）。
func OpenDB(cfg *Config) (*sql.DB, error) {
	// 确保数据目录存在（使用绝对路径避免工作目录变更导致的问题）
	absPath, err := filepath.Abs(cfg.DBPath)
	if err != nil {
		absPath = cfg.DBPath
	}
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	// 使用简单 DSN 打开，避免 _journal_mode 等参数在文件不存在时失败
	db, err := sql.Open("sqlite3", absPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// SQLite 单写者限制
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	// 验证连接（会创建数据库文件）
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	// 开启 WAL 模式（在 Ping 之后执行，此时文件已创建）
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("开启 WAL 模式失败: %w", err)
	}

	// 开启外键约束
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, fmt.Errorf("开启外键约束失败: %w", err)
	}

	log.Printf("[database] SQLite 已连接（%s），WAL 模式已开启", absPath)
	return db, nil
}
