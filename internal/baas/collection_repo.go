package baas

import (
	"database/sql"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
)

// CollectionRepo 数据表访问层。
type CollectionRepo struct {
	db *sql.DB
}

func NewCollectionRepo(db *sql.DB) *CollectionRepo {
	return &CollectionRepo{db: db}
}

var collectionCols = []string{"id", "table_name", "api_slug", "description", "is_system", "datasource_id", "origin", "created_at", "updated_at"}

func scanCollection(row *sql.Row) (*Collection, error) {
	c := &Collection{}
	err := row.Scan(&c.ID, &c.DbTableName, &c.APISlug, &c.Description, &c.IsSystem, &c.DataSourceID, &c.Origin, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CollectionRepo) Create(c *Collection) error {
	sqlStr, args, err := sq.Insert(TableCollections).
		Columns("table_name", "api_slug", "description", "is_system", "datasource_id", "origin", "created_at", "updated_at").
		Values(c.DbTableName, c.APISlug, c.Description, boolToInt(c.IsSystem),
			c.DataSourceID, originOr(c.Origin),
			sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).
		ToSql()
	if err != nil {
		return err
	}
	result, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return fmt.Errorf("CollectionRepo.Create: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = uint(id)
	return nil
}

func (r *CollectionRepo) FindAll() ([]Collection, error) {
	sqlStr, args, _ := sq.Select(collectionCols...).From(TableCollections).OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}

	// 先读取所有集合，关闭 rows，避免嵌套查询死锁
	var collections []Collection
	var ids []uint
	for rows.Next() {
		var c Collection
		if err := rows.Scan(&c.ID, &c.DbTableName, &c.APISlug, &c.Description, &c.IsSystem, &c.DataSourceID, &c.Origin, &c.CreatedAt, &c.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		collections = append(collections, c)
		ids = append(ids, c.ID)
	}
	rows.Close()

	if collections == nil {
		collections = []Collection{}
		return collections, nil
	}

	// 批量加载所有字段（一次查询，按 collection_id 分组）
	fieldsMap, err := r.loadAllFields(ids)
	if err != nil {
		return nil, err
	}

	for i := range collections {
		collections[i].Fields = fieldsMap[collections[i].ID]
	}

	return collections, nil
}

func (r *CollectionRepo) FindByID(id uint) (*Collection, error) {
	sqlStr, args, _ := sq.Select(collectionCols...).From(TableCollections).Where("id = ?", id).ToSql()
	c, err := scanCollection(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	c.Fields, err = r.loadFields(c.ID)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CollectionRepo) FindByTableName(tableName string) (*Collection, error) {
	sqlStr, args, _ := sq.Select(collectionCols...).From(TableCollections).Where("table_name = ?", tableName).ToSql()
	c, err := scanCollection(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	c.Fields, err = r.loadFields(c.ID)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CollectionRepo) FindByAPISlug(apiSlug string) (*Collection, error) {
	sqlStr, args, _ := sq.Select(collectionCols...).From(TableCollections).Where("api_slug = ?", apiSlug).ToSql()
	c, err := scanCollection(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	c.Fields, err = r.loadFields(c.ID)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CollectionRepo) Update(c *Collection) error {
	sqlStr, args, _ := sq.Update(TableCollections).
		Set("table_name", c.DbTableName).
		Set("api_slug", c.APISlug).
		Set("description", c.Description).
		Set("is_system", boolToInt(c.IsSystem)).
		Set("datasource_id", c.DataSourceID).
		Set("origin", originOr(c.Origin)).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", c.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *CollectionRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableCollections).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *CollectionRepo) loadFields(collectionID uint) ([]Field, error) {
	rows, err := r.db.Query(
		"SELECT id, collection_id, name, column_name, field_type, required, \"unique\", default_value, max_length, sort_order, is_indexed, created_at, updated_at FROM "+
			TableFields+" WHERE collection_id = ? ORDER BY sort_order ASC",
		collectionID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []Field
	for rows.Next() {
		var f Field
		if err := rows.Scan(&f.ID, &f.CollectionID, &f.Name, &f.ColumnName, &f.FieldType,
			&f.Required, &f.Unique, &f.DefaultValue, &f.MaxLength,
			&f.SortOrder, &f.IsIndexed, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		fields = append(fields, f)
	}
	if fields == nil {
		fields = []Field{}
	}
	return fields, rows.Err()
}

// loadAllFields 批量加载多个集合的字段，返回 collectionID → []Field 的映射。
func (r *CollectionRepo) loadAllFields(collectionIDs []uint) (map[uint][]Field, error) {
	if len(collectionIDs) == 0 {
		return map[uint][]Field{}, nil
	}

	// 构建 IN 查询的占位符
	placeholders := make([]string, len(collectionIDs))
	args := make([]any, len(collectionIDs))
	for i, id := range collectionIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := "SELECT id, collection_id, name, column_name, field_type, required, \"unique\", default_value, max_length, sort_order, is_indexed, created_at, updated_at FROM " +
		TableFields + " WHERE collection_id IN (" + strings.Join(placeholders, ",") + ") ORDER BY collection_id, sort_order ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[uint][]Field)
	for rows.Next() {
		var f Field
		if err := rows.Scan(&f.ID, &f.CollectionID, &f.Name, &f.ColumnName, &f.FieldType,
			&f.Required, &f.Unique, &f.DefaultValue, &f.MaxLength,
			&f.SortOrder, &f.IsIndexed, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		result[f.CollectionID] = append(result[f.CollectionID], f)
	}

	// 确保每个 collectionID 都有至少一个空数组
	for _, id := range collectionIDs {
		if _, ok := result[id]; !ok {
			result[id] = []Field{}
		}
	}

	return result, rows.Err()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func originOr(o string) string {
	if o == "" {
		return "create"
	}
	return o
}
