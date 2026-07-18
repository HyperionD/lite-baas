package rbac

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// RoleRepo 角色数据访问层。
type RoleRepo struct {
	db *sql.DB
}

func NewRoleRepo(db *sql.DB) *RoleRepo {
	return &RoleRepo{db: db}
}

var roleCols = []string{"id", "name", "slug", "description", "is_system", "organization_id", "created_at", "updated_at"}

func scanRole(row *sql.Row) (*Role, error) {
	r := &Role{}
	err := row.Scan(&r.ID, &r.Name, &r.Slug, &r.Description, &r.IsSystem, &r.OrganizationID, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (r *RoleRepo) Create(role *Role) error {
	sqlStr, args, err := sq.Insert(TableRoles).
		Columns("name", "slug", "description", "is_system", "organization_id", "created_at", "updated_at").
		Values(role.Name, role.Slug, role.Description, boolToInt(role.IsSystem), role.OrganizationID,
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
	role.ID = uint(id)
	return nil
}

func (r *RoleRepo) FindByID(id uint) (*Role, error) {
	sqlStr, args, _ := sq.Select(roleCols...).From(TableRoles).Where("id = ?", id).ToSql()
	role, err := scanRole(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	if role.OrganizationID != nil {
		role.Organization, _ = r.loadOrg(*role.OrganizationID)
	}
	return role, nil
}

func (r *RoleRepo) FindBySlug(slug string) (*Role, error) {
	sqlStr, args, _ := sq.Select(roleCols...).From(TableRoles).Where("slug = ?", slug).ToSql()
	return scanRole(r.db.QueryRow(sqlStr, args...))
}

func (r *RoleRepo) FindAll(orgID *uint) ([]Role, error) {
	builder := sq.Select(roleCols...).From(TableRoles).OrderBy("is_system DESC, created_at ASC")
	if orgID != nil {
		builder = builder.Where("organization_id = ? OR organization_id IS NULL", *orgID)
	}
	sqlStr, args, _ := builder.ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, rows.Err()
}

func (r *RoleRepo) Update(role *Role) error {
	sqlStr, args, _ := sq.Update(TableRoles).
		Set("name", role.Name).
		Set("slug", role.Slug).
		Set("description", role.Description).
		Set("is_system", boolToInt(role.IsSystem)).
		Set("organization_id", role.OrganizationID).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", role.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *RoleRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableRoles).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

// ExistsByIDs 检查指定 ID 的角色是否全部存在。
func (r *RoleRepo) ExistsByIDs(ids []uint) (bool, error) {
	if len(ids) == 0 {
		return true, nil
	}
	// 构建占位符
	query := "SELECT COUNT(*) FROM " + TableRoles + " WHERE id IN ("
	args := make([]any, len(ids))
	for i, id := range ids {
		if i > 0 {
			query += ","
		}
		query += "?"
		args[i] = id
	}
	query += ")"
	var count int
	if err := r.db.QueryRow(query, args...).Scan(&count); err != nil {
		return false, err
	}
	return count == len(ids), nil
}

func (r *RoleRepo) loadOrg(orgID uint) (*Organization, error) {
	o := &Organization{}
	err := r.db.QueryRow(
		"SELECT id, name, slug, description, created_at, updated_at FROM "+TableOrganizations+" WHERE id = ?", orgID,
	).Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return o, nil
}

// FindAllRoles 获取所有角色（不分组织，用于分配时下拉选择）。
func (r *RoleRepo) FindAllRoles() ([]Role, error) {
	rows, err := r.db.Query("SELECT id, name, slug, description, is_system, organization_id, created_at, updated_at FROM " + TableRoles + " ORDER BY is_system DESC, name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, rows.Err()
}
