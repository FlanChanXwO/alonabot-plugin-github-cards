package store

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	db, err := s.database(ctx)
	if err != nil {
		return false, err
	}
	var count int64
	conditions := target.conditions()
	conditions[colID] = id
	err = db.Model(&deliveryRecord{}).Where(conditions).Count(&count).Error
	return count != 0, err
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
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	return db.Create(&deliveryRecord{Target: target, ID: id}).Error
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
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, target := range targets {
			item := QueuedWebhook{Target: target, ID: id, Delivery: delivery, Text: text}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: colInstance}, {Name: colSession}, {Name: colID}},
				DoUpdates: clause.AssignmentColumns([]string{colFailed}),
			}).Create(&item).Error; err != nil {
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
	db, err := s.database(ctx)
	if err != nil {
		return nil, err
	}
	err = db.Where(map[string]any{colFailed: false}).
		Where(activeSessions()).
		Order(clause.OrderByColumn{Column: clause.Column{Name: colRowID}}).
		Find(&items).Error
	return items, err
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
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	conditions := item.Target.conditions()
	conditions[colID] = item.ID
	query := db.Where(conditions)
	if failed {
		return query.Model(&QueuedWebhook{}).UpdateColumn(colFailed, true).Error
	}
	return query.Delete(&QueuedWebhook{}).Error
}
