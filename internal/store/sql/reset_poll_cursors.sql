-- 用单条条件更新，仅当数据库记录的旧模式为 Webhook 时重置非暂停会话的游标。
UPDATE subscriptions SET since=?
   WHERE session NOT LIKE ? AND EXISTS(SELECT 1 FROM notification_mode WHERE webhook=1)
