package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/message"
)

//go:embed migrations/002_list_session_keys.sql
var legacySessionKeysSQL string

//go:embed migrations/002_update_chat_settings.sql
var migrateChatSettingsSQL string

//go:embed migrations/002_update_subscriptions.sql
var migrateSubscriptionsSQL string

//go:embed migrations/002_update_deliveries.sql
var migrateDeliveriesSQL string

//go:embed migrations/002_update_webhook_queue.sql
var migrateWebhookQueueSQL string

var legacySessionEscape = strings.NewReplacer("%", "%25", "#", "%23")
var legacySessionUnescape = strings.NewReplacer("%25", "%", "%23", "#")

// migrateSessions 在同一事务中改写四张表的旧会话地址，保留订阅游标、去重键和队列内容。无法判定类型的地址保留待核对。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - tx：SDK 为本次迁移开启的事务，由 SDK 决定提交或回滚。
//
// 查询或改写失败时返回错误；遇到主键冲突不会覆盖任一会话。
func migrateSessions(ctx context.Context, tx *sql.Tx) error {
	keys, err := legacySessionKeys(ctx, tx)
	if err != nil {
		return err
	}
	for _, key := range keys {
		target, ok := migrateSessionAddress(key.instance, key.session)
		if !ok {
			target = legacySessionPrefix + key.session
		}
		// 地址冲突由原有主键约束报告，迁移回滚，不覆盖任一会话的数据。
		for _, statement := range []string{
			migrateChatSettingsSQL,
			migrateSubscriptionsSQL,
			migrateDeliveriesSQL,
			migrateWebhookQueueSQL,
		} {
			if _, err := tx.ExecContext(ctx, statement, target, key.instance, key.session); err != nil {
				return fmt.Errorf("migrate GitHub Cards session keys: %w", err)
			}
		}
	}
	return nil
}

type sessionKey struct {
	instance string
	session  string
}

// legacySessionKeys 汇总四张表中不同的实例和旧会话地址。先读完并关闭查询结果，再在同一事务中改写地址。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - tx：SDK 为本次迁移开启的事务，由 SDK 决定提交或回滚。
//
// 返回按实例和地址排序的会话键；读取或关闭查询结果失败时返回错误。
func legacySessionKeys(ctx context.Context, tx *sql.Tx) (keys []sessionKey, err error) {
	rows, err := tx.QueryContext(ctx, legacySessionKeysSQL)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var key sessionKey
		if err := rows.Scan(&key.instance, &key.session); err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	return keys, rows.Err()
}

// migrateSessionAddress 将明确声明会话类型的旧地址转换为 SDK 地址，不根据数字 ID 猜测聊天类型。
//
// 参数：
//   - instance：目标地址所属的适配器实例名。
//   - legacy：迁移前保存的平台地址，可能附带线程标识。
//
// 返回新地址及是否能够转换；类型不明确、转义无效或地址不合法时返回空串和 false。
func migrateSessionAddress(instance, legacy string) (string, bool) {
	platform, rest, valid := strings.Cut(legacy, ":")
	chat, thread, hasThread := strings.Cut(rest, "#")
	chatID, threadID := legacySessionUnescape.Replace(chat), legacySessionUnescape.Replace(thread)
	if !valid || chatID == "" || hasThread && threadID == "" ||
		legacySessionEscape.Replace(chatID) != chat || legacySessionEscape.Replace(threadID) != thread {
		return "", false
	}
	scene, id, valid := strings.Cut(chatID, ":")
	if !valid || id == "" {
		return "", false
	}

	var chatType message.ChatType
	switch platform + "/" + scene {
	case "onebot11/private", "qq/c2c":
		chatType = message.ChatPrivate
	case "onebot11/group", "qq/group":
		chatType = message.ChatGroup
	case "qq/channel":
		chatType = message.ChatChannel
	case "qq/dm":
		chatType, id = message.ChatPrivate, chatID
	default:
		return "", false
	}
	target := message.SID(instance, chatType, id, threadID)
	if _, _, _, _, err := message.ParseSID(target); err != nil {
		return "", false
	}
	return target, true
}
