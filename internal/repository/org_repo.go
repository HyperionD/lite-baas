package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// OrgRepo 组织机构数据访问层。
type OrgRepo struct {
	db *gorm.DB
}

// NewOrgRepo 创建 OrgRepo 实例。
func NewOrgRepo(db *gorm.DB) *OrgRepo {
	return &OrgRepo{db: db}
}

// Create 创建组织机构。
func (r *OrgRepo) Create(o *models.Organization) error {
	return r.db.Create(o).Error
}

// FindByID 按 ID 查找。
func (r *OrgRepo) FindByID(id uint) (*models.Organization, error) {
	var o models.Organization
	err := r.db.First(&o, id).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// FindBySlug 按 slug 查找。
func (r *OrgRepo) FindBySlug(slug string) (*models.Organization, error) {
	var o models.Organization
	err := r.db.Where("slug = ?", slug).First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// FindAll 查询所有组织机构。
func (r *OrgRepo) FindAll() ([]models.Organization, error) {
	var orgs []models.Organization
	err := r.db.Order("created_at ASC").Find(&orgs).Error
	return orgs, err
}

// Update 更新组织机构。
func (r *OrgRepo) Update(o *models.Organization) error {
	return r.db.Save(o).Error
}

// Delete 删除组织机构。
func (r *OrgRepo) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 将该组织下的用户组织设置为 NULL
		if err := tx.Model(&models.User{}).Where("organization_id = ?", id).Update("organization_id", nil).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Organization{}, id).Error
	})
}
