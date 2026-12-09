[English](README.md) · 简体中文

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/logo-dark.svg">
    <img src="logo.svg" alt="GitHub Cards" width="104" height="104">
  </picture>
</p>

<h1 align="center">GitHub Cards for AlonaBot</h1>

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-github-cards/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-github-cards/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue?style=flat-square" alt="AGPL-3.0"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot-v0.6.0-22B8CF?style=flat-square" alt="AlonaBot Core v0.6.0"></a>
</p>

<p align="center">发出 GitHub 链接，直接在聊天里看卡片。<br>也能查仓库、订阅更新。</p>

<p align="center">
  <a href="#install">安装</a> ·
  <a href="#commands">命令</a> ·
  <a href="#notifications">订阅通知</a> ·
  <a href="CONTRIBUTING.zh-CN.md">参与贡献</a>
</p>

<a id="install"></a>

## 安装

GitHub Cards 0.2.0 需要 **AlonaBot Core v0.6.0**。

> 从 v0.1.3 升级？先停止 Core、备份完整数据目录，再按[升级与回退](docs/agent/releasing.md#upgrade-013)操作。

有兼容的发行包时，可通过 CLI 安装：

```fish
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

从源码安装时，先[打包](docs/agent/releasing.md#package-local)，再在 WebUI 导入。

确认来源并完成安装后，在 WebUI 启用插件，允许对应的 Adapter 实例和会话。发送 `https://github.com/AlonaBot/AlonaBot` 试试卡片。

<a id="commands"></a>

## 使用

示例使用 `/` 前缀。查询与订阅面向公开仓库。命令说明、聊天提示和配置文案支持中英文。

| 命令示例 | 效果 |
| --- | --- |
| `/ghlink off` 或 `/ghlink on` | 关闭或开启当前会话的自动卡片。 |
| `/ghdefault owner/repo` | 设置默认仓库，省略仓库时查看当前值。别名：`/ghdef`。 |
| `/ghissue owner/repo#123` | 查询 Issue。别名：`/ghis`。 |
| `/ghpr owner/repo 123` | 查询 PR。 |
| `/ghreadme owner/repo` | 查看 README 图片，渲染失败时发全文。 |
| `/ghlimit` | 查看 GitHub API 剩余限额和重置时间。别名：`/ghrate`。 |
| `/ghsub owner/repo main issues,commits` | 订阅更新，并将该仓库设为默认。 |
| `/ghlist` | 查看当前会话的订阅。 |
| `/ghunsub owner/repo main issues,commits` | 按原条件取消订阅；省略全部参数会取消本会话的所有订阅。 |

会话有默认仓库或仅订阅了一个仓库时，查询 Issue 和 PR 可以只填编号。

<a id="notifications"></a>

## 配置通知

**轮询**默认每 30 分钟检查新建 Issue、PR、提交和新发布的版本，可在 WebUI 调整 `check_interval`（最短 1 分钟）。如需评论、审查、Star 或较早创建后来才推送的提交，请用 Webhook。

<details>
<summary>配置签名 Webhook 与事件筛选</summary>

1. 在插件中填写 `webhook_secret`，开启 `enable_webhook`，保存并重载。Webhook 会取代轮询。
2. 在 GitHub 仓库的 **Settings → Webhooks** 填写下面的回调地址，选择 `application/json`，使用相同密钥。
3. 勾选需要的 GitHub 事件，并把对应的筛选名传给 `/ghsub`。

```text
https://<AlonaBot 域名>/plugins/alonabot-plugin-github-cards/github/webhook
```

| GitHub 事件 | 订阅筛选名 |
| --- | --- |
| Issues / Issue comments | `issues` / `issue_comment` |
| Pull requests / Reviews / Review comments / Review threads | `prs` / `pull_request_review` / `pull_request_review_comment` / `pull_request_review_thread` |
| Pushes / Commit comments | `commits` / `commit_comment` |
| Discussions / Discussion comments | `discussion` / `discussion_comment` |
| Releases / Forks / Stars / Branch or tag creation | `releases` / `fork` / `star` / `create` |

分支条件只筛选带分支的投递，仓库级事件按事件条件匹配。新订阅和切回轮询时均从当前时间开始检查。

</details>

## 开发

[维护文档](docs/agent/index.md) · [架构](ARCHITECTURE.md)

## 来源

- 移植自 Soulter 的 [GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131)，沿用 [AGPL-3.0](LICENSE)。
- README 渲染使用 [Noto Sans CJK SC](https://github.com/notofonts/noto-cjk/tree/Sans2.004)（© 2014–2021 Adobe，[SIL Open Font License](internal/render/fonts/OFL.txt)）。
- 标志使用 [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg)。
