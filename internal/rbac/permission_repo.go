package rbac

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// PermissionRepo 权限数据访问层。
type PermissionRepo struct {
	db *sql.DB
}

func NewPermissionRepo(db *sql.DB) *PermissionRepo {
	return &PermissionRepo{db: db}
}

var permCols = []string{"id", "code", "name", "description", "module", "is_system", "created_at"}

func scanPermission(row *sql.Row) (*Permission, error) {
	p := &Permission{}
	var isSys int
	err := row.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.Module, &isSys, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.IsSystem = isSys != 0
	return p, nil
}

// FindAll 获取所有权限。
func (r *PermissionRepo) FindAll() ([]Permission, error) {
	sqlStr, args, _ := sq.Select(permCols...).From("permissions").OrderBy("module ASC, id ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []Permission
	for rows.Next() {
		var p Permission
		var isSys int
		if err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.Module, &isSys, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.IsSystem = isSys != 0
		perms = append(perms, p)
	}
	if perms == nil {
		perms = []Permission{}
	}
	return perms, rows.Err()
}

// FindByCode 按 code 查找权限。
func (r *PermissionRepo) FindByCode(code string) (*Permission, error) {
	sqlStr, args, _ := sq.Select(permCols...).From("permissions").Where("code = ?", code).ToSql()
	return scanPermission(r.db.QueryRow(sqlStr, args...))
}

// ==================== 角色权限 ====================

// GetRolePermissionCodes 获取角色的所有模块级权限 code。
func (r *PermissionRepo) GetRolePermissionCodes(roleID uint) ([]string, error) {
	sqlStr, args, _ := sq.Select("permission_code").From("role_permissions").Where("role_id = ?", roleID).ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, rows.Err()
}

// SetRolePermissions 设置角色的模块级权限（全量替换）。
func (r *PermissionRepo) SetRolePermissions(roleID uint, codes []string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM role_permissions WHERE role_id = ?", roleID); err != nil {
		return err
	}
	for _, code := range codes {
		if _, err := tx.Exec("INSERT OR IGNORE INTO role_permissions (role_id, permission_code) VALUES (?, ?)", roleID, code); err != nil {
		return err
		}
	}

	// 如果授予了 collection:write，清理该角色的集合对象级权限（不再需要）
	for _, code := range codes {
		if code == "collection:write" {
			if _, err := tx.Exec("DELETE FROM object_permissions WHERE role_id = ? AND object_type = ?", roleID, "collection"); err != nil {
				return err
			}
			break
		}
	}

	return tx.Commit()
}

// GetUserPermissions 获取用户的所有模块级权限 code（去重，跨角色取并集）。
func (r *PermissionRepo) GetUserPermissions(userID uint) ([]string, error) {
	sqlStr := `SELECT DISTINCT rp.permission_code
		FROM role_permissions rp
		JOIN user_roles ur ON ur.role_id = rp.role_id
		WHERE ur.user_id = ?`
	rows, err := r.db.Query(sqlStr, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	if codes == nil {
		codes = []string{}
	}
	return codes, rows.Err()
}

// ==================== 对象级权限 ====================

// GetObjectPermissions 获取角色对某类资源的所有对象级权限。
func (r *PermissionRepo) GetObjectPermissions(roleID uint, objectType string) ([]ObjectPermission, error) {
	sqlStr, args, _ := sq.Select("id", "role_id", "object_type", "object_identifier", "action", "created_at").
		From("object_permissions").
		Where("role_id = ? AND object_type = ?", roleID, objectType).
		OrderBy("object_identifier ASC, action ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []ObjectPermission
	for rows.Next() {
		var op ObjectPermission
		if err := rows.Scan(&op.ID, &op.RoleID, &op.ObjectType, &op.ObjectIdentifier, &op.Action, &op.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, op)
	}
	if perms == nil {
		perms = []ObjectPermission{}
	}
	return perms, rows.Err()
}

// ObjectPermissionInput 设置对象级权限的输入。
type ObjectPermissionInput struct {
	ObjectIdentifier string `json:"object_identifier"`
	Action           string `json:"action"`
}

// SetObjectPermissions 设置角色对某类资源的对象级权限（全量替换）。
func (r *PermissionRepo) SetObjectPermissions(roleID uint, objectType string, perms []ObjectPermissionInput) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM object_permissions WHERE role_id = ? AND object_type = ?", roleID, objectType); err != nil {
		return err
	}
	for _, p := range perms {
		if _, err := tx.Exec(
			"INSERT OR IGNORE INTO object_permissions (role_id, object_type, object_identifier, action) VALUES (?, ?, ?, ?)",
			roleID, objectType, p.ObjectIdentifier, p.Action,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CheckObjectPermission 检查用户是否对某资源有某操作权限。
func (r *PermissionRepo) CheckObjectPermission(userID uint, objectType string, identifier string, action string) (bool, error) {
	sqlStr := `SELECT COUNT(*) FROM object_permissions op
		JOIN user_roles ur ON ur.role_id = op.role_id
		WHERE ur.user_id = ? AND op.object_type = ? AND op.object_identifier = ? AND op.action = ?`
	var count int
	err := r.db.QueryRow(sqlStr, userID, objectType, identifier, action).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetUserObjectPermissions 获取用户对某类资源的所有对象级权限（跨角色去重）。
func (r *PermissionRepo) GetUserObjectPermissions(userID uint, objectType string) ([]ObjectPermission, error) {
	sqlStr := `SELECT DISTINCT op.id, op.role_id, op.object_type, op.object_identifier, op.action, op.created_at
		FROM object_permissions op
		JOIN user_roles ur ON ur.role_id = op.role_id
		WHERE ur.user_id = ? AND op.object_type = ?
		ORDER BY op.object_identifier ASC, op.action ASC`
	rows, err := r.db.Query(sqlStr, userID, objectType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []ObjectPermission
	for rows.Next() {
		var op ObjectPermission
		if err := rows.Scan(&op.ID, &op.RoleID, &op.ObjectType, &op.ObjectIdentifier, &op.Action, &op.CreatedAt); err != nil {
			return nil, err
		}
		perms = append(perms, op)
	}
	if perms == nil {
		perms = []ObjectPermission{}
	}
	return perms, rows.Err()
}
