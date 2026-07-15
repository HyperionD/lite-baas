package baas

import (
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// LicenseHandler 授权相关 HTTP 处理器。
type LicenseHandler struct {
	mgr Manager
}

// NewLicenseHandler 创建授权处理器。
func NewLicenseHandler(mgr Manager) *LicenseHandler {
	return &LicenseHandler{mgr: mgr}
}

type activateReq struct {
	Key string `json:"key" binding:"required"`
}

// Status 查询授权状态  GET /api/v1/license/status
func (h *LicenseHandler) Status(c *gin.Context) {
	httpresp.Success(c, h.mgr.GetInfo())
}

// Activate 激活授权  POST /api/v1/license/activate
func (h *LicenseHandler) Activate(c *gin.Context) {
	var req activateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}
	info, err := h.mgr.Activate(req.Key)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}
	httpresp.Success(c, info)
}
