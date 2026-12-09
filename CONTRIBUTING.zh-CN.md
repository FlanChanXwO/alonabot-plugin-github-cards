# 参与插件开发

[English](CONTRIBUTING.md) · 简体中文

## 开始修改

从最新 `main` 创建独立 worktree。较大的行为或数据改动先在 Issue 说明使用场景和预期结果。新增依赖前，说明必要性与替代方案并取得维护者批准。

工具链与验证命令见[源码开发](docs/agent/development.md)，写法和测试范围见[编码规范](docs/agent/coding-standards.md)。提交用简体中文描述改动和必要原因，保留其他贡献者的工作。

## 提交审查

- 一个 PR 解决一个连贯问题，目标分支为 `main`。标题用 `type/scope: 中文摘要`，例如 `fix/config: 修复配置读取`。
- 按 [PR 模板](.github/PULL_REQUEST_TEMPLATE.md)填写实际检查和兼容影响。行为有变化时，同步两份 README 中受影响的操作说明、翻译和 `changelog/<版本>/{en-US,zh-CN}.md`。
- 检查当前 head 的 CI 后再合并。提交、推送、合并及[发行](docs/agent/releasing.md)按维护者的明确授权执行。

## 报告问题

附上插件版本、Core 版本、系统和复现步骤，日志及配置先脱敏。AlonaBot 的安全问题请通过[私密安全报告](https://github.com/AlonaBot/AlonaBot/security/advisories/new)提交。

本仓采用 [AGPL-3.0](LICENSE)。请保留第三方版权与许可说明。
