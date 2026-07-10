package database

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// seedData 预置种子数据：管理员用户（首次启动）。
func seedData(db *sql.DB) {
	// 检查是否已初始化（用户表有数据则跳过）
	var count int64
	if err := db.QueryRow("SELECT COUNT(*) FROM " + TableUsers).Scan(&count); err != nil {
		log.Printf("[database] 种子数据（检查用户数）失败: %v", err)
		return
	}
	if count > 0 {
		return
	}

	log.Println("[database] 正在初始化种子数据...")

	// 预置管理员用户
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[database] 种子数据（密码哈希）失败: %v", err)
		return
	}

	_, err = db.Exec(
		"INSERT INTO "+TableUsers+" (username, password_hash, display_name, email, status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, datetime('now'), datetime('now'))",
		"admin", string(hash), "系统管理员", "admin@lite-baas.local", "active",
	)
	if err != nil {
		log.Printf("[database] 种子数据（管理员用户）写入失败: %v", err)
		return
	}

	log.Println("[database] 种子数据初始化完成")
}
