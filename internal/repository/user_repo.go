package repository

import (
	"database/sql"

	"lite-baas/internal/database"
	"lite-baas/internal/models"

	sq "github.com/Masterminds/squirrel"
)

// UserRepo 用户数据访问层。
type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db}
}

var userCols = []string{"id", "username", "password_hash", "email", "display_name", "organization_id", "status", "created_at", "updated_at"}

func scanUser(row *sql.Row) (*models.User, error) {
	u := &models.User{}
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Email, &u.DisplayName, &u.OrganizationID, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepo) Create(u *models.User) error {
	sqlStr, args, err := sq.Insert(database.TableUsers).
		Columns("username", "password_hash", "email", "display_name", "organization_id", "status", "created_at", "updated_at").
		Values(u.Username, u.PasswordHash, u.Email, u.DisplayName, u.OrganizationID, u.Status,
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
	u.ID = uint(id)
	return nil
}

func (r *UserRepo) FindByID(id uint) (*models.User, error) {
	sqlStr, args, _ := sq.Select(userCols...).From(database.TableUsers).Where("id = ?", id).ToSql()
	return scanUser(r.db.QueryRow(sqlStr, args...))
}

func (r *UserRepo) FindByUsername(username string) (*models.User, error) {
	sqlStr, args, _ := sq.Select(userCols...).From(database.TableUsers).Where("username = ?", username).ToSql()
	return scanUser(r.db.QueryRow(sqlStr, args...))
}

func (r *UserRepo) FindAll(page, pageSize int) ([]models.User, int64, error) {
	var total int64
	if err := r.db.QueryRow("SELECT COUNT(*) FROM " + database.TableUsers).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	sqlStr, args, _ := sq.Select(userCols...).From(database.TableUsers).
		OrderBy("created_at DESC").Limit(uint64(pageSize)).Offset(uint64(offset)).ToSql()

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Email, &u.DisplayName, &u.OrganizationID, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		// 手动加载 Organization（可选）
		if u.OrganizationID != nil {
			org, err := r.loadOrg(*u.OrganizationID)
			if err == nil {
				u.Organization = org
			}
		}
		users = append(users, u)
	}
	if users == nil {
		users = []models.User{}
	}
	return users, total, rows.Err()
}

func (r *UserRepo) Update(u *models.User) error {
	sqlStr, args, _ := sq.Update(database.TableUsers).
		Set("username", u.Username).
		Set("password_hash", u.PasswordHash).
		Set("email", u.Email).
		Set("display_name", u.DisplayName).
		Set("organization_id", u.OrganizationID).
		Set("status", u.Status).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", u.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *UserRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(database.TableUsers).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *UserRepo) loadOrg(orgID uint) (*models.Organization, error) {
	sqlStr, args, _ := sq.Select("id", "name", "slug", "description", "created_at", "updated_at").
		From(database.TableOrganizations).Where("id = ?", orgID).ToSql()
	o := &models.Organization{}
	err := r.db.QueryRow(sqlStr, args...).Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return o, nil
}
