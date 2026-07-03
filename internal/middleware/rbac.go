package middleware

import (
	"net/http"
	"strconv"

	"lite-baas/internal/repository"

	"github.com/gin-gonic/gin"
)

// RequirePermission 返回一个中间件，检查当前用户是否拥有指定权限码。
// 如果是项目级资源（URL 中有 :pid 参数），则在项目作用域内检查。
// 如果是管理级资源（URL 中有 :project_slug 参数），则解析项目 slug 后检查。
func RequirePermission(userRepo *repository.UserRepo, projectRepo *repository.ProjectRepo, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get(CtxUserID)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "请先登录",
				},
			})
			return
		}

		// 确定项目 ID
		var projectID uint
		hasProject := false

		// 尝试从 :pid URL 参数获取（管理 API）
		if pidStr := c.Param("pid"); pidStr != "" {
			if pid, err := strconv.ParseUint(pidStr, 10, 64); err == nil {
				projectID = uint(pid)
				hasProject = true
			}
		}

		// 尝试从 :project_slug URL 参数获取（数据 API）
		if !hasProject {
			if slug := c.Param("project_slug"); slug != "" {
				project, err := projectRepo.FindBySlug(slug)
				if err == nil {
					projectID = project.ID
					hasProject = true
				}
			}
		}

		// 获取用户权限列表
		var codes []string
		var err error
		if hasProject {
			codes, err = userRepo.FindPermissions(userID.(uint), projectID)
		} else {
			codes, err = userRepo.FindAllPermissions(userID.(uint))
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": map[string]any{
					"code":    "INTERNAL_ERROR",
					"message": "权限查询失败",
				},
			})
			return
		}

		// 检查是否拥有所需权限
		if !hasPermission(codes, code) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": map[string]any{
					"code":    "FORBIDDEN",
					"message": "无权限执行此操作（需要权限: " + code + "）",
				},
			})
			return
		}

		c.Next()
	}
}

// RequireAnyPermission 返回一个中间件，检查用户是否拥有任一指定权限码。
func RequireAnyPermission(userRepo *repository.UserRepo, projectRepo *repository.ProjectRepo, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get(CtxUserID)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": map[string]any{
					"code":    "UNAUTHORIZED",
					"message": "请先登录",
				},
			})
			return
		}

		// 确定项目 ID（逻辑同上）
		var projectID uint
		hasProject := false
		if pidStr := c.Param("pid"); pidStr != "" {
			if pid, err := strconv.ParseUint(pidStr, 10, 64); err == nil {
				projectID = uint(pid)
				hasProject = true
			}
		}
		if !hasProject {
			if slug := c.Param("project_slug"); slug != "" {
				project, err := projectRepo.FindBySlug(slug)
				if err == nil {
					projectID = project.ID
					hasProject = true
				}
			}
		}

		var userCodes []string
		var err error
		if hasProject {
			userCodes, err = userRepo.FindPermissions(userID.(uint), projectID)
		} else {
			userCodes, err = userRepo.FindAllPermissions(userID.(uint))
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": map[string]any{
					"code":    "INTERNAL_ERROR",
					"message": "权限查询失败",
				},
			})
			return
		}

		for _, code := range codes {
			if hasPermission(userCodes, code) {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": map[string]any{
				"code":    "FORBIDDEN",
				"message": "无权限执行此操作",
			},
		})
	}
}

// hasPermission 检查权限码列表中是否包含指定权限码。
func hasPermission(userCodes []string, code string) bool {
	for _, c := range userCodes {
		if c == code {
			return true
		}
	}
	return false
}
