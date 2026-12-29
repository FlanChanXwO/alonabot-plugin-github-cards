# Contribute to GitHub Cards

English · [简体中文](CONTRIBUTING.zh-CN.md)

## Start a change

Start from the latest `main` in a separate worktree. For larger behavior or data changes, open an issue with the use case and expected result. Explain the need and alternatives before asking the maintainer to approve a new dependency.

See [Development](docs/development/README.md) for tools and verification, and [Coding standards](docs/standards/README.md) for code and test conventions. Maintainer docs use Simplified Chinese. Preserve other contributors' work.

## Send it for review

Commit messages, PR titles, and squash merge messages follow Conventional Commits.

- **Titles:** Use `type(scope): 中文摘要`, such as `fix(config): 修复配置读取`. Use `feat`, `fix`, `docs`, `refactor`, `test`, `ci`, `build`, `chore`, `perf`, `revert`, or `style`. The scope names the affected module and uses lowercase English letters or digits, optionally joined by hyphens. Describe the technical change in Simplified Chinese. Explain the reason in the body when needed, and omit task numbers, model names, and tool attribution.
- **Breaking changes:** Use `type(scope)!: 中文摘要` and add a separate `BREAKING CHANGE: 具体影响及迁移方式` line to the body explaining the impact and migration. In a PR, put that line under Compatibility and risks.
- **Open a PR:** Keep each PR focused and target `main`. Use the [PR template](.github/PULL_REQUEST_TEMPLATE.md) to explain why, record the checks you ran and any compatibility impact, and complete the checklist. Use `Closes #number` to link an issue. When behavior changes, update the relevant instructions in both READMEs, the translations, and `changelog/<version>/{en-US,zh-CN}.md`.
- **Merge:** [PR metadata](.github/workflows/pr-metadata.yml) checks open, non-draft PR titles and bodies and each commit added relative to the base. After checks on the current head and maintainer review pass, validate the final squash message with `go run github.com/AlonaBot/AlonaBot/scripts/commitcheck <message-file>`, then squash-merge and verify the resulting commit on `main`. Commits, pushes, merges, and [releases](docs/development/releasing.md) follow the maintainer's explicit authorization.

To enable local commit message validation, run `git config --local core.hooksPath scripts/hooks` from the repository root. This setting applies to this repository and its linked worktrees and overrides the global `hooksPath`.

## Report an issue

Include the plugin version, Core version, OS, and steps to reproduce. Redact logs and configuration. Use [private reporting](https://github.com/AlonaBot/AlonaBot/security/advisories/new) for AlonaBot security issues.

This repository uses [AGPL-3.0](LICENSE). Retain third-party copyright and license notices.
