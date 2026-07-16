package baas

import (
	"database/sql"
	"strconv"

	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// AnnouncementHandler 公告 HTTP 处理器。
type AnnouncementHandler struct {
	repo *AnnouncementRepo
}

func NewAnnouncementHandler(db *sql.DB) *AnnouncementHandler {
	return &AnnouncementHandler{repo: NewAnnouncementRepo(db)}
}

// List 分页查询公告列表 GET /api/v1/announcements
func (h *AnnouncementHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	items, total, err := h.repo.List(page, pageSize)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取公告列表失败"))
		return
	}
	httpresp.SuccessWithMeta(c, items, map[string]any{"total": total})
}

// Create 创建公告 POST /api/v1/announcements
func (h *AnnouncementHandler) Create(c *gin.Context) {
	var req CreateAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("请填写公告标题"))
		return
	}

	a, err := h.repo.Create(req)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("创建公告失败"))
		return
	}
	httpresp.Success(c, a)
}

// Update 更新公告 PUT /api/v1/announcements/:id
func (h *AnnouncementHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效 ID"))
		return
	}

	var req UpdateAnnouncementReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效请求"))
		return
	}

	if err := h.repo.Update(id, req); err != nil {
		httpresp.RespondError(c, appErr.Internal("更新公告失败"))
		return
	}

	a, _ := h.repo.GetByID(id)
	httpresp.Success(c, a)
}

// Delete 删除公告 DELETE /api/v1/announcements/:id
func (h *AnnouncementHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, appErr.BadRequest("无效 ID"))
		return
	}

	if err := h.repo.Delete(id); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除公告失败"))
		return
	}
	httpresp.Success(c, gin.H{"ok": true})
}

// GetLatest 获取最新发布公告 GET /api/v1/announcements/latest
func (h *AnnouncementHandler) GetLatest(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "5")
	limit, _ := strconv.Atoi(limitStr)
	if limit < 1 || limit > 20 {
		limit = 5
	}

	items, err := h.repo.GetLatest(limit)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取公告失败"))
		return
	}
	httpresp.Success(c, items)
}
