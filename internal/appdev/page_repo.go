package appdev

import (
	"database/sql"
	"time"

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

func scanPage(row *sql.Row) (*Page, error) {
	p := &Page{}
	err := row.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.DraftDSL, &p.PublishedDSL, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PageRepo) Create(p *Page) error {
	sqlStr, args, err := sq.Insert(TablePages).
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

func (r *PageRepo) FindAll() ([]Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(TablePages).OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pages []Page
	for rows.Next() {
		var p Page
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.Status, &p.DraftDSL, &p.PublishedDSL, &p.PublishedAt, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		pages = append(pages, p)
	}
	if pages == nil {
		pages = []Page{}
	}
	return pages, rows.Err()
}

func (r *PageRepo) FindByID(id uint) (*Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(TablePages).Where("id = ?", id).ToSql()
	return scanPage(r.db.QueryRow(sqlStr, args...))
}

func (r *PageRepo) FindBySlug(slug string) (*Page, error) {
	sqlStr, args, _ := sq.Select(pageCols...).From(TablePages).Where("slug = ?", slug).ToSql()
	return scanPage(r.db.QueryRow(sqlStr, args...))
}

func (r *PageRepo) Update(p *Page) error {
	sqlStr, args, _ := sq.Update(TablePages).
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
	sqlStr, args, _ := sq.Delete(TablePages).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}
