# 打包与发布 GitHub Cards

[English](releasing.en-US.md) · 简体中文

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

[发布工作流](../../.github/workflows/release.yml)由 `v*` 标签触发，先按锁定的 SDK 构建 CLI、运行测试、vet 和声明检查，再调用 [release.sh](../../scripts/release.sh)。

脚本验证版本、来源和双语 changelog，重建 `dist/`，打包 Linux amd64/arm64、macOS amd64/arm64、Windows amd64，并检查归档内的 `LICENSE`。`dist/notes.md` 保留两种语言和代码块，工作流把归档及说明发布到 GitHub Releases。

发行失败时先定位首个错误，修复后使用该标签记录的 SDK 版本重验。跨组件变更请与 Core 维护者协调。

<a id="upgrade-013"></a>

## 已有部署

升级、旧会话迁移和回退操作见[从 v0.1.3 升级](../usage.zh-CN.md#upgrade-013)。
