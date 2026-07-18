package rbac

import (
	"fmt"
	"strconv"

	"lite-baas/internal/baas"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// PermissionHandler 权限 HTTP 处理器。
type PermissionHandler struct {
	permRepo *PermissionRepo
	roleRepo *RoleRepo
}

// NewPermissionHandler 创建 PermissionHandler。
func NewPermissionHandler(permRepo *PermissionRepo, roleRepo *RoleRepo) *PermissionHandler {
	return &PermissionHandler{permRepo: permRepo, roleRepo: roleRepo}
}

// ListPermissions 获取所有权限 GET /api/v1/permissions
func (h *PermissionHandler) ListPermissions(c *gin.Context) {
	perms, err := h.permRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取权限列表失败"))
		return
	}
	httpresp.Success(c, perms)
}

// GetRolePermissions 获取角色的模块级权限 GET /api/v1/roles/:rid/permissions
func (h *PermissionHandler) GetRolePermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}

	codes, err := h.permRepo.GetRolePermissionCodes(uint(rid))
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取角色权限失败"))
		return
	}
	httpresp.Success(c, codes)
}

// SetRolePermissions 设置角色的模块级权限 PUT /api/v1/roles/:rid/permissions
func (h *PermissionHandler) SetRolePermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}

	var req struct {
		Codes []string `json:"codes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Codes == nil {
		req.Codes = []string{}
	}

	if err := h.permRepo.SetRolePermissions(uint(rid), req.Codes); err != nil {
		httpresp.RespondError(c, appErr.Internal("设置角色权限失败"))
		return
	}
	httpresp.Success(c, req.Codes)
}

var knownObjectTypes = map[string]bool{
	"collection": true,
}

var knownActions = map[string]bool{
	"read":  true,
	"write": true,
}

// GetRoleObjectPermissions 获取角色的对象级权限 GET /api/v1/roles/:rid/object-permissions/:type
func (h *PermissionHandler) GetRoleObjectPermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}
	objectType := c.Param("type")
	if objectType == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少资源类型"))
		return
	}
	if !knownObjectTypes[objectType] {
		httpresp.RespondError(c, appErr.BadRequest(fmt.Sprintf("不支持的资源类型: %s", objectType)))
		return
	}

	perms, err := h.permRepo.GetObjectPermissions(uint(rid), objectType)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取对象级权限失败"))
		return
	}
	httpresp.Success(c, perms)
}

// SetRoleObjectPermissions 设置角色的对象级权限 PUT /api/v1/roles/:rid/object-permissions/:type
func (h *PermissionHandler) SetRoleObjectPermissions(c *gin.Context) {
	rid, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效的角色 ID"))
		return
	}
	objectType := c.Param("type")
	if objectType == "" {
		httpresp.RespondError(c, appErr.BadRequest("缺少资源类型"))
		return
	}
	if !knownObjectTypes[objectType] {
		httpresp.RespondError(c, appErr.BadRequest(fmt.Sprintf("不支持的资源类型: %s", objectType)))
		return
	}

	var req struct {
		Permissions []ObjectPermissionInput `json:"permissions"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Permissions == nil {
		req.Permissions = []ObjectPermissionInput{}
	}

	// 校验 action 值
	for _, p := range req.Permissions {
		if !knownActions[p.Action] {
			httpresp.RespondError(c, appErr.ValidationError("无效的权限操作", fmt.Sprintf("'%s' 不是有效的操作（read/write）", p.Action)))
			return
		}
	}

	if err := h.permRepo.SetObjectPermissions(uint(rid), objectType, req.Permissions); err != nil {
		httpresp.RespondError(c, appErr.Internal("设置对象级权限失败"))
		return
	}
	httpresp.Success(c, req.Permissions)
}

// GetUserPermissions 获取当前用户权限 GET /api/v1/me/permissions
func (h *PermissionHandler) GetUserPermissions(c *gin.Context) {
	userID, exists := c.Get(baas.CtxUserID)
	if !exists {
		httpresp.RespondError(c, appErr.Unauthorized("未认证"))
		return
	}
	uid, ok := userID.(uint)
	if !ok {
		httpresp.RespondError(c, appErr.Internal("用户身份信息异常"))
		return
	}

	codes, err := h.permRepo.GetUserPermissions(uid)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取用户权限失败"))
		return
	}

	objectPerms, err := h.permRepo.GetUserObjectPermissions(uid, "collection")
	if err != nil {
		objectPerms = []ObjectPermission{}
	}

	httpresp.Success(c, gin.H{
		"permissions":        codes,
		"object_permissions": objectPerms,
	})
}
