# Develop GitHub Cards

English · [简体中文](development.md)

<a id="prepare"></a>

## Prepare a checkout

Use asdf to install the Go version in `go.mod`. Initialize the shared skills submodule when cloning:

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-github-cards.git
cd alonabot-plugin-github-cards
```

In an existing checkout, run `git submodule update --init --recursive`. The `.agents/skills` link uses a pinned template submodule. Review the submodule commits when updating it.

## Build the matching CLI

```fish
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
```

Development, CI, and packaging use the SDK pinned in `go.mod`. Use `@latest` only for an intentional upgrade, then record the resolved version.

## Run and verify locally

```fish
alonabot run . --data-dir ./data
```

Run the checks relevant to your change:

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

Integration tests use real Core and a test Adapter, with a local stand-in for GitHub. Keep detailed checks in ignored `*_local_test.go` files. CI builds five targets. Use dedicated test accounts for real-platform checks.

<a id="localization"></a>

## Update user-facing text

| Text | English source | Simplified Chinese |
| --- | --- | --- |
| Chat replies | `messages` in `i18n/en-US.json` | `messages` in `i18n/zh-CN.json` |
| Command descriptions | SDK `.Description(...)` in `routes.go` | `commands` in `zh-CN.json`, keyed by primary command name |
| Configuration descriptions and hints | `description` and `hint` in `plugin_config_schema.json` | `config` in `zh-CN.json`, keyed by configuration field |
| Plugin description | `metadata.description` in the English catalog | `metadata.description` in the Chinese catalog |

The static description in `plugin.yaml` uses Chinese / English. Keep message parameters, command names, aliases, and configuration keys in sync, then run the matching CLI's validation and offline-load checks.
