package workflow

import (
	"database/sql"
	"fmt"
	"strings"

	sq "github.com/Masterminds/squirrel"
)

// WorkflowInstanceRepo 流程实例数据访问层。
type WorkflowInstanceRepo struct {
	db *sql.DB
}

func NewWorkflowInstanceRepo(db *sql.DB) *WorkflowInstanceRepo {
	return &WorkflowInstanceRepo{db: db}
}

var workflowInstanceCols = []string{"id", "definition_id", "definition_version", "business_key", "business_data", "status", "current_node_id", "initiated_by", "source_collection", "created_at", "updated_at", "completed_at"}

func scanWorkflowInstance(row *sql.Row) (*WorkflowInstance, error) {
	i := &WorkflowInstance{}
	err := row.Scan(&i.ID, &i.DefinitionID, &i.DefinitionVersion, &i.BusinessKey, &i.BusinessData,
		&i.Status, &i.CurrentNodeID, &i.InitiatedBy, &i.SourceCollection, &i.CreatedAt, &i.UpdatedAt, &i.CompletedAt)
	if err != nil {
		return nil, err
	}
	return i, nil
}

func scanWorkflowInstances(rows *sql.Rows) ([]WorkflowInstance, error) {
	var list []WorkflowInstance
	for rows.Next() {
		var i WorkflowInstance
		err := rows.Scan(&i.ID, &i.DefinitionID, &i.DefinitionVersion, &i.BusinessKey, &i.BusinessData,
			&i.Status, &i.CurrentNodeID, &i.InitiatedBy, &i.SourceCollection, &i.CreatedAt, &i.UpdatedAt, &i.CompletedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, i)
	}
	if list == nil {
		list = []WorkflowInstance{}
	}
	return list, rows.Err()
}

func (r *WorkflowInstanceRepo) Create(i *WorkflowInstance) error {
	sqlStr, args, err := sq.Insert(TableWorkflowInstances).
		Columns("definition_id", "definition_version", "business_key", "business_data", "status", "current_node_id", "initiated_by", "source_collection", "created_at", "updated_at").
		Values(i.DefinitionID, i.DefinitionVersion, i.BusinessKey, i.BusinessData, i.Status, i.CurrentNodeID, i.InitiatedBy, i.SourceCollection,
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
	i.ID = uint(id)
	return nil
}

func (r *WorkflowInstanceRepo) FindByID(id uint) (*WorkflowInstance, error) {
	sqlStr, args, _ := sq.Select(workflowInstanceCols...).From(TableWorkflowInstances).Where("id = ?", id).ToSql()
	return scanWorkflowInstance(r.db.QueryRow(sqlStr, args...))
}

func (r *WorkflowInstanceRepo) FindAll(filter map[string]any) ([]WorkflowInstance, error) {
	b := sq.Select(workflowInstanceCols...).From(TableWorkflowInstances)
	if v, ok := filter["definition_id"]; ok {
		b = b.Where("definition_id = ?", v)
	}
	if v, ok := filter["status"]; ok {
		b = b.Where("status = ?", v)
	}
	if v, ok := filter["initiated_by"]; ok {
		b = b.Where("initiated_by = ?", v)
	}
	if v, ok := filter["source_collection"]; ok {
		b = b.Where("source_collection = ?", v)
	}
	if v, ok := filter["business_key"]; ok {
		b = b.Where("business_key = ?", v)
	}
	sqlStr, args, _ := b.OrderBy("id DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorkflowInstances(rows)
}

func (r *WorkflowInstanceRepo) UpdateStatus(id uint, status string, currentNodeID string) error {
	sqlStr, args, _ := sq.Update(TableWorkflowInstances).
		Set("status", status).
		Set("current_node_id", currentNodeID).
		Set("updated_at", sq.Expr("datetime('now')")).
		Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowInstanceRepo) Complete(id uint, status string) error {
	sqlStr, args, _ := sq.Update(TableWorkflowInstances).
		Set("status", status).
		Set("updated_at", sq.Expr("datetime('now')")).
		Set("completed_at", sq.Expr("datetime('now')")).
		Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowInstanceRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableWorkflowInstances).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

// UpdateCurrentNodeID 更新当前节点 ID（用于事务中）。
func (r *WorkflowInstanceRepo) UpdateCurrentNodeID(id uint, nodeID string, execer interface {
	Exec(string, ...any) (sql.Result, error)
}) error {
	q := fmt.Sprintf("UPDATE %s SET current_node_id = ?, updated_at = datetime('now') WHERE id = ?", TableWorkflowInstances)
	// 规范化空格：SQLite 忽略多余空格
	q = strings.Join(strings.Fields(q), " ")
	_, err := execer.Exec(q, nodeID, id)
	return err
}
