// Package store 管理 GitHub Cards 的受管 SQLite 数据：会话设置、订阅、轮询游标及 Webhook 投递记录。
//
// [RegisterMigrations] 声明建表与旧地址迁移，启动后通过 [Open] 取得当前实例的 [Store]。
package store

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
	"github.com/libtnb/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// Store 访问当前插件实例的持久状态。数据库连接由 Core 托管，不在插件内关闭。
type Store struct {
	db *gorm.DB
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
	orm, err := gorm.Open(sqlite.New(sqlite.Config{Conn: db}), &gorm.Config{
		SkipDefaultTransaction: true,                                  // 多步写入在调用处显式开启事务。
		DisableAutomaticPing:   true,                                  // SDK 打开时已检查连接。
		Logger:                 logger.Default.LogMode(logger.Silent), // 错误交由调用方记录。
	})
	if err != nil {
		return nil, fmt.Errorf("initialize GitHub Cards storage: %w", err)
	}
	return &Store{db: orm}, nil
}

// Target 保留数据库主键中的适配器实例与会话地址；不同实例不共享会话状态。
type Target struct {
	Instance string `gorm:"column:instance;primaryKey"`
	Session  string `gorm:"column:session;primaryKey"`
}

//go:embed sql/count_held_sessions.sql
var countHeldSessionsSQL string

// HeldSessionCount 统计因旧地址类型无法确认而暂停通知的会话数。按实例和会话地址去重，同一会话跨表只计一次。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//
// 返回待核对的会话数；查询失败时返回错误。
func (s *Store) HeldSessionCount(ctx context.Context) (int, error) {
	var held int
	err := s.db.WithContext(ctx).Raw(countHeldSessionsSQL, legacySessionPrefix+"%").Row().Scan(&held)
	if err != nil {
		return 0, fmt.Errorf("count unresolved GitHub Cards sessions: %w", err)
	}
	return held, nil
}

// conditions 生成匹配当前会话的精确条件，包括空字符串。
//
// 返回实例和会话地址的等值条件。
func (t Target) conditions() map[string]any {
	return map[string]any{colInstance: t.Instance, colSession: t.Session}
}

// activeSessions 排除因无法识别旧地址而暂停投递的会话。
//
// 返回适用于订阅和待发队列的筛选条件。
func activeSessions() clause.Expression {
	return clause.Not(clause.Like{Column: colSession, Value: legacySessionPrefix + "%"})
}
