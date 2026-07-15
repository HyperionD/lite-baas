package rbac

import (
	"database/sql"
	"strconv"

	"lite-baas/pkg/httpresp"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
)

// OrgHandler 组织机构管理的 HTTP 处理器。
type OrgHandler struct {
	orgRepo *OrgRepo
}

// NewOrgHandler 创建 OrgHandler 实例。
func NewOrgHandler(orgRepo *OrgRepo) *OrgHandler {
	return &OrgHandler{orgRepo: orgRepo}
}

// List 列出所有组织 GET /api/v1/organizations
func (h *OrgHandler) List(c *gin.Context) {
	orgs, err := h.orgRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取组织列表失败"))
		return
	}
	if orgs == nil {
		orgs = []Organization{}
	}
	httpresp.Success(c, orgs)
}

// Create 创建组织 POST /api/v1/organizations
func (h *OrgHandler) Create(c *gin.Context) {
	var req CreateOrgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 检查唯一性
	if existing, _ := h.orgRepo.FindBySlug(req.Slug); existing != nil {
		httpresp.RespondError(c, appErr.Conflict("组织标识已存在"))
		return
	}

	org := &Organization{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
	}

	if err := h.orgRepo.Create(org); err != nil {
		httpresp.RespondError(c, appErr.Internal("创建组织失败"))
		return
	}

	httpresp.Created(c, org)
}

// Get 获取组织详情 GET /api/v1/organizations/:oid
func (h *OrgHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("oid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	org, err := h.orgRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("组织"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取组织失败"))
		}
		return
	}
	httpresp.Success(c, org)
}

// Update 更新组织 PUT /api/v1/organizations/:oid
func (h *OrgHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("oid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	org, err := h.orgRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("组织"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取组织失败"))
		}
		return
	}

	var req UpdateOrgReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Name != nil {
		org.Name = *req.Name
	}
	if req.Slug != nil {
		org.Slug = *req.Slug
	}
	if req.Description != nil {
		org.Description = *req.Description
	}

	if err := h.orgRepo.Update(org); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新组织失败"))
		return
	}
	httpresp.Success(c, org)
}

// Delete 删除组织 DELETE /api/v1/organizations/:oid
func (h *OrgHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("oid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if _, err := h.orgRepo.FindByID(uint(id)); err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("组织"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取组织失败"))
		}
		return
	}

	if err := h.orgRepo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除组织失败"))
		return
	}
	httpresp.NoContent(c)
}
