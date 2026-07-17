package rbac

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// UserRoleRepo 用户-角色关联数据访问层。
type UserRoleRepo struct {
	db *sql.DB
}

func NewUserRoleRepo(db *sql.DB) *UserRoleRepo {
	return &UserRoleRepo{db: db}
}

// GetUserRoleIDs 获取用户的所有角色 ID。
func (r *UserRoleRepo) GetUserRoleIDs(userID uint) ([]uint, error) {
	sqlStr, args, _ := sq.Select("role_id").From("user_roles").Where("user_id = ?", userID).ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uint
	for rows.Next() {
		var id uint
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if ids == nil {
		ids = []uint{}
	}
	return ids, rows.Err()
}

// SetUserRoles 设置用户的角色（全量替换）。
func (r *UserRoleRepo) SetUserRoles(userID uint, roleIDs []uint) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM user_roles WHERE user_id = ?", userID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, err := tx.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, rid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GetUserRolesWithDetails 获取用户的角色详情。
func (r *UserRoleRepo) GetUserRolesWithDetails(userID uint) ([]Role, error) {
	sqlStr := `SELECT r.id, r.name, r.slug, r.description, r.is_system, r.organization_id, r.created_at, r.updated_at
		FROM roles r JOIN user_roles ur ON ur.role_id = r.id WHERE ur.user_id = ?`
	rows, err := r.db.Query(sqlStr, userID)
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
