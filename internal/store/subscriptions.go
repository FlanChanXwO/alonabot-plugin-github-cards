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

// Subscribe 同时设置默认仓库并记录新订阅；返回 false 表示同一条订阅已存在，其游标保持不变。
func (s *Store) Subscribe(ctx context.Context, target Target, filter subscription.Filter) (bool, error) {
	var changed int64
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO subscriptions(instance,session,repo,branch,events,since)
 VALUES(?,?,?,?,?,?) ON CONFLICT DO NOTHING`, target.Instance, target.Session, filter.Repo, filter.Branch, filter.Events, time.Now().Unix()+1)
		if err != nil {
			return err
		}
		if err := setDefaultRepo(ctx, tx, target, filter.Repo); err != nil {
			return err
		}
		changed, err = result.RowsAffected()
		return err
	})
	return err == nil && changed != 0, err
}

// Unsubscribe 删除会话内精确匹配的订阅并返回条数；filter 为 nil 时清除该会话的全部订阅。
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

// ForChat 列出指定实例与会话下的订阅。
func (s *Store) ForChat(ctx context.Context, target Target) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE instance=? AND session=?", target.Instance, target.Session)
}

// ForRepository 返回 Webhook 入队所需的订阅，包含暂不允许发送的旧地址。
func (s *Store) ForRepository(ctx context.Context, repo string) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE repo=?", repo)
}

// ForPolling 排除无法确认的旧地址，避免误发或推进其游标；同一仓库的结果相邻。
func (s *Store) ForPolling(ctx context.Context) ([]Subscription, error) {
	return s.subscriptions(ctx, " WHERE session NOT LIKE ?", legacySessionPrefix+"%")
}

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

// Advance 仅在数据库里的游标仍等于轮询时的值时推进；调用方只在这一订阅的查询和投递均成功后调用。
func (s *Store) Advance(ctx context.Context, sub Subscription, cutoff int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE subscriptions SET since=?
  WHERE instance=? AND session=? AND repo=? AND branch=? AND events=? AND since=?`,
		cutoff, sub.Instance, sub.Session, sub.Repo, sub.Branch, sub.Events, sub.Since)
	return err
}

// RecordMode 记录启用的通知模式；从 Webhook 切回轮询时重置可投递订阅的游标，不回放 Webhook 期间的事件。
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
