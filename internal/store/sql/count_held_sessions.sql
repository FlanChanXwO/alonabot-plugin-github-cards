-- 合并四张表的会话键，再计数；同一会话跨表只记一次。
SELECT COUNT(*) FROM (
SELECT instance,session FROM chat_settings
UNION SELECT instance,session FROM subscriptions
UNION SELECT instance,session FROM deliveries
UNION SELECT instance,session FROM webhook_queue
) WHERE session LIKE ?
