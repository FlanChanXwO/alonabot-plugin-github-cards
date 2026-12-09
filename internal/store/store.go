// Package store 管理 GitHub Cards 的受管 SQLite 数据：会话设置、订阅、轮询游标及 Webhook 投递记录。
//
// [RegisterMigrations] 声明建表与旧地址迁移，启动后通过 [Open] 取得当前实例的 [Store]。
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// Store 访问当前插件实例的持久状态。数据库连接由 Core 托管，不在插件内关闭。
type Store struct {
	db *sql.DB
}

// Open 取得当前插件实例已完成迁移的受管 SQLite 连接。连接的生命周期由 Core 管理。
//
// 参数：
//   - ctx：SDK 提供的插件上下文，用于定位当前实例的数据库。
//
// 返回访问该数据库的 Store；无法取得受管连接时返回错误。
func Open(ctx context.Context) (*Store, error) {
	db, err := sqlitedb.Open(ctx)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Target 保留数据库主键中的适配器实例与会话地址；不同实例不共享会话状态。
type Target struct {
	Instance, Session string
}

// HeldSessionCount 统计因旧地址类型无法确认而暂停通知的会话数。按实例和会话地址去重，同一会话跨表只计一次。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//
// 返回待核对的会话数；查询失败时返回错误。
func (s *Store) HeldSessionCount(ctx context.Context) (int, error) {
	var held int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ("+storedSessionKeys+") WHERE session LIKE ?", legacySessionPrefix+"%").Scan(&held)
	if err != nil {
		return 0, fmt.Errorf("count unresolved GitHub Cards sessions: %w", err)
	}
	return held, nil
}

// transaction 在一个事务中执行写入。回调成功后提交；回调失败或 panic 时仍尝试回滚。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - run：使用传入事务执行写入的回调；返回错误将阻止提交。
//
// 返回开启事务、执行回调或提交的错误；遇到额外的回滚错误时一并返回。
func (s *Store) transaction(ctx context.Context, run func(*sql.Tx) error) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// 提交后回滚只返回 ErrTxDone；其他清理错误与业务错误一起返回。
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}
