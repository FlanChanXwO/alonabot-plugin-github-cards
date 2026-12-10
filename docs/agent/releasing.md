# 打包与发布 GitHub Cards

<a id="package-local"></a>

## 先验证本地包

按[源码开发](development.md)准备匹配的 CLI，并运行相关检查。先打一个本地归档：

```fish
alonabot pack . --target linux/amd64 --out bin
```

归档应包含插件声明、可执行文件、资源和 `LICENSE`。

## 准备版本

1. 核对 `plugin.yaml` 的版本和 `source`。
2. 更新 `changelog/<版本>/zh-CN.md` 与 `en-US.md`：用版本标题和分类记录实际变更，写清用户需要的操作。可参考 [Core 更新日志约定](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.zh-CN.md)。
3. 按[贡献流程](../../CONTRIBUTING.zh-CN.md)合并。确认 GitHub Actions 的发布工作流可以写入仓库内容。
4. 得到发行授权后，在发行提交创建并推送与 `plugin.yaml` 匹配的版本标签。

```fish
set -l version 0.2.0
git tag "v$version"
git push origin "v$version"
```

## 自动发布检查什么

[发布工作流](../../.github/workflows/release.yml)由 `v*` 标签触发，先解析一次 SDK `@latest`，再用同版本构建 CLI、运行测试、vet 和声明检查，再调用 [release.sh](../../scripts/release.sh)。

脚本验证版本、来源和双语 changelog，重建 `dist/`，打包 Linux amd64/arm64、macOS amd64/arm64、Windows amd64，并检查归档内的 `LICENSE`。`dist/notes.md` 保留两种语言和代码块，工作流把归档及说明发布到 GitHub Releases。

发行失败时先定位首个错误，修复后使用该标签记录的 SDK 版本重验。跨组件变更请与 Core 维护者协调。

<a id="upgrade-013"></a>

## 从 v0.1.3 升级与回退

先停止 Core 并备份完整数据目录，再配套升级到 Core v0.6.0 与 GitHub Cards v0.2.0（组件协议 2）。回退时，同时恢复旧二进制和升级前的数据目录。

- **可识别的旧会话**：OneBot11 和 QQ 的会话键会在四张表中一并更新，保留设置、游标、已投递 ID 和待发消息。
- **无法确认类型的旧会话**：例如部分 Telegram 地址，保留记录并加上 `!legacy:` 标记，暂停投递；新会话的 `/ghlist` 不显示这些记录。在正确会话重新订阅只接收新事件。
- **恢复旧状态**：先从可信的 Core 会话记录确认原目标，再在离线数据库副本核对映射。会话 ID 需要与聊天类型、Adapter 实例一起确认。
