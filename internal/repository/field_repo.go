package repository

import (
	"lite-baas/internal/models"

	"gorm.io/gorm"
)

// FieldRepo 字段数据访问层。
type FieldRepo struct {
	db *gorm.DB
}

func NewFieldRepo(db *gorm.DB) *FieldRepo {
	return &FieldRepo{db: db}
}

func (r *FieldRepo) Create(f *models.Field) error {
	return r.db.Create(f).Error
}

func (r *FieldRepo) FindByID(id uint) (*models.Field, error) {
	var f models.Field
	err := r.db.First(&f, id).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// FindByCollectionID 获取指定集合下的所有字段，按 sort_order 排序。
func (r *FieldRepo) FindByCollectionID(collectionID uint) ([]models.Field, error) {
	var fields []models.Field
	err := r.db.Where("collection_id = ?", collectionID).
		Order("sort_order ASC").Find(&fields).Error
	return fields, err
}

func (r *FieldRepo) Update(f *models.Field) error {
	return r.db.Save(f).Error
}

func (r *FieldRepo) Delete(id uint) error {
	return r.db.Delete(&models.Field{}, id).Error
}

func (r *FieldRepo) BatchCreate(fields []models.Field) error {
	return r.db.Create(&fields).Error
}
