package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// CollectionRepo 数据表访问层。
type CollectionRepo struct {
	db *gorm.DB
}

func NewCollectionRepo(db *gorm.DB) *CollectionRepo {
	return &CollectionRepo{db: db}
}

func (r *CollectionRepo) Create(c *models.Collection) error {
	return r.db.Create(c).Error
}

// FindAll 获取指定项目下的所有集合，预加载字段（按 sort_order 排序）。
func (r *CollectionRepo) FindAll(projectID uint) ([]models.Collection, error) {
	var collections []models.Collection
	err := r.db.Where("project_id = ?", projectID).
		Preload("Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).Order("created_at DESC").Find(&collections).Error
	return collections, err
}

// FindByID 根据 ID 查找集合，预加载字段和所属项目。
func (r *CollectionRepo) FindByID(id uint) (*models.Collection, error) {
	var c models.Collection
	err := r.db.Preload("Fields", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC")
	}).Preload("Project").First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindByTableName 根据项目ID和物理表名查找数据表。
func (r *CollectionRepo) FindByTableName(projectID uint, tableName string) (*models.Collection, error) {
	var c models.Collection
	err := r.db.Where("project_id = ? AND table_name = ?", projectID, tableName).
		Preload("Fields").First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// FindByAPISlug 根据项目 ID 和 API 路径段查找数据表（预加载字段）。
func (r *CollectionRepo) FindByAPISlug(projectID uint, apiSlug string) (*models.Collection, error) {
	var c models.Collection
	err := r.db.Where("project_id = ? AND api_slug = ?", projectID, apiSlug).
		Preload("Fields", func(db *gorm.DB) *gorm.DB {
			return db.Order("sort_order ASC")
		}).First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CollectionRepo) Update(c *models.Collection) error {
	return r.db.Save(c).Error
}

func (r *CollectionRepo) Delete(id uint) error {
	return r.db.Delete(&models.Collection{}, id).Error
}
