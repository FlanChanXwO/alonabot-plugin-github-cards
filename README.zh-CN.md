[English](README.md) · 简体中文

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

<p align="center">发出 GitHub 链接，直接在聊天里看卡片。<br>查仓库、看详情、订阅更新，无需离开会话。</p>

<p align="center">
  <a href="docs/usage.zh-CN.md">使用指南</a> ·
  <a href="docs/usage.zh-CN.md#notifications">通知配置</a> ·
  <a href="docs/agent/development.md">源码开发</a> ·
  <a href="CONTRIBUTING.zh-CN.md">参与贡献</a>
</p>

## 试一下

在 AlonaBot Core v0.6.0 上[安装 GitHub Cards](docs/usage.zh-CN.md#install)，然后发一条仓库、Issue 或 PR 链接：

```text
https://github.com/AlonaBot/AlonaBot
```

- **看预览**：机器人自动发送 GitHub OpenGraph 卡片。
- **查详情**：用 `/ghissue`、`/ghpr` 或 `/ghreadme` 查询仓库内容。
- **收更新**：用 `/ghsub` 订阅；通知可选择轮询或签名 Webhook。

## 接下来

| 你想做什么 | 从这里开始 |
| --- | --- |
| 查命令或配置通知 | [使用指南](docs/usage.zh-CN.md) |
| 从 v0.1.3 升级 | [升级与回退](docs/usage.zh-CN.md#upgrade-013) |
| 构建、验证或打包插件 | [源码开发](docs/agent/development.md) · [发行维护](docs/agent/releasing.md) |
| 了解插件结构 | [架构](ARCHITECTURE.md) · [维护文档索引](docs/agent/index.md) |

## 来源

- 移植自 Soulter 的 [GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131)，沿用 [AGPL-3.0](LICENSE)。
- README 渲染使用 [Noto Sans CJK SC](https://github.com/notofonts/noto-cjk/tree/Sans2.004)（© 2014–2021 Adobe，[SIL Open Font License](internal/render/fonts/OFL.txt)）。
- 标志使用 [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg)。
