package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// ProjectRepo 项目数据访问层。
type ProjectRepo struct {
	db *gorm.DB
}

func NewProjectRepo(db *gorm.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Create(p *models.Project) error {
	return r.db.Create(p).Error
}

func (r *ProjectRepo) FindAll(page, pageSize int) ([]models.Project, int64, error) {
	var projects []models.Project
	var total int64

	if err := r.db.Model(&models.Project{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := r.db.Offset((page - 1) * pageSize).Limit(pageSize).
		Order("created_at DESC").Find(&projects).Error
	return projects, total, err
}

func (r *ProjectRepo) FindByID(id uint) (*models.Project, error) {
	var p models.Project
	err := r.db.First(&p, id).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) FindBySlug(slug string) (*models.Project, error) {
	var p models.Project
	err := r.db.Where("slug = ?", slug).First(&p).Error
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) Update(p *models.Project) error {
	return r.db.Save(p).Error
}

func (r *ProjectRepo) Delete(id uint) error {
	return r.db.Delete(&models.Project{}, id).Error
}
