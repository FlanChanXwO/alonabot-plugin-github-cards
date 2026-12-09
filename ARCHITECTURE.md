# GitHub Cards 架构

根包 `New()` 声明受管数据库迁移，分别注册聊天交互和后台通知。注册只绑定响应；启动时验证配置和数据库、初始化进程级 GitHub 客户端、发布启动配置并重置通知调度。同一进程只允许一个插件实例处于活动状态。

## 职责与依赖

| 包 | 职责 |
| --- | --- |
| `internal/handler` | [root.go](internal/handler/root.go) 向 SDK 注册 [routes.go](internal/handler/routes.go) 的命令和正则路由；[settings.go](internal/handler/settings.go)、[preview.go](internal/handler/preview.go)、[queries.go](internal/handler/queries.go)、[subscriptions.go](internal/handler/subscriptions.go) 分别处理会话设置、链接预览、GitHub 查询和订阅命令。 |
| `internal/notification` | 注册签名 Webhook 和定时任务，管理入队、轮询和投递；轮询与 Webhook 投递任务共享一把锁。 |
| `internal/github` | 持有进程内复用的 API 客户端，负责公开仓库检查、资源查询和分页。 |
| `internal/config` | 校验 SDK 配置并提供本次启动的只读快照。 |
| `internal/store` | 负责会话设置、订阅、游标、投递去重、待发队列和迁移。通过 SDK 获取当前 SDK 会话的 GORM 连接，连接生命周期由 SDK 管理。 |
| `internal/subscription` | 定义订阅条件的语法和匹配规则，由订阅命令与通知流程共同使用。 |
| `internal/render` | 构造卡片图片地址，将 README 渲染成分页图片。 |

交互处理器在各自的构造函数中取得所需的 GitHub 客户端与存储访问对象。命令的可选位置参数由 SDK 回调标签声明。链接预览先由 SDK 正则匹配，再检查触发词与当前聊天目标的开关。匹配且通过规则时，Core 将消息标记为已匹配命令；关闭或触发词不匹配时，消息保持原标记。

## 持久状态

受管 SQLite 保存 `chat_settings`、`subscriptions`、`deliveries`、`webhook_queue` 和 `notification_mode`。v1 创建表；v2 只更新会话键。会话设置和订阅按适配器实例及聊天目标区分；类型无法确认的旧目标保留且暂停投递，处理方式见[升级指南](docs/agent/releasing.md#upgrade-013)。

领域词汇见[术语表](CONTEXT.md)，命令和配置见[用法](docs/agent/usage.md)。
