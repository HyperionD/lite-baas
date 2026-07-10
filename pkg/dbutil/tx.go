package dbutil

import (
	"database/sql"
	"fmt"
)

// TxFunc 在事务中执行的函数类型。返回 error 则自动回滚。
type TxFunc func(tx *sql.Tx) error

// WithTx 在数据库事务中执行 fn。自动 commit（成功）或 rollback（失败/panic）。
func WithTx(db *sql.DB, fn TxFunc) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("dbutil.WithTx: begin failed: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // 重新抛出
		}
	}()

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("dbutil.WithTx: commit failed: %w", err)
	}

	return nil
}
