package store

import (
	"context"
	"database/sql"
	"errors"
)

// Delivered 检查目标会话是否已登记这次通知，其他会话的投递记录不影响结果。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - id：同一会话内用于识别这次通知的去重键。
//
// 返回是否已登记；查询去重记录失败时返回错误。
func (s *Store) Delivered(ctx context.Context, target Target, id string) (bool, error) {
	var sent bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM deliveries
   WHERE instance=? AND session=? AND id=?)`, target.Instance, target.Session, id).Scan(&sent)
	return sent, err
}

// RecordDelivery 登记已获适配器确认的通知。写入去重记录和向平台发送并非同一个事务。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - id：同一会话内用于识别这次通知的去重键。
//
// 写入失败时返回错误，包括重复插入已有去重键。
func (s *Store) RecordDelivery(ctx context.Context, target Target, id string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO deliveries(instance,session,id) VALUES(?,?,?)", target.Instance, target.Session, id)
	return err
}

// QueuedWebhook 保存每个目标独立的待投递消息。ID 用于去重，Delivery 是 GitHub 投递号，供排错用。
type QueuedWebhook struct {
	Target
	ID, Delivery, Text string
}

// EnqueueWebhook 在一个事务中为所有匹配的会话登记待投递消息。重复入队仅清除失败标记，不覆盖原正文或投递号。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - targets：订阅匹配的目标会话。
//   - id：同一会话内用于识别这次通知的去重键。
//   - delivery：GitHub 提供的投递号，供日志追踪。
//   - text：入队时已生成的通知正文。
//
// 入队或提交失败时返回错误，整批目标不会部分入队。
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

// PendingWebhooks 按首次入队顺序读取未失败的待投递消息，跳过无法确认目标的旧会话。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//
// 返回待投递消息；读取或关闭查询结果失败时返回错误。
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

// FinishWebhook 投递成功后删除队列记录，失败时保留记录并暂停投递，直至同一事件再次入队。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - item：待更新的队列项，以其中的目标会话和去重键定位。
//   - failed：投递是否失败。
//
// 更新或删除队列项失败时返回错误。
func (s *Store) FinishWebhook(ctx context.Context, item QueuedWebhook, failed bool) error {
	if failed {
		_, err := s.db.ExecContext(ctx, "UPDATE webhook_queue SET failed=1 WHERE instance=? AND session=? AND id=?", item.Instance, item.Session, item.ID)
		return err
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM webhook_queue WHERE instance=? AND session=? AND id=?", item.Instance, item.Session, item.ID)
	return err
}
