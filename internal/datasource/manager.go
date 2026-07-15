package datasource

import (
	"database/sql"
	"fmt"
	"sync"

	"lite-baas/pkg/dialect"
	appErr "lite-baas/pkg/errors"
)

// Client 一个已连接的数据源客户端（连接 + 方言）。
type Client struct {
	DB      *sql.DB
	Dialect dialect.Dialect
}

// Manager 维护外部数据源连接池；dsID==0 表示本地 SQLite 默认数据源。
type Manager struct {
	secret string
	local  *sql.DB
	pool   map[uint]*Client
	repo   *DataSourceRepo
	mu     sync.RWMutex
}

// NewManager 创建管理器；localDB 为本地 SQLite，secret 为密码加密密钥（JWT_SECRET）。
func NewManager(secret string, localDB *sql.DB) *Manager {
	return &Manager{
		secret: secret,
		local:  localDB,
		pool:   make(map[uint]*Client),
		repo:   NewDataSourceRepo(localDB, secret),
	}
}

// Repo 返回内置 repo（handler 复用）。
func (m *Manager) Repo() *DataSourceRepo { return m.repo }

// GetClient 按 dsID 取连接池 client。dsID==0 返回本地 SQLite。
func (m *Manager) GetClient(dsID uint) (*Client, error) {
	if dsID == 0 {
		return &Client{DB: m.local, Dialect: dialect.SQLiteDialect{}}, nil
	}
	m.mu.RLock()
	if c, ok := m.pool[dsID]; ok {
		m.mu.RUnlock()
		return c, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.pool[dsID]; ok {
		return c, nil
	}
	ds, err := m.repo.FindByID(dsID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, appErr.NotFound("数据源")
		}
		return nil, appErr.Internal("查询数据源失败")
	}
	c, err := m.open(ds)
	if err != nil {
		return nil, appErr.Internal(fmt.Sprintf("连接数据源 %s 失败: %v", ds.Name, err))
	}
	m.pool[dsID] = c
	return c, nil
}

func (m *Manager) open(ds *DataSource) (*Client, error) {
	driver, dsn, err := buildDSN(ds)
	if err != nil {
		return nil, err
	}
	d, err := dialect.For(ds.Driver)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if ds.Driver != "sqlite" {
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(2)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Client{DB: db, Dialect: d}, nil
}

// Test 临时连接测试，不进池。
func (m *Manager) Test(ds *DataSource) error {
	c, err := m.open(ds)
	if err != nil {
		return err
	}
	c.DB.Close()
	return nil
}

// Invalidate 删除/更新时关闭并移出池。
func (m *Manager) Invalidate(dsID uint) {
	if dsID == 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.pool[dsID]; ok {
		c.DB.Close()
		delete(m.pool, dsID)
	}
}

// Local 返回本地 SQLite client。
func (m *Manager) Local() *Client {
	return &Client{DB: m.local, Dialect: dialect.SQLiteDialect{}}
}

// CloseAll 关闭所有外部连接（本地 SQLite 不在此关闭）。
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, c := range m.pool {
		c.DB.Close()
		delete(m.pool, id)
	}
}