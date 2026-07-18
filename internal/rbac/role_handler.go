package rbac

import (
	"database/sql"
	"strconv"

	"lite-baas/pkg/httpresp"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// RoleHandler 角色管理的 HTTP 处理器。
type RoleHandler struct {
	roleRepo *RoleRepo
}

// NewRoleHandler 创建 RoleHandler 实例。
func NewRoleHandler(roleRepo *RoleRepo) *RoleHandler {
	return &RoleHandler{roleRepo: roleRepo}
}

// List 列出角色 GET /api/v1/roles
func (h *RoleHandler) List(c *gin.Context) {
	roles, err := h.roleRepo.FindAll(nil)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取角色列表失败"))
		return
	}
	if roles == nil {
		roles = []Role{}
	}
	httpresp.Success(c, roles)
}

// Create 创建角色 POST /api/v1/roles
func (h *RoleHandler) Create(c *gin.Context) {
	var req CreateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 检查 slug 唯一性
	if existing, _ := h.roleRepo.FindBySlug(req.Slug); existing != nil {
		httpresp.RespondError(c, appErr.Conflict("角色标识已存在"))
		return
	}

	role := &Role{
		Name:           req.Name,
		Slug:           req.Slug,
		Description:    req.Description,
		OrganizationID: req.OrganizationID,
		IsSystem:       false,
	}

	if err := h.roleRepo.Create(role); err != nil {
		httpresp.RespondError(c, appErr.Internal("创建角色失败"))
		return
	}

	// 重新加载
	created, _ := h.roleRepo.FindByID(role.ID)
	httpresp.Created(c, created)
}

// Get 获取角色详情 GET /api/v1/roles/:rid
func (h *RoleHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	role, err := h.roleRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("角色"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取角色失败"))
		}
		return
	}
	httpresp.Success(c, role)
}

// Update 更新角色 PUT /api/v1/roles/:rid
func (h *RoleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	role, err := h.roleRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("角色"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取角色失败"))
		}
		return
	}

	var req UpdateRoleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Slug != nil && *req.Slug != role.Slug {
		// 检查 slug 唯一性
		if existing, _ := h.roleRepo.FindBySlug(*req.Slug); existing != nil && existing.ID != role.ID {
			httpresp.RespondError(c, appErr.Conflict("角色标识已存在"))
			return
		}
		role.Slug = *req.Slug
	}
	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := h.roleRepo.Update(role); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新角色失败"))
		return
	}

	updated, _ := h.roleRepo.FindByID(role.ID)
	httpresp.Success(c, updated)
}

// Delete 删除角色 DELETE /api/v1/roles/:rid
func (h *RoleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("rid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	role, err := h.roleRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("角色"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取角色失败"))
		}
		return
	}

	// 系统角色不可删除
	if role.IsSystem {
		httpresp.RespondError(c, appErr.BadRequest("系统预置角色不可删除"))
		return
	}

	if err := h.roleRepo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除角色失败"))
		return
	}
	httpresp.NoContent(c)
}
