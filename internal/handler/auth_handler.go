package handler

import (
	"strconv"

	"lite-baas/internal/config"
	"lite-baas/internal/middleware"
	"lite-baas/internal/models"
	"lite-baas/internal/repository"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// AuthHandler 认证相关的 HTTP 处理器。
type AuthHandler struct {
	userRepo *repository.UserRepo
	cfg      *config.Config
}

// NewAuthHandler 创建 AuthHandler 实例。
func NewAuthHandler(userRepo *repository.UserRepo, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// Login 用户登录 POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 查找用户
	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil {
		RespondError(c, appErr.Unauthorized("用户名或密码错误"))
		return
	}

	// 检查用户状态
	if user.Status != "active" {
		RespondError(c, appErr.Unauthorized("用户已被禁用"))
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		RespondError(c, appErr.Unauthorized("用户名或密码错误"))
		return
	}

	// 生成 JWT
	token, expiresIn, err := middleware.GenerateToken(user, h.cfg)
	if err != nil {
		RespondError(c, appErr.Internal("令牌生成失败"))
		return
	}

	// 清除敏感字段
	user.PasswordHash = ""

	Success(c, models.LoginResp{
		Token:     token,
		User:      user,
		ExpiresIn: expiresIn,
	})
}

// Me 获取当前登录用户信息 GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get(middleware.CtxUserID)

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		RespondError(c, appErr.NotFound("用户"))
		return
	}

	user.PasswordHash = ""

	Success(c, map[string]any{
		"user": user,
	})
}

// Register 注册用户 POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondError(c, err)
		return
	}

	// 检查用户名是否已存在
	if existing, _ := h.userRepo.FindByUsername(req.Username); existing != nil {
		RespondError(c, appErr.Conflict("用户名已存在"))
		return
	}

	// 哈希密码
	bcost, _ := strconv.Atoi(h.cfg.BcryptCost)
	if bcost <= 0 {
		bcost = bcrypt.DefaultCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcost)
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

// RefreshToken 刷新 JWT token POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	userID, _ := c.Get(middleware.CtxUserID)

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		RespondError(c, appErr.Unauthorized("用户不存在"))
		return
	}

	if user.Status != "active" {
		RespondError(c, appErr.Unauthorized("用户已被禁用"))
		return
	}

	token, expiresIn, err := middleware.GenerateToken(user, h.cfg)
	if err != nil {
		RespondError(c, appErr.Internal("令牌刷新失败"))
		return
	}

	user.PasswordHash = ""
	Success(c, models.LoginResp{
		Token:     token,
		User:      user,
		ExpiresIn: expiresIn,
	})
}
