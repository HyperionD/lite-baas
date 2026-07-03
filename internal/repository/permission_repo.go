package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// PermissionRepo 权限数据访问层。
type PermissionRepo struct {
	db *gorm.DB
}

// NewPermissionRepo 创建 PermissionRepo 实例。
func NewPermissionRepo(db *gorm.DB) *PermissionRepo {
	return &PermissionRepo{db: db}
}

// FindAll 查询所有权限。
func (r *PermissionRepo) FindAll() ([]models.Permission, error) {
	var permissions []models.Permission
	err := r.db.Order("resource ASC, action ASC").Find(&permissions).Error
	return permissions, err
}

// FindByID 按 ID 查找。
func (r *PermissionRepo) FindByID(id uint) (*models.Permission, error) {
	var p models.Permission
	err := r.db.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// FindByCode 按权限码查找。
func (r *PermissionRepo) FindByCode(code string) (*models.Permission, error) {
	var p models.Permission
	err := r.db.Where("code = ?", code).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// BatchCreate 批量创建权限。
func (r *PermissionRepo) BatchCreate(permissions []models.Permission) error {
	return r.db.Create(&permissions).Error
}
