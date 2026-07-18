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

var menuCols = []string{"id", "name", "path", "icon", "parent_id", "sort_order", "is_header", "permission_code", "created_at", "updated_at"}

func scanMenu(row *sql.Row) (*Menu, error) {
	m := &Menu{}
	var isHdr int
	err := row.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &isHdr, &m.PermissionCode, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	m.IsHeader = isHdr != 0
	return m, nil
}

func (r *MenuRepo) Create(m *Menu) error {
	sqlStr, args, err := sq.Insert(TableMenus).
		Columns("name", "path", "icon", "parent_id", "sort_order", "is_header", "permission_code", "created_at", "updated_at").
		Values(m.Name, m.Path, m.Icon, m.ParentID, m.SortOrder, m.IsHeader, m.PermissionCode,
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
		var isHdr int
		if err := rows.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &isHdr, &m.PermissionCode, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.IsHeader = isHdr != 0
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
		Set("permission_code", m.PermissionCode).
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

// FindVisibleByPermissionCodes 根据用户的权限 code 列表获取可见菜单。
// 当 admin=true 时忽略 permission_code 过滤，返回所有菜单。
func (r *MenuRepo) FindVisibleByPermissionCodes(codes []string, admin bool) ([]Menu, error) {
	sqlStr, args, _ := sq.Select(menuCols...).From(TableMenus).OrderBy("sort_order ASC, id ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allMenus []Menu
	for rows.Next() {
		var m Menu
		var isHdr int
		if err := rows.Scan(&m.ID, &m.Name, &m.Path, &m.Icon, &m.ParentID, &m.SortOrder, &isHdr, &m.PermissionCode, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.IsHeader = isHdr != 0
		allMenus = append(allMenus, m)
	}

	// 构建用户权限 code 集合
	permSet := make(map[string]bool)
	for _, c := range codes {
		permSet[c] = true
	}

	// 过滤：permission_code 为空（公开）或在用户权限列表中
	// admin 用户忽略 permission_code 过滤，可见所有菜单
	menuMap := make(map[uint]*Menu)
	for i := range allMenus {
		if !admin && allMenus[i].PermissionCode != "" && !permSet[allMenus[i].PermissionCode] {
			continue
		}
		menuMap[allMenus[i].ID] = &allMenus[i]
	}

	// 构建 parent->children 映射（仅保留过滤后的菜单）
	childrenMap := make(map[uint][]uint)
	for _, m := range allMenus {
		if _, keep := menuMap[m.ID]; !keep {
			continue
		}
		if m.ParentID != nil {
			if _, parentKeep := menuMap[*m.ParentID]; parentKeep {
				childrenMap[*m.ParentID] = append(childrenMap[*m.ParentID], m.ID)
			}
		}
	}

	var buildSubtree func(id uint) Menu
	buildSubtree = func(id uint) Menu {
		node := *menuMap[id]
		node.Children = nil
		for _, childID := range childrenMap[id] {
			if _, keep := menuMap[childID]; keep {
				node.Children = append(node.Children, buildSubtree(childID))
			}
		}
		if len(node.Children) == 0 {
			node.Children = nil
		}
		return node
	}

	roots := make([]Menu, 0)
	for _, m := range allMenus {
		if _, keep := menuMap[m.ID]; !keep {
			continue
		}
		if m.ParentID == nil {
			node := buildSubtree(m.ID)
			// 跳过无子菜单的 header
			if node.IsHeader && len(node.Children) == 0 {
				continue
			}
			roots = append(roots, node)
		} else if _, ok := menuMap[*m.ParentID]; !ok {
			node := buildSubtree(m.ID)
			if node.IsHeader && len(node.Children) == 0 {
				continue
			}
			roots = append(roots, node)
		}
	}
	if roots == nil {
		roots = []Menu{}
	}
	return roots, nil
}
