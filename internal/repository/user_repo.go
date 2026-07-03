package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// UserRepo 用户数据访问层。
type UserRepo struct {
	db *gorm.DB
}

// NewUserRepo 创建 UserRepo 实例。
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// Create 创建用户。
func (r *UserRepo) Create(u *models.User) error {
	return r.db.Create(u).Error
}

// FindByID 按 ID 查找用户。
func (r *UserRepo) FindByID(id uint) (*models.User, error) {
	var u models.User
	err := r.db.First(&u, id).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByUsername 按用户名查找用户。
func (r *UserRepo) FindByUsername(username string) (*models.User, error) {
	var u models.User
	err := r.db.Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindAll 分页查询所有用户。
func (r *UserRepo) FindAll(page, pageSize int) ([]models.User, int64, error) {
	var users []models.User
	var total int64

	if err := r.db.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := r.db.Preload("Organization").Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&users).Error
	return users, total, err
}

// Update 更新用户。
func (r *UserRepo) Update(u *models.User) error {
	return r.db.Save(u).Error
}

// Delete 删除用户。
func (r *UserRepo) Delete(id uint) error {
	return r.db.Delete(&models.User{}, id).Error
}

// FindPermissions 查询用户在指定项目中的权限码列表。
// 同时检查项目级角色（roles.project_id = ?）和全局角色（roles.project_id IS NULL）。
func (r *UserRepo) FindPermissions(userID uint, projectID uint) ([]string, error) {
	var codes []string

	// 联合查询：用户 → user_project_roles → roles → role_permissions → permissions
	// 角色的 project_id 决定项目作用域
	err := r.db.Raw(`
		SELECT DISTINCT p.code
		FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		INNER JOIN roles r ON r.id = rp.role_id
		INNER JOIN user_project_roles upr ON upr.role_id = r.id
		WHERE upr.user_id = ? AND (r.project_id = ? OR r.project_id IS NULL)
	`, userID, projectID).Pluck("code", &codes).Error

	return codes, err
}

// FindAllPermissions 查询用户在所有项目中的权限码（不限定项目）。
func (r *UserRepo) FindAllPermissions(userID uint) ([]string, error) {
	var codes []string

	err := r.db.Raw(`
		SELECT DISTINCT p.code
		FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		INNER JOIN roles r ON r.id = rp.role_id
		INNER JOIN user_project_roles upr ON upr.role_id = r.id
		WHERE upr.user_id = ?
	`, userID).Pluck("code", &codes).Error

	return codes, err
}
