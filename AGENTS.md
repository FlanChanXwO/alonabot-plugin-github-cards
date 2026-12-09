# AlonaBot GitHub Cards 插件开发约定

本插件为 GitHub 仓库、Issue 和 PR 链接发送卡片，支持在聊天中查询仓库资源，以及通过轮询或经签名校验的 Webhook 投递订阅更新。

## 先读什么

先读 [架构](ARCHITECTURE.md) 确认职责边界，再按任务查阅：

| 任务 | 先读 | 完成前检查 |
| --- | --- | --- |
| 命令与链接响应 | [用法](docs/agent/usage.md)、`internal/handler/root.go` | 核对命令名、别名、位置参数和路由 ID；测试匹配、不匹配和关闭预览。 |
| 订阅、Webhook 与数据库 | [架构](ARCHITECTURE.md)、[编码规范](docs/agent/coding-standards.md) | 验证签名、游标和去重；涉及迁移时，用旧数据副本和新库分别验证。 |
| 构建、测试与交付 | [开发指南](docs/agent/development.md)、[发布指南](docs/agent/releasing.md) | 使用 `go.mod` 的 Go 和 SDK 版本；运行 `go build ./...`、`go vet ./...`、`go test -race ./...` 与 SDK 加载检查。 |

## 代码边界

- `internal/handler/root.go` 只装配交互响应。`Register(p *sdk.Plugin)` 不返回值，不负责创建服务或启动定时任务。普通命令和链接正则放在同一张表。表中声明路由值、类型和处理方法，命令还声明说明文字和多个别名；`Register` 按 `pathType` 调用对应的 SDK 构建器。命令将匿名处理函数直接交给 SDK；可省略的参数用回调签名中的默认值标签声明，不用 Raw 兜底。Webhook 与轮询由 `internal/notification` 管理。
- 客户端、存储和处理器保留有职责的结构体与方法。处理器提供无参 `New()`，在所属包内用 `Current()` 获取各自所需的共享对象，不在根入口传递依赖或另建聚合层。数据库连接由 SDK 管理。
- 常量靠近其职责，不建全仓常量包。业务查询优先用 GORM 的字段和条件；手写 SQL 放在存储包的 `sql/`，迁移放在同级 `migrations/`。已应用迁移的编号和行为不变。
- 仅在外部输入边界做输入校验；保留错误原因和部分成功的结果。新增依赖先说明必要性并取得批准。

## 验证与交付

- 用独立 worktree 做修改。提交、推送、发行和部署按本次授权执行。ADR、spec、计划、凭据、运行数据与临时产物留在本机维护区或忽略路径。
- 注释和内部维护文字用简体中文；日志、错误及 CLI 输出用英文；已有中英文公开文档的行为说明同步更新。
- 主路径集成测试随源码维护；细项验证放在忽略的 `*_local_test.go`。真实平台与模拟端的验证结果分开记录。
- 主动升级 SDK 时可用 `@latest` 更新依赖并记录到 `go.mod`；测试、CI 和打包使用已记录的版本，CLI 从同版本 SDK 构建。共享技能更新通过审阅子模块提交完成。
