English · [简体中文](README.zh-CN.md)

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img src="logo.svg" alt="GitHub Cards" width="104" height="104">
  </picture>
</p>

<h1 align="center">GitHub Cards for AlonaBot</h1>

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-github-cards/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-github-cards/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/AlonaBot-v0.6.0-22B8CF?style=flat-square" alt="AlonaBot v0.6.0"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue?style=flat-square" alt="AGPL-3.0"></a>
</p>

<p align="center">Paste a GitHub link. Get a card in the chat.<br>Look up repository details or subscribe to updates without leaving the conversation.</p>

<p align="center">
  <a href="docs/usage.md">Usage</a> ·
  <a href="docs/usage.md#notifications">Notifications</a> ·
  <a href="docs/agent/development.en-US.md">Development</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

## Try it

[Install GitHub Cards](docs/usage.md#install) on AlonaBot Core v0.6.0, then paste a repository, Issue, or pull request link:

```text
https://github.com/AlonaBot/AlonaBot
```

- **Preview** a GitHub link with its OpenGraph card.
- **Look up** an Issue, PR, or README with `/ghissue`, `/ghpr`, or `/ghreadme`.
- **Subscribe** with `/ghsub`. Choose polling or signed webhooks for delivery.

## Where to look next

| What you want to do | Start here |
| --- | --- |
| Find a command or set up notifications | [Usage guide](docs/usage.md) |
| Upgrade an installation from v0.1.3 | [Upgrade and recovery](docs/usage.md#upgrade-013) |
| Build, test, or package the plugin | [Development](docs/agent/development.en-US.md) · [Releasing](docs/agent/releasing.en-US.md) |
| Understand how the plugin is organized | [Architecture](ARCHITECTURE.md) · [Maintainer index](docs/agent/index.md) |

## Credits

- Ported from Soulter's [GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131). See the [AGPL-3.0 license](LICENSE).
- README rendering uses [Noto Sans CJK SC](https://github.com/notofonts/noto-cjk/tree/Sans2.004) (© 2014–2021 Adobe, [SIL Open Font License](internal/render/fonts/OFL.txt)).
- The logo uses the [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg).
