package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// RoleRepo 角色数据访问层。
type RoleRepo struct {
	db *gorm.DB
}

// NewRoleRepo 创建 RoleRepo 实例。
func NewRoleRepo(db *gorm.DB) *RoleRepo {
	return &RoleRepo{db: db}
}

// Create 创建角色及其权限关联。
func (r *RoleRepo) Create(role *models.Role, permissionIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(role).Error; err != nil {
			return err
		}
		return r.syncPermissions(tx, role.ID, permissionIDs)
	})
}

// FindByID 按 ID 查找角色（含权限）。
func (r *RoleRepo) FindByID(id uint) (*models.Role, error) {
	var role models.Role
	err := r.db.Preload("Permissions").Preload("Organization").First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// FindBySlug 按 slug 查找角色。
func (r *RoleRepo) FindBySlug(slug string) (*models.Role, error) {
	var role models.Role
	err := r.db.Where("slug = ?", slug).First(&role).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// FindAll 查询所有角色。
func (r *RoleRepo) FindAll(orgID *uint) ([]models.Role, error) {
	var roles []models.Role
	q := r.db.Preload("Permissions").Order("is_system DESC, created_at ASC")
	if orgID != nil {
		q = q.Where("organization_id = ? OR organization_id IS NULL", *orgID)
	}
	err := q.Find(&roles).Error
	return roles, err
}

// Update 更新角色基本信息。
func (r *RoleRepo) Update(role *models.Role) error {
	return r.db.Save(role).Error
}

// UpdateWithPermissions 更新角色并同步权限。
func (r *RoleRepo) UpdateWithPermissions(role *models.Role, permissionIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(role).Error; err != nil {
			return err
		}
		return r.syncPermissions(tx, role.ID, permissionIDs)
	})
}

// Delete 删除角色及其关联。
func (r *RoleRepo) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除角色-权限关联
		if err := tx.Where("role_id = ?", id).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		// 删除用户-角色关联
		if err := tx.Where("role_id = ?", id).Delete(&models.UserProjectRole{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Role{}, id).Error
	})
}

// SyncPermissions 替换角色的权限列表。
func (r *RoleRepo) SyncPermissions(roleID uint, permissionIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return r.syncPermissions(tx, roleID, permissionIDs)
	})
}

// syncPermissions 在事务中替换角色的权限列表。
func (r *RoleRepo) syncPermissions(tx *gorm.DB, roleID uint, permissionIDs []uint) error {
	// 删除旧关联
	if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
		return err
	}
	// 插入新关联
	for _, pid := range permissionIDs {
		rp := models.RolePermission{RoleID: roleID, PermissionID: pid}
		if err := tx.Create(&rp).Error; err != nil {
			return err
		}
	}
	return nil
}

// FindPermissionsByRoleID 查询角色拥有的权限码。
func (r *RoleRepo) FindPermissionsByRoleID(roleID uint) ([]string, error) {
	var codes []string
	err := r.db.Raw(`
		SELECT p.code FROM permissions p
		INNER JOIN role_permissions rp ON rp.permission_id = p.id
		WHERE rp.role_id = ?
	`, roleID).Pluck("code", &codes).Error
	return codes, err
}
