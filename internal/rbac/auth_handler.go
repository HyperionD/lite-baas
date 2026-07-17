package rbac

import (
	"strconv"

	"lite-baas/internal/baas"
	"lite-baas/pkg/httpresp"
	appErr "lite-baas/pkg/errors"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// AuthHandler 认证相关的 HTTP 处理器。
type AuthHandler struct {
	userRepo *UserRepo
	permRepo *PermissionRepo
	cfg      *baas.Config
}

// NewAuthHandler 创建 AuthHandler 实例。
func NewAuthHandler(userRepo *UserRepo, permRepo *PermissionRepo, cfg *baas.Config) *AuthHandler {
	return &AuthHandler{
		userRepo: userRepo,
		permRepo: permRepo,
		cfg:      cfg,
	}
}

// Login 用户登录 POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 查找用户
	user, err := h.userRepo.FindByUsername(req.Username)
	if err != nil {
		httpresp.RespondError(c, appErr.Unauthorized("用户名或密码错误"))
		return
	}

	// 检查用户状态
	if user.Status != "active" {
		httpresp.RespondError(c, appErr.Unauthorized("用户已被禁用"))
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		httpresp.RespondError(c, appErr.Unauthorized("用户名或密码错误"))
		return
	}

	// 生成 JWT（勾选记住我时有效期 7 天）
	const rememberMeHours = 24 * 7

	// 加载用户权限
	permissions, err := h.permRepo.GetUserPermissions(user.ID)
	if err != nil {
		permissions = []string{}
	}

	var token string
	var expiresIn int64
	if req.RememberMe {
		token, expiresIn, err = GenerateToken(user, h.cfg, permissions, rememberMeHours)
	} else {
		token, expiresIn, err = GenerateToken(user, h.cfg, permissions)
	}
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("令牌生成失败"))
		return
	}

	// 清除敏感字段
	user.PasswordHash = ""

	httpresp.Success(c, LoginResp{
		Token:     token,
		User:      user,
		ExpiresIn: expiresIn,
	})
}

// Me 获取当前登录用户信息 GET /api/v1/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	userID, _ := c.Get(baas.CtxUserID)

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		httpresp.RespondError(c, appErr.NotFound("用户"))
		return
	}

	user.PasswordHash = ""

	// 从 DB 直接加载权限（绕过 context，更可靠）
	permissions, err := h.permRepo.GetUserPermissions(user.ID)
	if err != nil {
		permissions = []string{}
	}

	// 获取角色信息
	roles, err := h.getUserRoles(user.ID)
	if err != nil {
		roles = []Role{}
	}
	user.Roles = roles

	httpresp.Success(c, gin.H{
		"user":        user,
		"roles":       roles,
		"permissions": permissions,
	})
}

// getUserRoles 获取用户的角色详情。
// 从 PermissionRepo 的 DB 实例查询（共享同一连接池）。
func (h *AuthHandler) getUserRoles(userID uint) ([]Role, error) {
	sqlStr := `SELECT r.id, r.name, r.slug, r.description, r.is_system, r.organization_id, r.created_at, r.updated_at
		FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ?`
	rows, err := h.permRepo.db.Query(sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, rows.Err()
}

// Register 注册用户 POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresp.RespondError(c, err)
		return
	}

	// 检查用户名是否已存在
	if existing, _ := h.userRepo.FindByUsername(req.Username); existing != nil {
		httpresp.RespondError(c, appErr.Conflict("用户名已存在"))
		return
	}

	// 哈希密码
	bcost, _ := strconv.Atoi(h.cfg.BcryptCost)
	if bcost <= 0 {
		bcost = bcrypt.DefaultCost
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcost)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("密码加密失败"))
		return
	}

	user := &User{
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
		httpresp.RespondError(c, appErr.Internal("用户创建失败"))
		return
	}

	user.PasswordHash = ""
	httpresp.Created(c, user)
}

// RefreshToken 刷新 JWT token POST /api/v1/auth/refresh
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	userID, _ := c.Get(baas.CtxUserID)

	user, err := h.userRepo.FindByID(userID.(uint))
	if err != nil {
		httpresp.RespondError(c, appErr.Unauthorized("用户不存在"))
		return
	}

	if user.Status != "active" {
		httpresp.RespondError(c, appErr.Unauthorized("用户已被禁用"))
		return
	}

	permissions, err := h.permRepo.GetUserPermissions(user.ID)
	if err != nil {
		permissions = []string{}
	}

	token, expiresIn, err := GenerateToken(user, h.cfg, permissions)
	if err != nil {
		httpresp.RespondError(c, appErr.Internal("令牌刷新失败"))
		return
	}

	user.PasswordHash = ""
	httpresp.Success(c, LoginResp{
		Token:     token,
		User:      user,
		ExpiresIn: expiresIn,
	})
}
