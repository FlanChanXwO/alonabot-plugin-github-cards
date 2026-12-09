# GitHub Cards for AlonaBot

<img src="logo.svg" width="96" height="96" alt="GitHub Cards logo">

[中文文档、命令与 Webhook 配置](README.zh-CN.md)

Paste a GitHub repository, issue, or pull request link to get its original GitHub OpenGraph card. Look up details with `/ghissue`, `/ghpr` and `/ghreadme`, or use `/ghsub` to get updates in the current chat through polling or signed webhooks.

Install on AlonaBot 0.5.0:

```sh
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

Ported from [Soulter's GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131), under AGPL-3.0. Noto Sans CJK SC is distributed under its [SIL Open Font License](internal/githubcards/fonts/OFL.txt).

## Development

Generated from FlanChanXwO/alonabot-plugin-template and organized like the RSS plugin. SDK updates use `@latest` in CI and release builds; build the CLI from the resolved SDK.

[Usage](docs/usage.md) · [Development](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/coding-standards.md) · [Contributing](CONTRIBUTING.md)

Logo: [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg), with default dimensions set to 512 × 512.
