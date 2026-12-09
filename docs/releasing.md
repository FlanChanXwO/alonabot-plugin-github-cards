# Package and release your plugin

[简体中文](releasing.zh-CN.md)

After the [development setup](development.md), verify and package a local archive:

```fish
go build ./...
go vet ./...
go test ./...
alonabot check .
alonabot test .
alonabot pack . --target linux/amd64 --out bin
```

The template supports linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and windows/amd64. Archives include the plugin manifest, executable, resources and `LICENSE`. Keep the copyright holder and year accurate.

## Prepare a version

1. Finish the [rename checklist](development.md), particularly `plugin.yaml` identity and `source: github.com/<owner>/<repo>`.
2. Set `plugin.yaml` version (initial example: `0.1.0`). Add matching `changelog/<version>/en-US.md` and `zh-CN.md` files describing real changes. Replace the sample entries before the first release. Use one version heading, then change-category headings. Follow the [Core changelog convention](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.md); put PR links at the end of entries and describe user actions when needed.
3. Have the change reviewed and merged through the [contribution workflow](../CONTRIBUTING.md). Enable GitHub Actions and allow the Release job to write repository contents.
4. With maintainer authorization, create and push the matching tag from the release commit:

```fish
git tag v0.1.0
git push origin v0.1.0
```

## Automated publishing

Pushing a `v*` tag triggers [.github/workflows/release.yml](../.github/workflows/release.yml). It uses the SDK pinned in `go.mod`, builds a matching CLI, runs tests, vet and `alonabot check .`, then calls [scripts/release.sh](../scripts/release.sh):

```fish
bash scripts/release.sh v0.1.0 FlanChanXwO/alonabot-plugin-github-cards
```

The script checks the tag/version, source/repository and both changelog files, rebuilds `dist/`, packages all five targets, and verifies each archive's `LICENSE`. It writes `dist/notes.md` under `## English` and `## 简体中文`, removes the first version heading, normalizes category headings to `###` and preserves fenced code. The workflow publishes the archives and notes as a GitHub Release. Source downloads are supplied by GitHub.

Before retrying a failed release, read the first error and correct its cause. Build and test against the SDK recorded in the tagged commit.

General installation and component development are documented on the [documentation site](https://alonabot.github.io/). Cross-component changes should be coordinated with Core maintainers and included in their integration validation.

## Upgrading from 0.1.3

Stop Core and back up the complete data directory before upgrading Core and GitHub Cards together. Version 0.2.0 uses protocol 2 and is not for Core 0.5.0. To return to the old stack, restore the pre-upgrade data directory as well as the old binaries.

The plugin rewrites known OneBot11 and QQ chat addresses in all four tables without changing settings, cursors, delivery IDs, or queued messages. Addresses whose chat type is not encoded in the old SID (such as Telegram) are retained with a `!legacy:` marker. They are paused and do not appear in the new chat's `/ghlist`. Recreate a subscription in the intended chat to start receiving **new** events there; this does not replay the old queue or recover its cursor. To recover the exact old state, identify the original destination from a trusted Core chat record before mapping it in an offline database copy. Never infer the type or instance from an unverified ID.
