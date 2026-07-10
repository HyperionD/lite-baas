package repository

import (
	"database/sql"

	"lite-baas/internal/database"
	"lite-baas/internal/models"
	"lite-baas/pkg/dbutil"

	sq "github.com/Masterminds/squirrel"
)

// OrgRepo 组织机构数据访问层。
type OrgRepo struct {
	db *sql.DB
}

func NewOrgRepo(db *sql.DB) *OrgRepo {
	return &OrgRepo{db: db}
}

var orgCols = []string{"id", "name", "slug", "description", "created_at", "updated_at"}

func scanOrg(row *sql.Row) (*models.Organization, error) {
	o := &models.Organization{}
	err := row.Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (r *OrgRepo) Create(o *models.Organization) error {
	sqlStr, args, err := sq.Insert(database.TableOrganizations).
		Columns("name", "slug", "description", "created_at", "updated_at").
		Values(o.Name, o.Slug, o.Description, sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).ToSql()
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
	o.ID = uint(id)
	return nil
}

func (r *OrgRepo) FindByID(id uint) (*models.Organization, error) {
	sqlStr, args, _ := sq.Select(orgCols...).From(database.TableOrganizations).Where("id = ?", id).ToSql()
	return scanOrg(r.db.QueryRow(sqlStr, args...))
}

func (r *OrgRepo) FindBySlug(slug string) (*models.Organization, error) {
	sqlStr, args, _ := sq.Select(orgCols...).From(database.TableOrganizations).Where("slug = ?", slug).ToSql()
	return scanOrg(r.db.QueryRow(sqlStr, args...))
}

func (r *OrgRepo) FindAll() ([]models.Organization, error) {
	sqlStr, args, _ := sq.Select(orgCols...).From(database.TableOrganizations).OrderBy("created_at ASC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orgs []models.Organization
	for rows.Next() {
		var o models.Organization
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.Description, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orgs = append(orgs, o)
	}
	if orgs == nil {
		orgs = []models.Organization{}
	}
	return orgs, rows.Err()
}

func (r *OrgRepo) Update(o *models.Organization) error {
	sqlStr, args, _ := sq.Update(database.TableOrganizations).
		Set("name", o.Name).
		Set("slug", o.Slug).
		Set("description", o.Description).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", o.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *OrgRepo) Delete(id uint) error {
	return dbutil.WithTx(r.db, func(tx *sql.Tx) error {
		// 将该组织下的用户组织设置为 NULL
		if _, err := tx.Exec("UPDATE "+database.TableUsers+" SET organization_id = NULL, updated_at = datetime('now') WHERE organization_id = ?", id); err != nil {
			return err
		}
		sqlStr, args, _ := sq.Delete(database.TableOrganizations).Where("id = ?", id).ToSql()
		_, err := tx.Exec(sqlStr, args...)
		return err
	})
}
