package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"lite-baas/internal/config"
	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Context keys for storing auth info.
const (
	CtxUserID    = "auth_user_id"
	CtxUsername  = "auth_username"
	CtxOrgID     = "auth_org_id"
)

// AuthMiddleware JWT 认证中间件。
// 从 Authorization 头部提取 Bearer token，验证并加载用户信息到 context。
func AuthMiddleware(userRepo *repository.UserRepo, cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 提取 token
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "未提供认证令牌",
				},
			})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")

		// 解析 JWT
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, appErr.Unauthorized("无效的令牌签名算法")
			}
			return cfg.GetJWTSecret(), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "认证令牌无效或已过期",
				},
			})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "无法解析令牌信息",
				},
			})
			return
		}

		// 提取 user ID
		sub, ok := claims["sub"].(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "令牌缺少用户标识",
				},
			})
			return
		}

		userID, err := strconv.ParseUint(sub, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "无效的用户标识",
				},
			})
			return
		}

		// 查询用户是否存在且状态正常
		user, err := userRepo.FindByID(uint(userID))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "用户不存在",
				},
			})
			return
		}
		if user.Status != "active" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "用户已被禁用",
				},
			})
			return
		}

		// 写入 context
		c.Set(CtxUserID, uint(userID))
		c.Set(CtxUsername, user.Username)
		if user.OrganizationID != nil {
			c.Set(CtxOrgID, *user.OrganizationID)
		}

		c.Next()
	}
}

// GenerateToken 生成 JWT token。
func GenerateToken(user *models.User, cfg *config.Config) (string, int64, error) {
	expireHours, _ := strconv.Atoi(cfg.JWTExpireHours)
	if expireHours <= 0 {
		expireHours = 24
	}
	expiresAt := time.Now().Add(time.Duration(expireHours) * time.Hour)
	expiresIn := int64(time.Duration(expireHours) * time.Hour / time.Second)

	claims := jwt.MapClaims{
		"sub":      strconv.FormatUint(uint64(user.ID), 10),
		"username": user.Username,
		"iat":      time.Now().Unix(),
		"exp":      expiresAt.Unix(),
	}
	if user.OrganizationID != nil {
		claims["org_id"] = *user.OrganizationID
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(cfg.GetJWTSecret())
	if err != nil {
		return "", 0, err
	}

	return tokenStr, expiresIn, nil
}
