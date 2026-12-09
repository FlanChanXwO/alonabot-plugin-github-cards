// Package store 管理 GitHub Cards 的受管 SQLite 数据：会话设置、订阅、轮询游标及 Webhook 投递记录。
//
// [RegisterMigrations] 声明迁移；读写直接复用 SDK 在当前会话管理的 GORM 连接。
package store

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/gormdb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

// Store 封装持久化操作和 GORM 会话选项。数据库连接的生命周期仍由 SDK 管理。
type Store struct {
	session gorm.Session // 共享的只读选项；每次调用只替换上下文。
}

// defaultStore 保存读写受管数据库时复用的 GORM 会话选项。
var defaultStore = Store{session: gorm.Session{
	SkipDefaultTransaction: true,
	Logger:                 logger.Default.LogMode(logger.Silent),
}}

// Current 返回用于访问当前 SDK 会话数据库的存储对象。
func Current() *Store { return &defaultStore }

// database 获取当前 SDK 会话复用的 GORM 连接，并绑定调用上下文。
//
// 参数：
//   - ctx：SDK 启动或处理器上下文，决定要访问的数据库。
//
// 返回可执行查询的 GORM 会话；无法打开 SDK 托管连接时返回错误。
func (s *Store) database(ctx context.Context) (*gorm.DB, error) {
	db, err := gormdb.Open(ctx)
	if err != nil {
		return nil, err
	}
	session := s.session
	session.Context = ctx
	return db.Session(&session), nil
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
	db, err := s.database(ctx)
	if err != nil {
		return 0, err
	}
	var held int
	err = db.Raw(countHeldSessionsSQL, legacySessionPrefix+"%").Row().Scan(&held)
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
