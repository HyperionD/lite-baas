package repository

import (
	"database/sql"

	"lite-baas/internal/database"
	"lite-baas/internal/models"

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

func scanRole(row *sql.Row) (*models.Role, error) {
	r := &models.Role{}
	err := row.Scan(&r.ID, &r.Name, &r.Slug, &r.Description, &r.IsSystem, &r.OrganizationID, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *RoleRepo) Create(role *models.Role) error {
	sqlStr, args, err := sq.Insert(database.TableRoles).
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

func (r *RoleRepo) FindByID(id uint) (*models.Role, error) {
	sqlStr, args, _ := sq.Select(roleCols...).From(database.TableRoles).Where("id = ?", id).ToSql()
	role, err := scanRole(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	if role.OrganizationID != nil {
		role.Organization, _ = r.loadOrg(*role.OrganizationID)
	}
	return role, nil
}

func (r *RoleRepo) FindBySlug(slug string) (*models.Role, error) {
	sqlStr, args, _ := sq.Select(roleCols...).From(database.TableRoles).Where("slug = ?", slug).ToSql()
	return scanRole(r.db.QueryRow(sqlStr, args...))
}

func (r *RoleRepo) FindAll(orgID *uint) ([]models.Role, error) {
	builder := sq.Select(roleCols...).From(database.TableRoles).OrderBy("is_system DESC, created_at ASC")
	if orgID != nil {
		builder = builder.Where("organization_id = ? OR organization_id IS NULL", *orgID)
	}
	sqlStr, args, _ := builder.ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Slug, &role.Description, &role.IsSystem, &role.OrganizationID, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	if roles == nil {
		roles = []models.Role{}
	}
	return roles, rows.Err()
}

func (r *RoleRepo) Update(role *models.Role) error {
	sqlStr, args, _ := sq.Update(database.TableRoles).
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
	sqlStr, args, _ := sq.Delete(database.TableRoles).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *RoleRepo) loadOrg(orgID uint) (*models.Organization, error) {
	o := &models.Organization{}
	err := r.db.QueryRow(
		"SELECT id, name, slug, description, created_at, updated_at FROM "+database.TableOrganizations+" WHERE id = ?", orgID,
	).Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return o, nil
}
