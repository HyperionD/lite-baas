package baas

import (
	"log"
	"time"

	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// CORS 返回设置跨域头的中间件（用于 Vue 3 开发服务器）。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin,Content-Type,Accept,Authorization,X-Project-ID")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// Logger 返回简单的请求日志中间件。
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		log.Printf("[%s] %s %s %d %v", method, method, path, status, latency)
	}
}

// FeatureGate 创建功能特性检查中间件。
// 当 license manager 报告某特性不可用时，返回 403 并阻止请求继续。
func FeatureGate(mgr Manager, feature Feature) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := mgr.CheckFeature(feature); err != nil {
			if ae, ok := err.(*appErr.AppError); ok {
				c.AbortWithStatusJSON(ae.HTTPCode, gin.H{"error": map[string]any{
					"code": ae.Code, "message": ae.Message, "details": ae.Details,
				}})
			} else {
				c.AbortWithStatusJSON(500, gin.H{"error": map[string]any{"code": "INTERNAL_ERROR", "message": err.Error()}})
			}
			return
		}
		c.Next()
	}
}
