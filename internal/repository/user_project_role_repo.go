package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// UserProjectRoleRepo 用户-角色绑定数据访问层。
type UserProjectRoleRepo struct {
	db *gorm.DB
}

// NewUserProjectRoleRepo 创建 UserProjectRoleRepo 实例。
func NewUserProjectRoleRepo(db *gorm.DB) *UserProjectRoleRepo {
	return &UserProjectRoleRepo{db: db}
}

// Set 为用户绑定角色（先删后插，确保唯一绑定）。
// 项目的隔离由角色本身的 ProjectID 决定。
func (r *UserProjectRoleRepo) Set(userID, roleID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除用户现有的相同角色绑定
		if err := tx.Where("user_id = ? AND role_id = ?", userID, roleID).
			Delete(&models.UserProjectRole{}).Error; err != nil {
			return err
		}
		// 插入新绑定
		return tx.Create(&models.UserProjectRole{
			UserID: userID,
			RoleID: roleID,
		}).Error
	})
}

// FindByUser 查询用户的所有角色绑定。
func (r *UserProjectRoleRepo) FindByUser(userID uint) ([]models.UserProjectRole, error) {
	var bindings []models.UserProjectRole
	err := r.db.Where("user_id = ?", userID).
		Preload("Role.Project").
		Preload("Role.Permissions").
		Find(&bindings).Error
	return bindings, err
}

// FindByUserAndProject 查询用户在指定项目中的角色绑定（通过 Role.ProjectID 关联）。
func (r *UserProjectRoleRepo) FindByUserAndProject(userID, projectID uint) ([]models.UserProjectRole, error) {
	var bindings []models.UserProjectRole
	err := r.db.
		Joins("JOIN roles ON roles.id = user_project_roles.role_id").
		Where("user_project_roles.user_id = ? AND (roles.project_id = ? OR roles.project_id IS NULL)", userID, projectID).
		Preload("Role.Project").
		Preload("Role.Permissions").
		Find(&bindings).Error
	return bindings, err
}

// Remove 删除用户的某个角色绑定。
func (r *UserProjectRoleRepo) Remove(userID, roleID uint) error {
	return r.db.Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&models.UserProjectRole{}).Error
}
