package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"
)

// Subscription 按会话和规范化筛选条件区分；Since 是该订阅下次轮询包含的起始 Unix 秒。
type Subscription struct {
	Target
	subscription.Filter
	Since int64
}

// Subscribe 在一个事务中建立订阅并设置默认仓库。订阅已存在时不重置其轮询游标。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - filter：已规范化的仓库、分支和事件筛选条件。
//
// 成功时返回是否新增订阅；写入或提交失败时返回 false 和错误。
func (s *Store) Subscribe(ctx context.Context, target Target, filter subscription.Filter) (bool, error) {
	var changed int64
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO subscriptions(instance,session,repo,branch,events,since)
 VALUES(?,?,?,?,?,?) ON CONFLICT DO NOTHING`, target.Instance, target.Session, filter.Repo, filter.Branch, filter.Events, time.Now().Unix()+1)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, upsertDefaultRepo, target.Instance, target.Session, filter.Repo); err != nil {
			return err
		}
		changed, err = result.RowsAffected()
		return err
	})
	return err == nil && changed != 0, err
}

// Unsubscribe 删除指定会话中的订阅，不影响其他会话。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - filter：需精确匹配的订阅条件；传 nil 清除该会话全部订阅。
//
// 返回实际删除的记录数；删除或读取受影响行数失败时返回错误。
func (s *Store) Unsubscribe(ctx context.Context, target Target, filter *subscription.Filter) (int64, error) {
	conditions := "instance=? AND session=?"
	values := []any{target.Instance, target.Session}
	if filter != nil {
		conditions += " AND repo=? AND branch=? AND events=?"
		values = append(values, filter.Repo, filter.Branch, filter.Events)
	}
	res, err := s.db.ExecContext(ctx, "DELETE FROM subscriptions WHERE "+conditions, values...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ForChat 列出指定适配器实例和会话下的订阅。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回该会话的订阅列表；读取失败时返回错误。
func (s *Store) ForChat(ctx context.Context, target Target) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE instance=? AND session=?", target.Instance, target.Session)
}

// ForRepository 列出仓库的 Webhook 订阅，包含暂时无法投递的旧会话，以便为其保存待发消息。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - repo：规范化的 owner/repo 仓库名。
//
// 返回该仓库的订阅列表；读取失败时返回错误。
func (s *Store) ForRepository(ctx context.Context, repo string) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE repo=?", repo)
}

// ForPolling 列出允许轮询的订阅。跳过无法确认目标的旧会话，同一仓库的结果相邻，便于合并查询。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//
// 返回按仓库分组排列的订阅列表；读取失败时返回错误。
func (s *Store) ForPolling(ctx context.Context) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE session NOT LIKE ?", legacySessionPrefix+"%")
}

// subscriptions 按指定条件读取订阅，并按仓库、分支、事件和目标会话排序。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - where：本包提供的固定 WHERE 子句，不接受用户输入。
//   - args：与子句占位符顺序一致的绑定值。
//
// 返回匹配的订阅；读取或关闭查询结果失败时返回错误。
func (s *Store) subscriptions(ctx context.Context, where string, args ...any) (out []Subscription, err error) {
	rows, err := s.db.QueryContext(ctx, "SELECT instance,session,repo,branch,events,since FROM subscriptions"+where+
		" ORDER BY repo,branch,events,instance,session", args...)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var sub Subscription
		if err := rows.Scan(&sub.Instance, &sub.Session, &sub.Repo, &sub.Branch, &sub.Events, &sub.Since); err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

// Advance 仅当数据库中的游标仍等于本次轮询读到的值时更新它。调用方应在该订阅查询和投递均成功后调用。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - sub：本次轮询开始时取得的订阅及其旧游标。
//   - cutoff：本次轮询的截止时间，按 Unix 秒存储。
//
// 游标已变化时不写入，返回 nil；更新失败时返回数据库错误。
func (s *Store) Advance(ctx context.Context, sub Subscription, cutoff int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE subscriptions SET since=?
  WHERE instance=? AND session=? AND repo=? AND branch=? AND events=? AND since=?`,
		cutoff, sub.Instance, sub.Session, sub.Repo, sub.Branch, sub.Events, sub.Since)
	return err
}

// RecordMode 记录当前通知模式。从 Webhook 切回轮询时，重置可投递订阅的游标，避免回放此前的事件。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - webhook：true 表示 Webhook 推送，false 表示定时轮询。
//
// 模式与游标在同一事务中更新；写入或提交失败时返回错误。
func (s *Store) RecordMode(ctx context.Context, webhook bool) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if !webhook {
			if _, err := tx.ExecContext(ctx, `UPDATE subscriptions SET since=?
   WHERE session NOT LIKE ? AND EXISTS(SELECT 1 FROM notification_mode WHERE webhook=1)`, time.Now().Unix()+1, legacySessionPrefix+"%"); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO notification_mode(id,webhook) VALUES(1,?)
  ON CONFLICT(id) DO UPDATE SET webhook=excluded.webhook`, webhook)
		return err
	})
}
