# GitHub Cards 开发约定

公开入口在根包 New；注册位于 internal/githubcards。自动发送 GitHub 链接卡片，查询 Issue、PR、README 和 API 限额，并通过轮询或签名 Webhook 投递仓库订阅。

按任务读取 [架构](ARCHITECTURE.md)、[编码规范](docs/coding-standards.zh-CN.md)、[开发指南](docs/development.zh-CN.md)、[贡献指南](CONTRIBUTING.zh-CN.md)和[文档索引](docs/index.zh-CN.md)。共享技能由个人模板子模块提供，本仓文档定义实际路径和验证方式。

- 修改使用独立 worktree；提交、推送、发行及部署按本次明确授权执行。
- 注释和内部维护文字用简体中文；日志、错误及 CLI 输出用英文；公开文档中英同步。
- New 每次创建独立状态；注册直接连接具名处理函数；状态、资源和生命周期由对应业务包持有。
- 仅在外部输入边界校验；错误保留原因与部分成功；新依赖先说明必要性并取得批准。
- 主路径集成测试随源码维护；细项验证放忽略的 *_local_test.go。真实平台与模拟端证据分别记录。
- SDK 沿用 @latest 策略，CLI 从实际 SDK 模块构建。共享技能更新通过审阅子模块提交完成。
- ADR、spec、计划、凭据、运行数据与临时产物留在本机维护区或忽略路径。
