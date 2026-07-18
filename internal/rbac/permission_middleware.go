package rbac

import (
	"net/http"

	"lite-baas/internal/baas"

	"github.com/gin-gonic/gin"
)

// RequirePermission 返回一个中间件，检查用户是否有指定的模块级权限 code。
// 从 context 中读取 "permissions"（由 AuthMiddleware 注入）。
func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permissions, exists := c.Get("permissions")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		for _, p := range perms {
			if p == code {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": map[string]any{
				"code":    "FORBIDDEN",
				"message": "无权限访问",
			},
		})
	}
}

// RequireDataPermission 返回一个中间件，检查用户对当前数据集合是否有指定操作权限。
// 规则：
//
//	 1. 用户有 collection:write（模块级全量通过）→ 允许
//	 2. 用户有 collection:read 但无 write → 检查对象级 object_permissions
//	 3. 两者都没有 → 403
//
// 通过闭包注入 repo，避免通过 context 传递。
func RequireDataPermission(repo *PermissionRepo, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		slug := c.Param("collection_slug")
		if slug == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": map[string]any{
					"code":    "BAD_REQUEST",
					"message": "缺少集合标识",
				},
			})
			return
		}

		permissions, exists := c.Get("permissions")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		perms, ok := permissions.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		// 模块级全量通过：有 collection:write 可写任何表
		for _, p := range perms {
			if p == "collection:write" {
				c.Next()
				return
			}
		}

		// 只读操作：用户有 collection:read 即可
		if action == "read" {
			for _, p := range perms {
				if p == "collection:read" {
					c.Next()
					return
				}
			}
		}

		// 对象级检查
		userID, _ := c.Get(baas.CtxUserID)
		uid, ok := userID.(uint)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限访问",
				},
			})
			return
		}

		// 对象级检查：精确匹配 action
		ok, err := repo.CheckObjectPermission(uid, "collection", slug, action)
		if err == nil && ok {
			c.Next()
			return
		}

		// 读操作：有对象级写入权限也允许读取（写入隐含读取）
		if action == "read" {
			ok, err := repo.CheckObjectPermission(uid, "collection", slug, "write")
			if err == nil && ok {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": map[string]any{
				"code":    "FORBIDDEN",
				"message": "无权限操作此数据表",
			},
		})
		return
	}
}
