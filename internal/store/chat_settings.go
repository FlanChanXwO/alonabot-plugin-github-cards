package store

import (
	"context"
	"database/sql"
	"errors"
)

// AutoLinks 读取会话的自动卡片开关；没有记录或未单独设置时沿用插件配置。
func (s *Store) AutoLinks(ctx context.Context, target Target, fallback bool) (bool, error) {
	var enabled sql.NullBool
	err := s.db.QueryRowContext(ctx, "SELECT auto FROM chat_settings WHERE instance=? AND session=?", target.Instance, target.Session).Scan(&enabled)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if !enabled.Valid {
		return fallback, nil
	}
	return enabled.Bool, nil
}

// SetAutoLinks 仅更新自动卡片开关，保留同一会话的默认仓库。
func (s *Store) SetAutoLinks(ctx context.Context, target Target, enabled bool) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO chat_settings(instance,session,auto) VALUES(?,?,?)
 ON CONFLICT(instance,session) DO UPDATE SET auto=excluded.auto`, target.Instance, target.Session, enabled)
	return err
}

// DefaultRepo 读取会话显式设置的仓库；没有设置时 ok 为 false，不以订阅代替。
func (s *Store) DefaultRepo(ctx context.Context, target Target) (repo string, ok bool, err error) {
	var stored sql.NullString
	err = s.db.QueryRowContext(ctx, "SELECT repo FROM chat_settings WHERE instance=? AND session=?", target.Instance, target.Session).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", false, err
	}
	return stored.String, stored.Valid, nil
}

// SetDefaultRepo 独立设置默认仓库；创建订阅时同一写入在订阅事务中执行。
func (s *Store) SetDefaultRepo(ctx context.Context, target Target, repo string) error {
	return setDefaultRepo(ctx, s.db, target, repo)
}

type execDB interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func setDefaultRepo(ctx context.Context, db execDB, target Target, repo string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO chat_settings(instance,session,repo) VALUES(?,?,?)
 ON CONFLICT(instance,session) DO UPDATE SET repo=excluded.repo`, target.Instance, target.Session, repo)
	return err
}

// ReferenceRepo 为省略仓库的 Issue／PR 编号确定归属：先读默认仓库，再尝试唯一的订阅仓库，无法确定时返回空串。
func (s *Store) ReferenceRepo(ctx context.Context, target Target) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(
   (SELECT repo FROM chat_settings WHERE instance=?1 AND session=?2),
   (SELECT MIN(repo) FROM subscriptions WHERE instance=?1 AND session=?2 HAVING COUNT(DISTINCT repo)=1),'')`, target.Instance, target.Session).Scan(&name)
	return name, err
}
