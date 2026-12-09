package store

import "github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"

// chatSettings 保存当前会话单独配置的自动卡片开关和默认仓库。
type chatSettings struct {
	Target         // 组成现有表的会话主键。
	Auto   *bool   `gorm:"column:auto"` // nil 时使用插件默认配置。
	Repo   *string `gorm:"column:repo"` // nil 表示未设置默认仓库。
}

// TableName 返回保存会话配置的既有 SQLite 表名。
func (chatSettings) TableName() string { return "chat_settings" }

// Subscription 保存会话筛选条件和下次轮询位置。
type Subscription struct {
	Target                                // 确定接收通知的会话。
	subscription.Filter `gorm:"embedded"` // 保存仓库、分支和事件匹配条件；列名沿用 repo、branch、events。
	Since               int64             `gorm:"column:since"` // 下次轮询包含的起始 Unix 秒。
}

// TableName 返回保存订阅的既有 SQLite 表名。
func (Subscription) TableName() string { return "subscriptions" }

// deliveryRecord 记录已被适配器确认投递的通知，用于会话内去重。
type deliveryRecord struct {
	Target        // 去重作用域。
	ID     string `gorm:"column:id;primaryKey"` // 会话内的通知去重键。
}

// TableName 返回保存投递记录的既有 SQLite 表名。
func (deliveryRecord) TableName() string { return "deliveries" }

// QueuedWebhook 保存每个目标尚未确认投递的通知。
type QueuedWebhook struct {
	Target          // 确定接收通知的会话。
	ID       string `gorm:"column:id;primaryKey"` // 会话内的通知去重键。
	Delivery string `gorm:"column:delivery"`      // GitHub 投递号。
	Text     string `gorm:"column:text"`
	Failed   bool   `gorm:"column:failed"` // 失败后暂停，直至同一事件再次入队。
}

// TableName 返回保存 Webhook 队列的既有 SQLite 表名。
func (QueuedWebhook) TableName() string { return "webhook_queue" }

// notificationMode 记录插件上一次使用的通知模式。
type notificationMode struct {
	ID      int  `gorm:"column:id;primaryKey;autoIncrement:false"` // 数据库只允许主键 1。
	Webhook bool `gorm:"column:webhook"`
}

// TableName 返回保存通知模式的既有 SQLite 表名。
func (notificationMode) TableName() string { return "notification_mode" }
