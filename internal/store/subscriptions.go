package store

import (
	"context"
	_ "embed"
	"time"

	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:embed sql/reset_poll_cursors.sql
var resetPollCursorsSQL string

// Subscribe 在一个事务中建立订阅并设置默认仓库。订阅已存在时不重置其轮询游标。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//   - filter：已规范化的仓库、分支和事件筛选条件。
//
// 成功时返回是否新增订阅；写入或提交失败时返回 false 和错误。
func (s *Store) Subscribe(ctx context.Context, target Target, filter subscription.Filter) (bool, error) {
	db, err := s.database(ctx)
	if err != nil {
		return false, err
	}
	var changed bool
	err = db.Transaction(func(tx *gorm.DB) error {
		sub := Subscription{Target: target, Filter: filter, Since: time.Now().Unix() + 1}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&sub)
		if result.Error != nil {
			return result.Error
		}
		if err := upsertDefaultRepo(tx, target, filter.Repo); err != nil {
			return err
		}
		changed = result.RowsAffected != 0
		return nil
	})
	return err == nil && changed, err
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
	db, err := s.database(ctx)
	if err != nil {
		return 0, err
	}
	conditions := target.conditions()
	if filter != nil {
		conditions[colRepo] = filter.Repo
		conditions[colBranch] = filter.Branch
		conditions[colEvents] = filter.Events
	}
	result := db.Where(conditions).Delete(&Subscription{})
	return result.RowsAffected, result.Error
}

// ForChat 列出指定适配器实例和会话下的订阅。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - target：会话所属的适配器实例及会话地址。
//
// 返回该会话的订阅列表；读取失败时返回错误。
func (s *Store) ForChat(ctx context.Context, target Target) ([]Subscription, error) {
	db, err := s.database(ctx)
	if err != nil {
		return nil, err
	}
	return findSubscriptions(db.Where(target.conditions()))
}

// ForRepository 列出仓库的 Webhook 订阅，包含暂时无法投递的旧会话，以便为其保存待发消息。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - repo：规范化的 owner/repo 仓库名。
//
// 返回该仓库的订阅列表；读取失败时返回错误。
func (s *Store) ForRepository(ctx context.Context, repo string) ([]Subscription, error) {
	db, err := s.database(ctx)
	if err != nil {
		return nil, err
	}
	return findSubscriptions(db.Where(map[string]any{colRepo: repo}))
}

// ForPolling 列出允许轮询的订阅。跳过无法确认目标的旧会话，同一仓库的结果相邻，便于合并查询。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//
// 返回按仓库分组排列的订阅列表；读取失败时返回错误。
func (s *Store) ForPolling(ctx context.Context) ([]Subscription, error) {
	db, err := s.database(ctx)
	if err != nil {
		return nil, err
	}
	return findSubscriptions(db.Where(activeSessions()))
}

// findSubscriptions 读取匹配的订阅，按仓库、分支、事件和目标会话排序。
//
// 参数：
//   - db：已指定上下文和筛选条件的查询。
//
// 返回匹配的订阅；读取失败时返回错误。
func findSubscriptions(db *gorm.DB) ([]Subscription, error) {
	var out []Subscription
	for _, name := range []string{colRepo, colBranch, colEvents, colInstance, colSession} {
		db = db.Order(clause.OrderByColumn{Column: clause.Column{Name: name}})
	}
	err := db.Find(&out).Error
	return out, err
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
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	conditions := sub.Target.conditions()
	conditions[colRepo] = sub.Repo
	conditions[colBranch] = sub.Branch
	conditions[colEvents] = sub.Events
	conditions[colSince] = sub.Since
	return db.Model(&Subscription{}).Where(conditions).UpdateColumn(colSince, cutoff).Error
}

// RecordMode 记录当前通知模式。从 Webhook 切回轮询时，重置可投递订阅的游标，避免回放此前的事件。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - webhook：true 表示 Webhook 推送，false 表示定时轮询。
//
// 模式与游标在同一事务中更新；写入或提交失败时返回错误。
func (s *Store) RecordMode(ctx context.Context, webhook bool) error {
	db, err := s.database(ctx)
	if err != nil {
		return err
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if !webhook {
			if err := tx.Exec(resetPollCursorsSQL, time.Now().Unix()+1, legacySessionPrefix+"%").Error; err != nil {
				return err
			}
		}
		mode := notificationMode{ID: 1, Webhook: webhook}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: colID}},
			DoUpdates: clause.AssignmentColumns([]string{colWebhook}),
		}).Create(&mode).Error
	})
}
