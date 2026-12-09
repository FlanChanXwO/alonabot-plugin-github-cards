# GitHub Cards 架构 / Architecture

本页维护入口、依赖与状态所有者；调整职责或持久化语义时同步更新。This page owns entry points, dependency direction and state ownership.

进程入口进入根包 `New`，再分别装配交互响应 `internal/handler` 与后台通知 `internal/notification`。两边的 `Register` 都只接收 SDK 插件对象。注册阶段只绑定已有响应对象的方法；`github.Client` 封装进程内共享的 GitHub 客户端并在 `OnStart` 初始化，`store.Store` 封装读写并复用 SDK 为当前会话缓存的 GORM 连接。插件以独立进程运行；如以内嵌方式启动，同进程不允许另一实例同时覆盖共享客户端或配置。

| 包 | 职责 |
| --- | --- |
| `internal/handler` | 根目录只有 `root.go`，仅装配聊天命令和链接预览。 |
| `internal/handler/{chat,repo,subscription}` | 会话设置、仓库查询、订阅命令分包，各自注册路由和参数。 |
| `internal/handler/card` | SDK 正则匹配的链接预览。 |
| `internal/notification` | 注册 Webhook 与定时任务，管理轮询和订阅通知投递。 |
| `internal/github` | GitHub API 客户端、公开仓库检查、资源查询和分页。 |
| `internal/config` | 读取 SDK 配置并检查插件启用所需的条件。 |
| `internal/store` | 托管 SQLite、迁移、游标、去重与待发队列；响应层不拼 SQL。 |
| `internal/subscription`、`internal/render` | 订阅语法与匹配；卡片地址和 README 图片。没有独立运行状态。 |

路由优先用位置参数绑定；单参数直接使用参数类型，不用只包一项的结构体。不用兜底 Raw 处理器来实现普通命令。自动预览由 SDK 的正则路由先匹配链接，再用规则检查会话触发词和开关。匹配且启用时 Core 将消息标记为已匹配命令；关闭或不满足触发词时不标记。

受管 SQLite 的 chat_settings、subscriptions、deliveries、webhook_queue 和 notification_mode 表及 v1 迁移保持原状；v2 只更新会话键。Core 持有数据库连接生命周期；存储包通过 SDK 的 `gormdb.Open` 取得当前会话复用的 GORM 连接，不自动建表。迁移 SQL 放在 `internal/store/migrations/`，保留的跨表查询和原子更新放在 `internal/store/sql/`。轮询与 Webhook 投递共享实例内互斥锁。

The internal package owns its business state and external effects; Core owns managed storage and scheduling lifecycles. Plugin identity and configuration semantics are unchanged. Schema v2 rewrites instance-scoped chat keys; destinations without a known type stay paused, not guessed.

公开入口测试驱动真实 Core 与受管存储；外部服务使用本地 HTTP／Adapter 替身。编译检查依赖，审查检查职责与许可。Public-entry integration tests exercise the real Core and storage; platform fixtures are reported separately from live-platform use.
