# 开发 GitHub Cards

[English](development.en-US.md) · 简体中文

<a id="prepare"></a>

## 准备工作区

用 asdf 安装 `go.mod` 指定的 Go 版本。首次检出时初始化共享技能子模块：

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-github-cards.git
cd alonabot-plugin-github-cards
```

已有检出执行 `git submodule update --init --recursive`。共享技能通过 `.agents/skills` 引用固定的模板子模块；升级技能时审阅子模块提交。

## 构建匹配的 CLI

```fish
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
```

开发、CI 和打包均使用 `go.mod` 锁定的 SDK。主动升级时可用 `@latest`，再把实际版本写入 `go.mod`。

## 本地试跑与检查

```fish
alonabot run . --data-dir ./data
```

提交前按改动选择检查：

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

根入口集成测试使用真实 Core 和测试 Adapter；外部 GitHub 用本地替身。细项测试放在忽略的 `*_local_test.go`。CI 负责五平台构建；真实平台联调使用独立测试账号。

<a id="localization"></a>

## 修改用户文案

| 文案 | 英文源文 | 简体中文 |
| --- | --- | --- |
| 聊天提示 | `i18n/en-US.json` 的 `messages` | `i18n/zh-CN.json` 的 `messages` |
| 注册命令说明 | `routes.go` 的 SDK `.Description(...)` | `zh-CN.json` 的 `commands`，用主命令名作键 |
| 配置说明和提示 | `plugin_config_schema.json` 的 `description`、`hint` | `zh-CN.json` 的 `config`，用原配置键 |
| 插件简介 | 英文目录的 `metadata.description` | 中文目录的 `metadata.description` |

静态 `plugin.yaml` 简介保留「中文 / English」。保持消息参数、命令名、别名和配置键一致。完成后用同版本 SDK CLI 做声明与离线加载检查。
