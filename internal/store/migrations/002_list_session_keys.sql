SELECT instance,session FROM chat_settings
UNION SELECT instance,session FROM subscriptions
UNION SELECT instance,session FROM deliveries
UNION SELECT instance,session FROM webhook_queue ORDER BY instance,session
