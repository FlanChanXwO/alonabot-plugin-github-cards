# 参与插件开发

[English](CONTRIBUTING.md) · 简体中文

## 开始修改

从最新 `main` 创建独立 worktree。较大的行为或数据改动先在 Issue 说明使用场景和预期结果。新增依赖前，说明必要性与替代方案并取得维护者批准。

工具链与验证命令见[源码开发](docs/development/README.md)，写法和测试范围见[编码规范](docs/standards/README.md)。保留其他贡献者的工作。

## 提交审查

提交消息、PR 标题和 squash 合并消息统一采用 Conventional Commits。

- **标题**：`type(scope): 中文摘要`，例如 `fix(config): 修复配置读取`。`type` 使用 `feat`、`fix`、`docs`、`refactor`、`test`、`ci`、`build`、`chore`、`perf`、`revert` 或 `style`。`scope` 为实际模块名，使用小写英文字母或数字，可用连字符连接。摘要用简体中文说明技术变化，必要时在正文解释原因，省略任务编号、模型和工具署名。
- **破坏性变更**：标题使用 `type(scope)!: 中文摘要`，正文独立写一行 `BREAKING CHANGE: 具体影响及迁移方式`。PR 的说明放在「兼容性与风险」。
- **提交 PR**：一个 PR 解决一个问题，目标分支为 `main`。按 [PR 模板](.github/PULL_REQUEST_TEMPLATE.md)填写变更原因、实际验证和兼容影响，完成检查清单；关联 Issue 用 `Closes #编号`。行为有变化时，同步两份 README 中受影响的操作说明、翻译和 `changelog/<版本>/{en-US,zh-CN}.md`。
- **合并**：[PR metadata](.github/workflows/pr-metadata.yml) 校验非草稿 PR 的标题、正文和相对 base 的新增提交。校验只读受信 base 与 Git 对象；路径标签由主分支的 `workflow_run` 工作流读取 PR 文件列表后同步。当前 head 检查和维护者审阅通过后，用 `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <消息文件>` 校验最终 squash 消息，合并后核对 `main`。提交、推送、合并及[发行](docs/development/releasing.md)按维护者的明确授权执行。

在仓库根目录执行 `git config --local core.hooksPath scripts/hooks` 可启用本地提交消息校验。该设置对本仓库及其关联 worktree 生效，覆盖全局 `hooksPath`。

## 报告问题

附上插件版本、Core 版本、系统和复现步骤，日志及配置先脱敏。AlonaBot 的安全问题请通过[私密安全报告](https://github.com/AlonaBot/AlonaBot/security/advisories/new)提交。

本仓采用 [AGPL-3.0](LICENSE)。请保留第三方版权与许可说明。
