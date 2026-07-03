package database

import (
	"log"
	"os"
	"path/filepath"

	"lite-baas/internal/config"
	"lite-baas/internal/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库连接实例。
var DB *gorm.DB

// Init 打开 SQLite 连接，开启 WAL 模式，自动迁移系统表。
func Init(cfg *config.Config) error {
	// 确保数据目录存在
	dir := filepath.Dir(cfg.DBPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// 根据环境选择日志级别
	logLevel := logger.Info
	if cfg.LogMode == "prod" {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return err
	}

	// 开启 WAL 模式提升并发读性能
	if err := db.Exec("PRAGMA journal_mode=WAL").Error; err != nil {
		return err
	}
	// 开启外键约束
	if err := db.Exec("PRAGMA foreign_keys=ON").Error; err != nil {
		return err
	}

	// 自动迁移系统表
	if err := db.AutoMigrate(
		&models.Project{},
		&models.Collection{},
		&models.Field{},
		// RBAC 模块表
		&models.Organization{},
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserProjectRole{},
		&models.RolePermission{},
	); err != nil {
		return err
	}

	// 预置种子数据
	seedData(db)

	DB = db
	log.Println("[database] SQLite 已连接，WAL 模式已开启，系统表迁移完成")
	return nil
}
