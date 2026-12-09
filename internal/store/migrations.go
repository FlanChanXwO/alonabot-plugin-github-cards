package store

import (
	"context"
	"database/sql"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// RegisterMigrations 向 SDK 声明已发布的建表与会话迁移步骤。迁移编号对应既有数据库的迁移记录，不能重新分配。
//
// 参数：
//   - p：将使用 GitHub Cards 受管数据库的插件实例。
func RegisterMigrations(p *sdk.Plugin) {
	sqlitedb.Migrations(p, []sqlitedb.Migration{{ID: schemaMigrationID, Up: migrate}, {ID: sessionMigrationID, Up: migrateSessions}})
}

// migrate 建立会话设置、订阅、去重、Webhook 队列和通知模式表。它是版本 1 的迁移，而非每次启动时执行的建表操作。
//
// 参数：
//   - ctx：控制本次数据库操作的取消与期限。
//   - tx：SDK 为本次迁移开启的事务，由 SDK 决定提交或回滚。
//
// 执行建表语句失败时返回数据库错误。
func migrate(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE chat_settings (
 instance TEXT NOT NULL, session TEXT NOT NULL, auto INTEGER, repo TEXT,
 PRIMARY KEY (instance, session)
);
CREATE TABLE subscriptions (
 instance TEXT NOT NULL, session TEXT NOT NULL, repo TEXT NOT NULL,
 branch TEXT NOT NULL, events TEXT NOT NULL, since INTEGER NOT NULL,
 PRIMARY KEY (instance, session, repo, branch, events)
);
CREATE TABLE deliveries (
 instance TEXT NOT NULL, session TEXT NOT NULL, id TEXT NOT NULL,
 PRIMARY KEY (instance, session, id)
);
CREATE TABLE webhook_queue (
 instance TEXT NOT NULL, session TEXT NOT NULL, id TEXT NOT NULL,
 delivery TEXT NOT NULL, text TEXT NOT NULL, failed INTEGER NOT NULL DEFAULT 0,
 PRIMARY KEY (instance, session, id)
);
CREATE TABLE notification_mode (
 id INTEGER PRIMARY KEY CHECK (id=1), webhook INTEGER NOT NULL
);`)
	return err
}
