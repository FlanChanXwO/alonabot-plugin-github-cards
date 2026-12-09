package store

import (
	"context"
	"database/sql"
	"errors"
)

// AutoLinks 读取会话的自动卡片开关。该会话没有设置时沿用插件配置。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - fallback：插件配置中的自动卡片开关。
//
// 返回当前是否启用自动卡片；读取设置失败时返回错误。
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

// SetAutoLinks 更新会话的自动卡片开关，保留同一会话的默认仓库。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - enabled：该会话是否启用自动卡片。
//
// 保存设置失败时返回错误。
func (s *Store) SetAutoLinks(ctx context.Context, target Target, enabled bool) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO chat_settings(instance,session,auto) VALUES(?,?,?)
 ON CONFLICT(instance,session) DO UPDATE SET auto=excluded.auto`, target.Instance, target.Session, enabled)
	return err
}

// DefaultRepo 读取会话显式设置的默认仓库，不从订阅推断。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回仓库名及是否已设置；查询失败时返回错误。
func (s *Store) DefaultRepo(ctx context.Context, target Target) (repo string, ok bool, err error) {
	var stored sql.NullString
	err = s.db.QueryRowContext(ctx, "SELECT repo FROM chat_settings WHERE instance=? AND session=?", target.Instance, target.Session).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", false, err
	}
	return stored.String, stored.Valid, nil
}

// SetDefaultRepo 保存会话的默认仓库，不改变自动卡片开关。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - repo：规范化的 owner/repo 仓库名。
//
// 保存默认仓库失败时返回错误。
func (s *Store) SetDefaultRepo(ctx context.Context, target Target, repo string) error {
	_, err := s.db.ExecContext(ctx, upsertDefaultRepo, target.Instance, target.Session, repo)
	return err
}

// ReferenceRepo 为省略仓库名的 Issue 或 PR 编号确定归属。优先使用默认仓库，其次使用该会话唯一订阅的仓库。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回仓库名；无法确定时返回空串，查询失败时返回错误。
func (s *Store) ReferenceRepo(ctx context.Context, target Target) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(
   (SELECT repo FROM chat_settings WHERE instance=?1 AND session=?2),
   (SELECT MIN(repo) FROM subscriptions WHERE instance=?1 AND session=?2 HAVING COUNT(DISTINCT repo)=1),'')`, target.Instance, target.Session).Scan(&name)
	return name, err
}
