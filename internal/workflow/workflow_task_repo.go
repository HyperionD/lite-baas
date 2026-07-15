package workflow

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
)

// WorkflowTaskRepo 流程任务数据访问层。
type WorkflowTaskRepo struct {
	db *sql.DB
}

func NewWorkflowTaskRepo(db *sql.DB) *WorkflowTaskRepo {
	return &WorkflowTaskRepo{db: db}
}

var workflowTaskCols = []string{"id", "instance_id", "definition_id", "node_id", "node_name", "assignee_type", "assignee_id", "status", "comment", "form_data", "created_at", "completed_at"}

func scanWorkflowTask(row *sql.Row) (*WorkflowTask, error) {
	t := &WorkflowTask{}
	err := row.Scan(&t.ID, &t.InstanceID, &t.DefinitionID, &t.NodeID, &t.NodeName, &t.AssigneeType, &t.AssigneeID,
		&t.Status, &t.Comment, &t.FormData, &t.CreatedAt, &t.CompletedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func scanWorkflowTasks(rows *sql.Rows) ([]WorkflowTask, error) {
	var list []WorkflowTask
	for rows.Next() {
		var t WorkflowTask
		err := rows.Scan(&t.ID, &t.InstanceID, &t.DefinitionID, &t.NodeID, &t.NodeName, &t.AssigneeType, &t.AssigneeID,
			&t.Status, &t.Comment, &t.FormData, &t.CreatedAt, &t.CompletedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	if list == nil {
		list = []WorkflowTask{}
	}
	return list, rows.Err()
}

func (r *WorkflowTaskRepo) Create(t *WorkflowTask) error {
	sqlStr, args, err := sq.Insert(TableWorkflowTasks).
		Columns("instance_id", "definition_id", "node_id", "node_name", "assignee_type", "assignee_id", "status", "comment", "form_data", "created_at").
		Values(t.InstanceID, t.DefinitionID, t.NodeID, t.NodeName, t.AssigneeType, t.AssigneeID, t.Status, t.Comment, t.FormData,
			sq.Expr("datetime('now')")).ToSql()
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
	t.ID = uint(id)
	return nil
}

func (r *WorkflowTaskRepo) FindByID(id uint) (*WorkflowTask, error) {
	sqlStr, args, _ := sq.Select(workflowTaskCols...).From(TableWorkflowTasks).Where("id = ?", id).ToSql()
	return scanWorkflowTask(r.db.QueryRow(sqlStr, args...))
}

func (r *WorkflowTaskRepo) FindByInstanceID(instanceID uint) ([]WorkflowTask, error) {
	sqlStr, args, _ := sq.Select(workflowTaskCols...).From(TableWorkflowTasks).
		Where("instance_id = ?", instanceID).OrderBy("created_at").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorkflowTasks(rows)
}

func (r *WorkflowTaskRepo) FindPendingByAssignee(assigneeType string, assigneeID uint) ([]WorkflowTask, error) {
	sqlStr, args, _ := sq.Select(workflowTaskCols...).From(TableWorkflowTasks).
		Where("assignee_type = ? AND assignee_id = ? AND status = 'pending'", assigneeType, assigneeID).
		OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorkflowTasks(rows)
}

func (r *WorkflowTaskRepo) FindPendingByNode(instanceID uint, nodeID string) ([]WorkflowTask, error) {
	sqlStr, args, _ := sq.Select(workflowTaskCols...).From(TableWorkflowTasks).
		Where("instance_id = ? AND node_id = ? AND status = 'pending'", instanceID, nodeID).OrderBy("created_at").ToSql()
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanWorkflowTasks(rows)
}

func (r *WorkflowTaskRepo) Complete(id uint, status string, comment string, formData string) error {
	sqlStr, args, _ := sq.Update(TableWorkflowTasks).
		Set("status", status).
		Set("comment", comment).
		Set("form_data", formData).
		Set("completed_at", sq.Expr("datetime('now')")).
		Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowTaskRepo) CancelPendingByNode(instanceID uint, nodeID string) error {
	sqlStr, args, _ := sq.Update(TableWorkflowTasks).
		Set("status", "cancelled").
		Set("completed_at", sq.Expr("datetime('now')")).
		Where("instance_id = ? AND node_id = ? AND status = 'pending'", instanceID, nodeID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func (r *WorkflowTaskRepo) CancelPendingByInstance(instanceID uint) error {
	sqlStr, args, _ := sq.Update(TableWorkflowTasks).
		Set("status", "rejected").
		Set("completed_at", sq.Expr("datetime('now')")).
		Where("instance_id = ? AND status = 'pending'", instanceID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}
