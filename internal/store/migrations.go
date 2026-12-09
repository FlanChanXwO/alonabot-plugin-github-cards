package store

import (
	"context"
	"database/sql"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// RegisterMigrations 注册已发布的建表和会话迁移；步骤编号与既有数据库的迁移记录一一对应。
func RegisterMigrations(p *sdk.Plugin) {
	sqlitedb.Migrations(p, []sqlitedb.Migration{{ID: 1, Up: migrate}, {ID: 2, Up: migrateSessions}})
}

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
