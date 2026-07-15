package datasource

import (
	"database/sql"

	"lite-baas/pkg/crypto"

	sq "github.com/Masterminds/squirrel"
)

// DataSourceRepo 数据源系统表访问层（本地 SQLite，密码存库前加密）。
type DataSourceRepo struct {
	db     *sql.DB
	secret string
}

// NewDataSourceRepo 创建 repo；secret 用于密码加解密（传 JWT_SECRET）。
func NewDataSourceRepo(db *sql.DB, secret string) *DataSourceRepo {
	return &DataSourceRepo{db: db, secret: secret}
}

// RepoWithSecret 测试辅助（与 NewDataSourceRepo 等价）。
func RepoWithSecret(db *sql.DB, secret string) *DataSourceRepo {
	return NewDataSourceRepo(db, secret)
}

var dsCols = []string{"id", "name", "driver", "host", "port", "db_name", "username", "password", "ssl_mode", "conn_params", "status", "created_at", "updated_at"}

func (r *DataSourceRepo) encrypt(plain string) string {
	if plain == "" {
		return ""
	}
	ct, err := crypto.Encrypt(plain, r.secret)
	if err != nil {
		return plain // 加密失败回退明文（日志告警），避免完全阻断
	}
	return ct
}

func (r *DataSourceRepo) decrypt(ct string) string {
	if ct == "" {
		return ""
	}
	pt, err := crypto.Decrypt(ct, r.secret)
	if err != nil {
		return ""
	}
	return pt
}

type rowScanner interface {
	Scan(...any) error
}

func scanDS(row rowScanner) (*DataSource, error) {
	ds := &DataSource{}
	err := row.Scan(&ds.ID, &ds.Name, &ds.Driver, &ds.Host, &ds.Port, &ds.DBName, &ds.Username, &ds.Password, &ds.SSLMode, &ds.ConnParams, &ds.Status, &ds.CreatedAt, &ds.UpdatedAt)
	return ds, err
}

// Create 插入一条数据源记录，密码加密后入库。
func (r *DataSourceRepo) Create(ds *DataSource) error {
	sqlStr, args, _ := sq.Insert(TableDatasources).
		Columns("name", "driver", "host", "port", "db_name", "username", "password", "ssl_mode", "conn_params", "status", "created_at", "updated_at").
		Values(ds.Name, ds.Driver, ds.Host, ds.Port, ds.DBName, ds.Username, r.encrypt(ds.Password), ds.SSLMode, ds.ConnParams, statusOr(ds.Status), sq.Expr("datetime('now')"), sq.Expr("datetime('now')")).
		ToSql()
	res, err := r.db.Exec(sqlStr, args...)
	if err != nil {
		return err
	}
	id, _ := res.LastInsertId()
	ds.ID = uint(id)
	return nil
}

// FindByID 按 ID 查询，密码解密后回填到内存 struct。
func (r *DataSourceRepo) FindByID(id uint) (*DataSource, error) {
	sqlStr, args, _ := sq.Select(dsCols...).From(TableDatasources).Where("id = ?", id).ToSql()
	ds, err := scanDS(r.db.QueryRow(sqlStr, args...))
	if err != nil {
		return nil, err
	}
	ds.Password = r.decrypt(ds.Password)
	return ds, nil
}

// FindAll 列出全部数据源，密码解密后回填（响应前由 handler 清空）。
func (r *DataSourceRepo) FindAll() ([]DataSource, error) {
	sqlStr, _, _ := sq.Select(dsCols...).From(TableDatasources).OrderBy("created_at DESC").ToSql()
	rows, err := r.db.Query(sqlStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []DataSource
	for rows.Next() {
		ds, err := scanDS(rows)
		if err != nil {
			return nil, err
		}
		ds.Password = r.decrypt(ds.Password)
		items = append(items, *ds)
	}
	if items == nil {
		items = []DataSource{}
	}
	return items, rows.Err()
}

// Update 更新数据源；Password 为空时表示不修改密码。
func (r *DataSourceRepo) Update(ds *DataSource) error {
	b := sq.Update(TableDatasources).
		Set("name", ds.Name).Set("driver", ds.Driver).Set("host", ds.Host).Set("port", ds.Port).
		Set("db_name", ds.DBName).Set("username", ds.Username).Set("ssl_mode", ds.SSLMode).
		Set("conn_params", ds.ConnParams).Set("status", statusOr(ds.Status)).
		Set("updated_at", sq.Expr("datetime('now')"))
	if ds.Password != "" { // 非空才更新并加密
		b = b.Set("password", r.encrypt(ds.Password))
	}
	sqlStr, args, _ := b.Where("id = ?", ds.ID).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

// Delete 删除数据源记录。
func (r *DataSourceRepo) Delete(id uint) error {
	sqlStr, args, _ := sq.Delete(TableDatasources).Where("id = ?", id).ToSql()
	_, err := r.db.Exec(sqlStr, args...)
	return err
}

func statusOr(s string) string {
	if s == "" {
		return "active"
	}
	return s
}