package appdev

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// MenuRepo 菜单数据访问层。
type MenuRepo struct {
	db *sql.DB
}

func NewMenuRepo(db *sql.DB) *MenuRepo {
	return &MenuRepo{db: db}
}

var menuCols = []string{"id", "name", "path", "icon", "parent_id", "sort_order", "created_at", "updated_at"}

func scanMenu(row *sql.Row) (*Menu, error) {
	m := &Menu{}
	err := row.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *MenuRepo) Create(m *Menu) error {
	sqlStr, args, err := sq.Insert(TableMenus).
		Columns("name", "path", "icon", "parent_id", "sort_order", "created_at", "updated_at").
		Values(m.Name, m.Path, m.Icon, m.ParentID, m.SortOrder,
			sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).ToSql()
	if err != nil {
		return err
	}
	result, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	m.ID = uint(id)
	return nil
}

func (r *MenuRepo) FindAll() ([]Menu, error) {
	sqlStr, args, _ := sq.Select(menuCols...).From(TableMenus).OrderBy("sort_order ASC, id ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menus []Menu
	for rows.Next() {
		var m Menu
		if err := rows.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		menus = append(menus, m)
	}
	if menus == nil {
		menus = []Menu{}
	}
	return menus, rows.Err()
}

func (r *MenuRepo) FindByID(id uint) (*Menu, error) {
	sqlStr, args, _ := sq.Select(menuCols...).From(TableMenus).Where("id = ?", id).ToSql()
	return scanMenu(r.db.QueryRow(sqlStr, args...))
}

func (r *MenuRepo) Update(m *Menu) error {
	sqlStr, args, _ := sq.Update(TableMenus).
		Set("name", m.Name).
		Set("path", m.Path).
		Set("icon", m.Icon).
		Set("parent_id", m.ParentID).
		Set("sort_order", m.SortOrder).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", m.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *MenuRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableMenus).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}
