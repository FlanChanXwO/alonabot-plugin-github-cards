package store

const (
	// 已发布的迁移编号是 SDK 数据库账本的一部分，不随文件或函数改名变化。
	schemaMigrationID  = 1
	sessionMigrationID = 2
)

// legacySessionPrefix 保留无法确认目标的旧地址。它不是合法的实例名前缀，不会被 SDK 当成发送地址。
const legacySessionPrefix = "!legacy:"

// storedSessionKeys 汇总必须一起改写的四张表中的会话键。
const storedSessionKeys = `SELECT instance,session FROM chat_settings
UNION SELECT instance,session FROM subscriptions
UNION SELECT instance,session FROM deliveries
UNION SELECT instance,session FROM webhook_queue`
