# GitHub Cards 开发约定

| 任务 | 先读 | 完成前检查 |
| --- | --- | --- |
| 命令和链接预览 | [路由表](internal/handler/routes.go)、[README 用法](README.zh-CN.md#commands) | 核对路由 ID、顺序、别名和参数；验证命中、未命中和关闭预览。 |
| 包边界、订阅或存储 | [架构](ARCHITECTURE.md)、[术语](CONTEXT.md) | 核对职责与状态归属；改动投递时验证签名、去重和游标，改动迁移时检查旧库升级和新建库。 |
| 命令描述、配置提示和聊天文案 | [本地化](docs/agent/development.md#localization) | 核对两种语言及声明加载。 |
| 修改 Go 代码或审查 diff | [编码规范](docs/agent/coding-standards.md) | 对照调用方、注释和行为契约，运行受影响的检查。 |
| 提交、更新或合并 PR | [提交与 PR 规范](CONTRIBUTING.zh-CN.md#提交审查) | 校验提交消息、PR 标题与正文；合并前检查当前 head。 |
| 构建、检查或发行 | [开发指南](docs/agent/development.md)、[发布指南](docs/agent/releasing.md) | 使用本次 `@latest` 解析结果和同版本 SDK CLI。 |

共享技能从 `.agents/skills` 加载。模板中的文档路径、提交与 PR 格式以上表指向的本仓文档为准；其他入口见[维护文档索引](docs/agent/index.md)。

`docs/agent/` 维护文档统一使用简体中文；用户用法集中在中英文 README。

修改在独立 worktree 进行。新增依赖、提交、推送、发行和部署按维护者的明确授权执行。ADR、spec、计划、凭据、运行数据和临时产物留在本机维护区或忽略路径。
