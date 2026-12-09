# GitHub Cards for AlonaBot

<img src="logo.svg" width="96" height="96" alt="GitHub Cards logo">

[中文文档、命令与 Webhook 配置](README.zh-CN.md)

Paste a GitHub repository, issue, or pull request link to get its original GitHub OpenGraph card. Look up details with `/ghissue`, `/ghpr` and `/ghreadme`, or use `/ghsub` to get updates in the current chat through polling or signed webhooks.

GitHub Cards 0.2.0 targets AlonaBot Core 0.6.0 (component protocol 2). On an existing installation, read the [upgrade notes](docs/agent/releasing.md#upgrade-013) before replacing the component.

```sh
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

Ported from [Soulter's GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131), under AGPL-3.0. Noto Sans CJK SC is distributed under its [SIL Open Font License](internal/render/fonts/OFL.txt).

## Development

Development, CI and packaging use the SDK pinned in `go.mod`. Build the CLI from that version.

[Usage](docs/agent/usage.md) · [Development](docs/agent/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/agent/coding-standards.md) · [Contributing](CONTRIBUTING.md)

Logo: [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg), with default dimensions set to 512 × 512.
