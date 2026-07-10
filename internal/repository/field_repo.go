package repository

import (
	"database/sql"
	"fmt"

	"lite-baas/internal/database"
	"lite-baas/internal/models"

	sq "github.com/Masterminds/squirrel"
)

// FieldRepo 字段数据访问层。
type FieldRepo struct {
	db *sql.DB
}

func NewFieldRepo(db *sql.DB) *FieldRepo {
	return &FieldRepo{db: db}
}

var fieldCols = []string{"id", "collection_id", "name", "column_name", "field_type", "required", "\"unique\"", "default_value", "max_length", "sort_order", "is_indexed", "created_at", "updated_at"}

func scanField(row *sql.Row) (*models.Field, error) {
	f := &models.Field{}
	err := row.Scan(&f.ID, &f.CollectionID, &f.Name, &f.ColumnName, &f.FieldType,
		&f.Required, &f.Unique, &f.DefaultValue, &f.MaxLength,
		&f.SortOrder, &f.IsIndexed, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (r *FieldRepo) Create(f *models.Field) error {
	sqlStr, args, err := sq.Insert(database.TableFields).
		Columns("collection_id", "name", "column_name", "field_type", "required", "\"unique\"", "default_value", "max_length", "sort_order", "is_indexed", "created_at", "updated_at").
		Values(f.CollectionID, f.Name, f.ColumnName, f.FieldType, boolToInt(f.Required), boolToInt(f.Unique),
			f.DefaultValue, f.MaxLength, f.SortOrder, boolToInt(f.IsIndexed),
			sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).
		ToSql()
	if err != nil {
		return err
	}
	result, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return fmt.Errorf("FieldRepo.Create: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	f.ID = uint(id)
	return nil
}

func (r *FieldRepo) FindByID(id uint) (*models.Field, error) {
	sqlStr, args, _ := sq.Select("*").From(database.TableFields).Where("id = ?", id).ToSql()
	return scanField(r.db.QueryRow(sqlStr, args...))
}

func (r *FieldRepo) FindByCollectionID(collectionID uint) ([]models.Field, error) {
	sqlStr, args, _ := sq.Select("*").From(database.TableFields).
		Where("collection_id = ?", collectionID).
		OrderBy("sort_order ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []models.Field
	for rows.Next() {
		var f models.Field
		if err := rows.Scan(&f.ID, &f.CollectionID, &f.Name, &f.ColumnName, &f.FieldType,
			&f.Required, &f.Unique, &f.DefaultValue, &f.MaxLength,
			&f.SortOrder, &f.IsIndexed, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		fields = append(fields, f)
	}
	if fields == nil {
		fields = []models.Field{}
	}
	return fields, rows.Err()
}

func (r *FieldRepo) Update(f *models.Field) error {
	sqlStr, args, _ := sq.Update(database.TableFields).
		Set("name", f.Name).
		Set("column_name", f.ColumnName).
		Set("field_type", f.FieldType).
		Set("required", boolToInt(f.Required)).
		Set("\"unique\"", boolToInt(f.Unique)).
		Set("default_value", f.DefaultValue).
		Set("max_length", f.MaxLength).
		Set("sort_order", f.SortOrder).
		Set("is_indexed", boolToInt(f.IsIndexed)).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", f.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *FieldRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(database.TableFields).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *FieldRepo) BatchCreate(fields []models.Field) error {
	if len(fields) == 0 {
		return nil
	}
	builder := sq.Insert(database.TableFields).
		Columns("collection_id", "name", "column_name", "field_type", "required", "\"unique\"", "default_value", "max_length", "sort_order", "is_indexed", "created_at", "updated_at")
	for _, f := range fields {
		builder = builder.Values(f.CollectionID, f.Name, f.ColumnName, f.FieldType, boolToInt(f.Required), boolToInt(f.Unique),
			f.DefaultValue, f.MaxLength, f.SortOrder, boolToInt(f.IsIndexed),
			sq.Expr("datetime('now')"), sq.Expr("datetime('now')"))
	}
	sqlStr, args, err := builder.ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(sqlStr, args...)
	return err
}
