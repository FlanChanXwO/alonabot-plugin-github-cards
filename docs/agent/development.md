# 开发 GitHub Cards

使用 asdf 管理 Go 1.27.3。克隆时初始化个人模板子模块：

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-github-cards.git
cd alonabot-plugin-github-cards
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

已有检出执行 `git submodule update --init --recursive`。共享技能由 `.shared/plugin-template` 固定模板提交，`.agents/skills` 通过相对软链接引用。更新时审阅并提交子模块引用；CI 自动初始化。主动升级 SDK 时可用 `@latest`，将解析出的版本记录到 `go.mod`；日常构建、CI 与打包使用记录的版本。

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

根入口集成测试守住公开行为与持久状态，细项测试放在忽略的 *_local_test.go；五平台构建由 CI 执行。共享 SDK 的间接依赖随 go mod tidy 维护。实际平台联调需要独立测试账号。
