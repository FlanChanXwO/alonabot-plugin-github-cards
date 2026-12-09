# Contribute to GitHub Cards

English · [简体中文](CONTRIBUTING.zh-CN.md)

## Start a change

Start from the latest `main` in a separate worktree. For larger behavior or data changes, open an issue with the use case and expected result. Explain the need and alternatives before asking the maintainer to approve a new dependency.

See [Development](docs/agent/development.md) for tools and verification, and [Coding standards](docs/agent/coding-standards.md) for code and test conventions. The maintainer docs and commit messages use Simplified Chinese. Preserve other contributors' work.

## Send it for review

- Target `main` and keep each PR focused. Use `type/scope: 中文摘要` for the title, such as `fix/config: 修复配置读取`.
- Fill in the [PR template](.github/PULL_REQUEST_TEMPLATE.md) with the checks actually run and any compatibility impact. When behavior changes, update the relevant instructions in both READMEs, the translations, and `changelog/<version>/{en-US,zh-CN}.md`.
- Verify checks on the current head before merging. Commits, pushes, merges, and [releases](docs/agent/releasing.md) follow the maintainer's explicit authorization.

## Report an issue

Include the plugin version, Core version, OS, and steps to reproduce. Redact logs and configuration. Use [private reporting](https://github.com/AlonaBot/AlonaBot/security/advisories/new) for AlonaBot security issues.

This repository uses [AGPL-3.0](LICENSE). Retain third-party copyright and license notices.
