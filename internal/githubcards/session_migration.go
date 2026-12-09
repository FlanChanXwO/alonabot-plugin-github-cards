package githubcards

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// legacySessionPrefix 保留无法确认目标的旧地址。它不是合法的实例名前缀，不会被 SDK 当成发送地址。
const legacySessionPrefix = "!legacy:"

// storedSessionKeys 汇总必须一起改写的四张表中的会话键。
const storedSessionKeys = `SELECT instance,session FROM chat_settings
UNION SELECT instance,session FROM subscriptions
UNION SELECT instance,session FROM deliveries
UNION SELECT instance,session FROM webhook_queue`

var legacySessionEscape = strings.NewReplacer("%", "%25", "#", "%23")
var legacySessionUnescape = strings.NewReplacer("%25", "%", "%23", "#")

// migrateSessions 在同一事务内改写配置、订阅、去重和待发消息的会话键，不改变各行的内容。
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
			"UPDATE chat_settings SET session=? WHERE instance=? AND session=?",
			"UPDATE subscriptions SET session=? WHERE instance=? AND session=?",
			"UPDATE deliveries SET session=? WHERE instance=? AND session=?",
			"UPDATE webhook_queue SET session=? WHERE instance=? AND session=?",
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

// legacySessionKeys 先读取并关闭游标，避免一边读旧键一边更新同一事务中的表。
func legacySessionKeys(ctx context.Context, tx *sql.Tx) (keys []sessionKey, err error) {
	rows, err := tx.QueryContext(ctx, storedSessionKeys+" ORDER BY instance,session")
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

// migrateSessionAddress 只转换旧平台地址本身已明确声明类型的会话；不根据数字 ID 猜测私聊、群聊或频道。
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
