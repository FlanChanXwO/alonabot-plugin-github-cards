package githubcards

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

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

func (s *cards) recordMode(ctx context.Context) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// 成功提交后的 ErrTxDone 无需回滚；其他清理错误保留在返回值中。
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	if !s.webhook {
		if _, err := tx.ExecContext(ctx, `UPDATE subscriptions SET since=?
   WHERE session NOT LIKE ? AND EXISTS(SELECT 1 FROM notification_mode WHERE webhook=1)`, time.Now().Unix()+1, legacySessionPrefix+"%"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO notification_mode(id,webhook) VALUES(1,?)
  ON CONFLICT(id) DO UPDATE SET webhook=excluded.webhook`, s.webhook); err != nil {
		return err
	}
	return tx.Commit()
}
