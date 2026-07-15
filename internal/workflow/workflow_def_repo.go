package workflow

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// WorkflowDefRepo 流程定义数据访问层。
type WorkflowDefRepo struct {
	db *sql.DB
}

func NewWorkflowDefRepo(db *sql.DB) *WorkflowDefRepo {
	return &WorkflowDefRepo{db: db}
}

var workflowDefCols = []string{"id", "name", "slug", "description", "status", "definition", "published_definition", "version", "published_at", "created_at", "updated_at"}

func scanWorkflowDef(row *sql.Row) (*WorkflowDefinition, error) {
	d := &WorkflowDefinition{}
	err := row.Scan(&d.ID, &d.Name, &d.Slug, &d.Description, &d.Status, &d.Definition, &d.PublishedDefinition,
		&d.Version, &d.PublishedAt, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func scanWorkflowDefs(rows *sql.Rows) ([]WorkflowDefinition, error) {
	var list []WorkflowDefinition
	for rows.Next() {
		var d WorkflowDefinition
		err := rows.Scan(&d.ID, &d.Name, &d.Slug, &d.Description, &d.Status, &d.Definition, &d.PublishedDefinition,
			&d.Version, &d.PublishedAt, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	if list == nil {
		list = []WorkflowDefinition{}
	}
	return list, rows.Err()
}

func (r *WorkflowDefRepo) Create(d *WorkflowDefinition) error {
	sqlStr, args, err := sq.Insert(TableWorkflowDefinitions).
		Columns("name", "slug", "description", "status", "definition", "published_definition", "version", "created_at", "updated_at").
		Values(d.Name, d.Slug, d.Description, d.Status, d.Definition, d.PublishedDefinition, d.Version,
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
	d.ID = uint(id)
	return nil
}

func (r *WorkflowDefRepo) FindAll() ([]WorkflowDefinition, error) {
	sqlStr, args, _ := sq.Select(workflowDefCols...).From(TableWorkflowDefinitions).OrderBy("id DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorkflowDefs(rows)
}

func (r *WorkflowDefRepo) FindByID(id uint) (*WorkflowDefinition, error) {
	sqlStr, args, _ := sq.Select(workflowDefCols...).From(TableWorkflowDefinitions).Where("id = ?", id).ToSql()
	return scanWorkflowDef(r.db.QueryRow(sqlStr, args...))
}

func (r *WorkflowDefRepo) FindBySlug(slug string) (*WorkflowDefinition, error) {
	sqlStr, args, _ := sq.Select(workflowDefCols...).From(TableWorkflowDefinitions).Where("slug = ?", slug).ToSql()
	return scanWorkflowDef(r.db.QueryRow(sqlStr, args...))
}

func (r *WorkflowDefRepo) Update(d *WorkflowDefinition) error {
	sqlStr, args, _ := sq.Update(TableWorkflowDefinitions).
		Set("name", d.Name).
		Set("slug", d.Slug).
		Set("description", d.Description).
		Set("status", d.Status).
		Set("definition", d.Definition).
		Set("published_definition", d.PublishedDefinition).
		Set("version", d.Version).
		Set("published_at", d.PublishedAt).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", d.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowDefRepo) UpdateDefinition(id uint, definition string) error {
	sqlStr, args, _ := sq.Update(TableWorkflowDefinitions).
		Set("definition", definition).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowDefRepo) Publish(id uint, publishedDef string, version int) error {
	sqlStr, args, _ := sq.Update(TableWorkflowDefinitions).
		Set("status", "published").
		Set("published_definition", publishedDef).
		Set("version", version).
		Set("published_at", sq.Expr("datetime('now')")).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowDefRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableWorkflowDefinitions).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}
