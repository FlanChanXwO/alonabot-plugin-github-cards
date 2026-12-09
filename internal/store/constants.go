package store

const (
	// 已发布的迁移编号是 SDK 数据库账本的一部分，不随文件或函数改名变化。
	schemaMigrationID  = 1
	sessionMigrationID = 2
)

// legacySessionPrefix 保留无法确认目标的旧地址。它不是合法的实例名前缀，不会被 SDK 当成发送地址。
const legacySessionPrefix = "!legacy:"

// 列名对应 SQLite 现有表结构，用于构造有显式零值语义的条件、排序和更新。
const (
	colInstance = "instance"
	colSession  = "session"
	colAuto     = "auto"
	colRepo     = "repo"
	colBranch   = "branch"
	colEvents   = "events"
	colSince    = "since"
	colID       = "id"
	colFailed   = "failed"
	colRowID    = "rowid"
	colWebhook  = "webhook"
)
