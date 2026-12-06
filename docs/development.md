# Develop GitHub Cards

Use Go 1.27.3 managed by asdf. Initialize the personal-template submodule when cloning:

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-github-cards.git
cd alonabot-plugin-github-cards
go get github.com/AlonaBot/AlonaBot@latest
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --data-dir ./data
```

For an existing checkout, run git submodule update --init --recursive. The .shared/plugin-template submodule pins the shared skills; .agents/skills is a relative symlink. Review and commit submodule updates. CI initializes it automatically.

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
```

Public-entry integration tests protect behavior and persisted state. Keep focused local probes in ignored *_local_test.go files. CI builds five platforms. Maintain SDK transitive requirements with go mod tidy. Live-platform checks need a separate test account.
