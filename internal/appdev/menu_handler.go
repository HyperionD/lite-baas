package appdev

import (
	"database/sql"
	"strconv"

	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/httpresp"

	"github.com/gin-gonic/gin"
)

// MenuHandler 菜单管理 HTTP 处理器。
type MenuHandler struct {
	menuRepo *MenuRepo
}

// NewMenuHandler 创建 MenuHandler 实例。
func NewMenuHandler(menuRepo *MenuRepo) *MenuHandler {
	return &MenuHandler{menuRepo: menuRepo}
}

// ---------- 管理 CRUD ----------

// List 获取所有菜单 GET /api/v1/menus
func (h *MenuHandler) List(c *gin.Context) {
	menus, err := h.menuRepo.FindAll()
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取菜单列表失败"))
		return
	}
	if menus == nil {
		menus = []Menu{}
	}
	httpresp.Success(c, menus)
}

// Create 创建菜单 POST /api/v1/menus
func (h *MenuHandler) Create(c *gin.Context) {
	var req CreateMenuReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	menu := &Menu{
		Name:      req.Name,
		Path:      req.Path,
		Icon:      req.Icon,
		ParentID:  req.ParentID,
		SortOrder: req.SortOrder,
		PermissionCode: req.PermissionCode,
	}
	if err := h.menuRepo.Create(menu); err != nil {
		httpresp.RespondError(c, appErr.Internal("菜单创建失败"))
		return
	}
	httpresp.Created(c, menu)
}

// Get 获取单个菜单 GET /api/v1/menus/:mid
func (h *MenuHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("mid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	menu, err := h.menuRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("菜单"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取菜单失败"))
		}
		return
	}
	httpresp.Success(c, menu)
}

// Update 更新菜单 PUT /api/v1/menus/:mid
func (h *MenuHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("mid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	menu, err := h.menuRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("菜单"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取菜单失败"))
		}
		return
	}

	var req UpdateMenuReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if req.Name != nil {
		menu.Name = *req.Name
	}
	if req.Path != nil {
		menu.Path = *req.Path
	}
	if req.Icon != nil {
		menu.Icon = *req.Icon
	}
	if req.ParentID != nil {
		// 防止循环引用：不能将自己或后代设为自己的父节点
		if *req.ParentID == menu.ID || isDescendant(h.menuRepo, menu.ID, *req.ParentID) {
			httpresp.RespondError(c, appErr.BadRequest("不能将菜单的父节点设置为自身或自身的子节点"))
			return
		}
		menu.ParentID = req.ParentID
	}
	if req.SortOrder != nil {
		menu.SortOrder = *req.SortOrder
	}
	if req.PermissionCode != nil {
		menu.PermissionCode = *req.PermissionCode
	}

	if err := h.menuRepo.Update(menu); err != nil {
		httpresp.RespondError(c, appErr.Internal("菜单更新失败"))
		return
	}
	httpresp.Success(c, menu)
}

// Delete 删除菜单 DELETE /api/v1/menus/:mid
func (h *MenuHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("mid"), 10, 64)
	if err != nil {
		httpresp.RespondError(c, err)
		return
	}

	if _, err := h.menuRepo.FindByID(uint(id)); err != nil {
		if err == sql.ErrNoRows {
			httpresp.RespondError(c, appErr.NotFound("菜单"))
		} else {
			httpresp.RespondError(c, appErr.Internal("获取菜单失败"))
		}
		return
	}

	if err := h.menuRepo.Delete(uint(id)); err != nil {
		httpresp.RespondError(c, appErr.Internal("删除菜单失败"))
		return
	}
	httpresp.NoContent(c)
}

// ---------- 用户端 ----------

// GetMyMenus 获取当前用户可见的菜单树 GET /api/v1/me/menus
// 根据用户的权限 code 过滤菜单。
func (h *MenuHandler) GetMyMenus(c *gin.Context) {
	permissions, exists := c.Get("permissions")
	codes, _ := permissions.([]string)
	if !exists || codes == nil {
		codes = []string{}
	}

	// 拥有 menu:write 的用户可管理菜单，可见所有菜单
	isAdmin := false
	for _, code := range codes {
		if code == "menu:write" {
			isAdmin = true
			break
		}
	}

	menus, err := h.menuRepo.FindVisibleByPermissionCodes(codes, isAdmin)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("获取菜单失败"))
		return
	}
	if menus == nil {
		menus = []Menu{}
	}
	httpresp.Success(c, menus)
}

// ---------- 辅助函数 ----------

// isDescendant 检查 candidateID 是否是 ancestorID 的后代。
func isDescendant(repo *MenuRepo, ancestorID, candidateID uint) bool {
	menu, err := repo.FindByID(candidateID)
	if err != nil || menu.ParentID == nil {
		return false
	}
	if *menu.ParentID == ancestorID {
		return true
	}
	return isDescendant(repo, ancestorID, *menu.ParentID)
}
