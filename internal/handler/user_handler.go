package handler

import (
	"strconv"

	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"
	"lite-baas/pkg/pagination"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"database/sql"
)

// UserHandler 用户管理的 HTTP 处理器。
type UserHandler struct {
	userRepo *repository.UserRepo
}

// NewUserHandler 创建 UserHandler 实例。
func NewUserHandler(userRepo *repository.UserRepo) *UserHandler {
	return &UserHandler{
		userRepo: userRepo,
	}
}

// List 列出用户 GET /api/v1/users
func (h *UserHandler) List(c *gin.Context) {
	p := pagination.FromQuery(c)
	users, total, err := h.userRepo.FindAll(p.Page, p.PageSize)
	if err != nil {
		RespondError(c, appErr.Internal("获取用户列表失败"))
		return
	}
	meta := pagination.Meta{Total: total, Page: p.Page, PageSize: p.PageSize}
	SuccessWithMeta(c, users, meta)
}

// Create 创建用户 POST /api/v1/users
func (h *UserHandler) Create(c *gin.Context) {
	var req models.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 检查用户名唯一性
	if existing, _ := h.userRepo.FindByUsername(req.Username); existing != nil {
		RespondError(c, appErr.Conflict("用户名已存在"))
		return
	}

	// 哈希密码
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		RespondError(c, appErr.Internal("密码加密失败"))
		return
	}

	user := &models.User{
		Username:       req.Username,
		PasswordHash:   string(hash),
		Email:          req.Email,
		DisplayName:    req.DisplayName,
		OrganizationID: req.OrganizationID,
		Status:         "active",
	}
	if user.DisplayName == "" {
		user.DisplayName = user.Username
	}

	if err := h.userRepo.Create(user); err != nil {
		RespondError(c, appErr.Internal("用户创建失败"))
		return
	}

	user.PasswordHash = ""
	Created(c, user)
}

// Get 获取用户详情 GET /api/v1/users/:uid
func (h *UserHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("用户"))
		} else {
			RespondError(c, appErr.Internal("获取用户失败"))
		}
		return
	}

	user.PasswordHash = ""
	Success(c, user)
}

// Update 更新用户 PUT /api/v1/users/:uid
func (h *UserHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	user, err := h.userRepo.FindByID(uint(id))
	if err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("用户"))
		} else {
			RespondError(c, appErr.Internal("获取用户失败"))
		}
		return
	}

	var req models.UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.OrganizationID != nil {
		user.OrganizationID = req.OrganizationID
	}
	if req.Status != nil {
		user.Status = *req.Status
	}
	if req.Password != nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			RespondError(c, appErr.Internal("密码加密失败"))
			return
		}
		user.PasswordHash = string(hash)
	}

	if err := h.userRepo.Update(user); err != nil {
		RespondError(c, appErr.Internal("更新用户失败"))
		return
	}

	user.PasswordHash = ""
	Success(c, user)
}

// Delete 删除用户 DELETE /api/v1/users/:uid
func (h *UserHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("uid"), 10, 64)
	if err != nil {
		RespondError(c, err)
		return
	}

	if _, err := h.userRepo.FindByID(uint(id)); err != nil {
		if err == sql.ErrNoRows {
			RespondError(c, appErr.NotFound("用户"))
		} else {
			RespondError(c, appErr.Internal("获取用户失败"))
		}
		return
	}

	if err := h.userRepo.Delete(uint(id)); err != nil {
		RespondError(c, appErr.Internal("删除用户失败"))
		return
	}
	NoContent(c)
}
