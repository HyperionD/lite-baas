package baas

import (
	"database/sql"
	"time"

	"github.com/Masterminds/squirrel"
)

// Announcement 系统公告模型。
type Announcement struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"` // draft | published
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateAnnouncementReq 创建公告请求。
type CreateAnnouncementReq struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

// UpdateAnnouncementReq 更新公告请求。
type UpdateAnnouncementReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Status  string `json:"status"`
}

// AnnouncementRepo 公告数据访问。
type AnnouncementRepo struct {
	db *sql.DB
}

func NewAnnouncementRepo(db *sql.DB) *AnnouncementRepo {
	return &AnnouncementRepo{db: db}
}

// List 分页查询公告列表。
func (r *AnnouncementRepo) List(page, pageSize int) ([]Announcement, int, error) {
	countSql, args, _ := squirrel.Select("COUNT(*)").From("announcements").ToSql()
	var total int
	if err := r.db.QueryRow(countSql, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		OrderBy("created_at DESC").
		Limit(uint64(pageSize)).
		Offset(uint64(offset)).
		ToSql()

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []Announcement
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}
	return items, total, nil
}

// Create 创建公告。
func (r *AnnouncementRepo) Create(req CreateAnnouncementReq) (*Announcement, error) {
	status := req.Status
	if status == "" {
		status = "draft"
	}
	sqlStr, args, _ := squirrel.Insert("announcements").
		Columns("title", "content", "status").
		Values(req.Title, req.Content, status).
		ToSql()

	res, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()

	return r.GetByID(id)
}

// Update 更新公告。只更新非零字段。
func (r *AnnouncementRepo) Update(id int64, req UpdateAnnouncementReq) error {
	b := squirrel.Update("announcements").Where(squirrel.Eq{"id": id})
	if req.Title != "" {
		b = b.Set("title", req.Title)
	}
	if req.Status != "" {
		b = b.Set("status", req.Status)
	}
	b = b.Set("content", req.Content).Set("updated_at", squirrel.Expr("datetime('now')"))

	sqlStr, args, err := b.ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(sqlStr, args...)
	return err
}

// Delete 删除公告。
func (r *AnnouncementRepo) Delete(id int64) error {
	sqlStr, args, _ := squirrel.Delete("announcements").Where(squirrel.Eq{"id": id}).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

// GetByID 根据 ID 获取公告。
func (r *AnnouncementRepo) GetByID(id int64) (*Announcement, error) {
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		Where(squirrel.Eq{"id": id}).
		ToSql()

	var a Announcement
	err := r.db.QueryRow(sqlStr, args...).Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// GetLatest 获取最新发布的 N 条公告。
func (r *AnnouncementRepo) GetLatest(limit int) ([]Announcement, error) {
	sqlStr, args, _ := squirrel.Select("id, title, content, status, created_at, updated_at").
		From("announcements").
		Where(squirrel.Eq{"status": "published"}).
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		ToSql()

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Announcement
	for rows.Next() {
		var a Announcement
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, nil
}
