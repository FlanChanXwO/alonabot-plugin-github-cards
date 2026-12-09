package store

import (
	"context"
	"database/sql"
	"errors"
)

// Delivered 按目标会话检查事件去重键，同一事件在其他会话的投递不影响结果。
func (s *Store) Delivered(ctx context.Context, target Target, id string) (bool, error) {
	var sent bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM deliveries
   WHERE instance=? AND session=? AND id=?)`, target.Instance, target.Session, id).Scan(&sent)
	return sent, err
}

// RecordDelivery 在调用方确认适配器接收后登记去重键；数据库写入并非外部发送的一部分。
func (s *Store) RecordDelivery(ctx context.Context, target Target, id string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO deliveries(instance,session,id) VALUES(?,?,?)", target.Instance, target.Session, id)
	return err
}

// QueuedWebhook 保存每个目标独立的待投递消息。ID 用于去重，Delivery 是 GitHub 投递号，供排错用。
type QueuedWebhook struct {
	Target
	ID, Delivery, Text string
}

// EnqueueWebhook 在一笔事务中登记所有匹配会话。相同目标和去重键再次入队时，只恢复其可投递状态。
func (s *Store) EnqueueWebhook(ctx context.Context, targets []Target, id, delivery, text string) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		for _, target := range targets {
			if _, err := tx.ExecContext(ctx, `INSERT INTO webhook_queue(instance,session,id,delivery,text)
   VALUES(?,?,?,?,?) ON CONFLICT(instance,session,id) DO UPDATE SET failed=0`,
				target.Instance, target.Session, id, delivery, text); err != nil {
				return err
			}
		}
		return nil
	})
}

// PendingWebhooks 按入队顺序读取未失败的记录，跳过无法确认目标的旧地址。
func (s *Store) PendingWebhooks(ctx context.Context) (items []QueuedWebhook, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT instance,session,id,delivery,text FROM webhook_queue WHERE failed=0 AND session NOT LIKE ? ORDER BY rowid`, legacySessionPrefix+"%")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var item QueuedWebhook
		if err := rows.Scan(&item.Instance, &item.Session, &item.ID, &item.Delivery, &item.Text); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// FinishWebhook 移除已投递消息；失败时保留记录，等待同一 Webhook 再次入队。
func (s *Store) FinishWebhook(ctx context.Context, item QueuedWebhook, failed bool) error {
	if failed {
		_, err := s.db.ExecContext(ctx, "UPDATE webhook_queue SET failed=1 WHERE instance=? AND session=? AND id=?", item.Instance, item.Session, item.ID)
		return err
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM webhook_queue WHERE instance=? AND session=? AND id=?", item.Instance, item.Session, item.ID)
	return err
}
