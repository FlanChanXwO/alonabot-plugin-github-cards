# GitHub Cards 架构

根包 `New()` 声明受管数据库迁移，分别注册聊天交互和后台通知。注册只绑定响应；启动时验证配置和数据库、初始化进程级 GitHub 客户端、发布启动配置并重置通知调度。同一进程只允许一个插件实例处于活动状态。

## 启动与依赖

| 包 | 职责 |
| --- | --- |
| `internal/handler` | 入口层：[routes.go](internal/handler/routes.go) 声明命令和正则路由，[handler.go](internal/handler/handler.go) 统一向 SDK 注册。 |
| [handler/settings](internal/handler/settings/settings.go) | 处理聊天目标的预览开关和默认仓库。 |
| [handler/preview](internal/handler/preview/preview.go) | 按匹配规则发送链接预览。 |
| [handler/query](internal/handler/query/query.go) | 处理 Issue、PR、README 及 API 配额查询。 |
| [handler/subscriptions](internal/handler/subscriptions/subscriptions.go) | 处理订阅、取消订阅和列表命令。 |
| [internal/errors](internal/errors/errors.go) | 记录 GitHub 请求错误并发送本地化回复。 |
| `internal/notification` | 注册签名 Webhook 和定时任务，管理入队、轮询和投递；轮询与 Webhook 投递任务共享一把锁。 |
| `internal/github` | 持有进程内复用的 API 客户端，负责公开仓库检查、资源查询和分页。 |
| `internal/config` | 校验 SDK 配置并提供本次启动的只读快照。 |
| `internal/store` | 负责会话设置、订阅、游标、投递去重、待发队列和迁移。通过 SDK 获取当前 SDK 会话的 GORM 连接，连接生命周期由 SDK 管理。 |
| `internal/subscription` | 定义订阅条件的语法和匹配规则，由订阅命令与通知流程共同使用。 |
| `internal/render` | 构造卡片图片地址，将 README 渲染成分页图片。 |

## 命令与链接预览

- 入口声明并绑定路由。子包只处理实际注册的命令，按需调用 GitHub、存储、订阅规则、渲染或错误回复。
- 命令的可选位置参数由 SDK 回调标签声明；提示和描述的文案归属见[本地化](docs/agent/development.md#localization)。
- 链接预览先经 SDK 正则匹配，再检查触发词和当前聊天目标的开关。通过时 Core 标记为命令；关闭或未满足触发词时保留原标记。

## 持久状态

受管 SQLite 保存 `chat_settings`、`subscriptions`、`deliveries`、`webhook_queue` 和 `notification_mode`。v1 创建表；v2 只更新会话键。会话设置和订阅按适配器实例及聊天目标区分；类型无法确认的旧目标保留且暂停投递，处理方式见[升级指南](docs/agent/releasing.md#upgrade-013)。

领域词汇见[术语表](CONTEXT.md)，命令和通知配置见 [README](README.zh-CN.md#commands)。
