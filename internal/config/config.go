package config

import (
	"os"
)

// Config 应用配置，从环境变量读取，提供默认值。
type Config struct {
	Port           string // 服务监听端口
	DBPath         string // SQLite 数据库文件路径
	LogMode        string // 日志模式: dev | prod
	JWTSecret      string // JWT 签名密钥
	JWTExpireHours string // JWT 过期小时数
	BcryptCost     string // bcrypt 密码哈希成本
}

// Load 从环境变量加载配置，缺失时使用默认值。
func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DBPath:         getEnv("DB_PATH", "data/lite-baas.db"),
		LogMode:        getEnv("LOG_MODE", "dev"),
		JWTSecret:      getEnv("JWT_SECRET", "lite-baas-jwt-secret-change-in-production"),
		JWTExpireHours: getEnv("JWT_EXPIRE_HOURS", "24"),
		BcryptCost:     getEnv("BCRYPT_COST", "10"),
	}
}

// GetJWTSecret 返回 JWT 密钥的字节形式。
func (c *Config) GetJWTSecret() []byte {
	return []byte(c.JWTSecret)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
