# 开发 GitHub Cards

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

开发、CI 和发布使用 `go.mod` 锁定的 SDK 与配套 CLI。主动升级后审阅 `go.mod` 与 `go.sum`。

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

集成测试入口是 [`plugin_test.go`](../../plugin_test.go)，测试约定见[编码规范](../standards/README.md#验证与测试提交)。CI 负责五平台构建；真实平台联调使用独立测试账号。

<a id="localization"></a>

## 修改用户文案

| 文案 | 英文源文 | 简体中文 |
| --- | --- | --- |
| 聊天提示 | `i18n/en-US.json` 的 `messages` | `i18n/zh-CN.json` 的 `messages` |
| 注册命令说明 | `routes.go` 的 SDK `.Description(...)` | `zh-CN.json` 的 `commands`，用主命令名作键 |
| 配置说明和提示 | `plugin_config_schema.json` 的 `description`、`hint` | `zh-CN.json` 的 `config`，用原配置键 |
| 插件简介 | 英文目录的 `metadata.description` | 中文目录的 `metadata.description` |

静态 `plugin.yaml` 简介保留「中文 / English」。保持消息参数、命令名、别名和配置键一致。完成后用同版本 SDK CLI 做声明与离线加载检查。

## SDK 与质量门禁

CI 与发布使用 `go.mod` 锁定的 SDK 和配套 CLI，避免自动降级到不兼容的组件协议。[Component quality](../../.github/workflows/ci.yml) 在 PR 中检查仓库范围和空白，涉及组件时运行 gofmt、lint、构建和单测。手动运行时追加注释检查、vet、竞态测试、五平台构建、组件声明检查和离线加载。既有 Dependabot 继续维护依赖更新。
