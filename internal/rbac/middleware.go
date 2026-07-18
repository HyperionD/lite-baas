package rbac

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"lite-baas/internal/baas"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware JWT 认证中间件。
// 从 Authorization 头部提取 Bearer token，验证、加载用户信息并注入权限到 context。
func AuthMiddleware(userRepo *UserRepo, permRepo *PermissionRepo, cfg *baas.Config) gin.HandlerFunc {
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
		c.Set(baas.CtxUserID, uint(userID))
		c.Set(baas.CtxUsername, user.Username)
		if user.OrganizationID != nil {
			c.Set(baas.CtxOrgID, *user.OrganizationID)
		}

		// 加载用户权限（从 DB 实时查询）
		permissions, err := permRepo.GetUserPermissions(uint(userID))
		if err != nil {
			log.Printf("[auth] 加载用户权限失败 (userID=%d): %v", userID, err)
			httpresp.RespondError(c, appErr.Internal("加载用户权限失败，请稍后重试"))
			return
		}
		c.Set("permissions", permissions)

		c.Next()
	}
}

// GenerateToken 生成 JWT token。
// 可传入自定义过期小时数（expireHours），否则从 cfg 读取。
// 注意：权限从 DB 实时查询，不写入 JWT。
func GenerateToken(user *User, cfg *baas.Config, _ []string, expireHours ...int) (string, int64, error) {
	hours := 24
	if len(expireHours) > 0 && expireHours[0] > 0 {
		hours = expireHours[0]
	} else {
		h, _ := strconv.Atoi(cfg.JWTExpireHours)
		if h > 0 {
			hours = h
		}
	}
	expiresAt := time.Now().Add(time.Duration(hours) * time.Hour)
	expiresIn := int64(time.Duration(hours) * time.Hour / time.Second)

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
