package repository

import (
	"database/sql"
	"time"

	"lite-baas/internal/database"
	"lite-baas/internal/models"

	sq "github.com/Masterminds/squirrel"
)

// PageRepo 页面数据访问层。
type PageRepo struct {
	db *sql.DB
}

func NewPageRepo(db *sql.DB) *PageRepo {
	return &PageRepo{db: db}
}

var pageCols = []string{"id", "name", "slug", "description", "status", "draft_dsl", "published_dsl", "published_at", "created_at", "updated_at"}

func scanPage(row *sql.Row) (*models.Page, error) {
	p := &models.Page{}
	err := row.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.DraftDSL, &p.PublishedDSL, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PageRepo) Create(p *models.Page) error {
	sqlStr, args, err := sq.Insert(database.TablePages).
		Columns("name", "slug", "description", "status", "draft_dsl", "published_dsl", "published_at", "created_at", "updated_at").
		Values(p.Name, p.Slug, p.Description, p.Status, p.DraftDSL, p.PublishedDSL, p.PublishedAt,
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
	p.ID = uint(id)
	return nil
}

func (r *PageRepo) FindAll() ([]models.Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(database.TablePages).OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.DraftDSL, &p.PublishedDSL, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	if pages == nil {
		pages = []models.Page{}
	}
	return pages, rows.Err()
}

func (r *PageRepo) FindByID(id uint) (*models.Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(database.TablePages).Where("id = ?", id).ToSql()
	return scanPage(r.db.QueryRow(sqlStr, args...))
}

func (r *PageRepo) FindBySlug(slug string) (*models.Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(database.TablePages).Where("slug = ?", slug).ToSql()
	return scanPage(r.db.QueryRow(sqlStr, args...))
}

func (r *PageRepo) Update(p *models.Page) error {
	sqlStr, args, _ := sq.Update(database.TablePages).
		Set("name", p.Name).
		Set("slug", p.Slug).
		Set("description", p.Description).
		Set("status", p.Status).
		Set("draft_dsl", p.DraftDSL).
		Set("published_dsl", p.PublishedDSL).
		Set("published_at", p.PublishedAt).
		Set("updated_at", time.Now().Format("2006-01-02 15:04:05")).
		Where("id = ?", p.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *PageRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(database.TablePages).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}
