# GitHub Cards 架构 / Architecture

本页维护入口、依赖与状态所有者；调整职责或持久化语义时同步更新。This page owns entry points, dependency direction and state ownership.

进程入口 → 根包 New → internal/githubcards 的 Register → 业务函数。依赖只向 SDK、标准库和既有依赖流动。The executable calls the public New constructor, which creates an independent plugin and delegates registration to the internal package.

`internal/githubcards` 不为单一用例再建子包：`register.go` 装配 SDK；`commands.go` 处理聊天入口；`subscription_filter.go` 维护筛选语法与匹配，`subscriptions.go` 管订阅与去重；轮询、Webhook、SQLite 和会话迁移各有文件。筛选规则不访问 SDK 或数据库。

受管 SQLite 的 chat_settings、subscriptions、deliveries、webhook_queue 和 notification_mode 表及 v1 迁移保持原状；v2 只更新会话键。Core 持有数据库连接生命周期；轮询与 Webhook 投递共享实例内互斥锁。

The internal package owns its business state and external effects; Core owns managed storage and scheduling lifecycles. Plugin identity and configuration semantics are unchanged. Schema v2 rewrites instance-scoped chat keys; destinations without a known type stay paused, not guessed.

公开入口测试驱动真实 Core 与受管存储；外部服务使用本地 HTTP／Adapter 替身。编译检查依赖，审查检查职责与许可。Public-entry integration tests exercise the real Core and storage; platform fixtures are reported separately from live-platform use.
