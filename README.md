English · [简体中文](README.zh-CN.md)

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

<p align="center">Paste a GitHub link to see its card in chat.<br>Look up repositories and subscribe to updates.</p>

<p align="center">
  <a href="#install">Install</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#notifications">Notifications</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

## Install

GitHub Cards 0.2.0 requires **AlonaBot Core v0.6.0**.

> Upgrading from v0.1.3? Stop Core and back up the entire data directory first. To roll back, restore the old binaries and that backup. See the [migration notes (Chinese)](docs/agent/releasing.md#upgrade-013).

If a compatible release is available, install it with:

```fish
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

To install from source, [build an archive](docs/agent/releasing.md#package-local) and import it in WebUI.

Once you've confirmed the source and installed the plugin, enable it in WebUI and allow the Adapter instance and conversation. To try a card, paste `https://github.com/AlonaBot/AlonaBot`.

## Commands

Examples use the `/` prefix. Queries and subscriptions work with public repositories. Command descriptions, chat replies, and configuration text are available in English and Simplified Chinese.

| Example | Result |
| --- | --- |
| `/ghlink off` or `/ghlink on` | Turn automatic cards off or on for this conversation. |
| `/ghdefault owner/repo` | Set the default repository. Omit `owner/repo` to view it. Alias: `/ghdef`. |
| `/ghissue owner/repo#123` | Look up an Issue. Alias: `/ghis`. |
| `/ghpr owner/repo 123` | Look up a PR. |
| `/ghreadme owner/repo` | Read the README as images, or get the full text if rendering fails. |
| `/ghlimit` | Check the GitHub API quota and reset times. Alias: `/ghrate`. |
| `/ghsub owner/repo main issues,commits` | Subscribe to updates and set the default repository. |
| `/ghlist` | List subscriptions in this conversation. |
| `/ghunsub owner/repo main issues,commits` | Unsubscribe using the original filter. With no arguments, clears all subscriptions in this conversation. |

For Issue and PR lookups, you can enter just the number if the conversation has a default repository or subscribes to only one repository.

## Notifications

**Polling** checks for new Issues, PRs, commits, and releases every 30 minutes by default. Set `check_interval` in WebUI to change it (minimum 1 minute). For comments, reviews, stars, or old commits pushed later, use Webhook.

<details>
<summary>Set up a signed Webhook and choose events</summary>

1. Set `webhook_secret` in the plugin, turn on `enable_webhook`, then save and reload. This replaces polling.
2. In the GitHub repository's **Settings → Webhooks**, set the payload URL below, select `application/json`, and enter the same secret.
3. Select the GitHub events you want, then pass the corresponding filters to `/ghsub`.

```text
https://<AlonaBot domain>/plugins/alonabot-plugin-github-cards/github/webhook
```

| GitHub events | Subscription filters |
| --- | --- |
| Issues / Issue comments | `issues` / `issue_comment` |
| Pull requests / Reviews / Review comments / Review threads | `prs` / `pull_request_review` / `pull_request_review_comment` / `pull_request_review_thread` |
| Pushes / Commit comments | `commits` / `commit_comment` |
| Discussions / Discussion comments | `discussion` / `discussion_comment` |
| Releases / Forks / Stars / Branch or tag creation | `releases` / `fork` / `star` / `create` |

Branch filters apply to deliveries that include a branch; repository-wide events remain eligible. New subscriptions and a switch back to polling start from the current time.

</details>

## Development

[Maintainer docs (Chinese)](docs/agent/index.md) · [Architecture (Chinese)](ARCHITECTURE.md)

## Credits

- Ported from Soulter's [GitHub Cards for AstrBot](https://github.com/Soulter/astrbot_plugin_github_cards/tree/1ee29beafa7069b9fdf2602897344da07cbca131). See the [AGPL-3.0 license](LICENSE).
- README rendering uses [Noto Sans CJK SC](https://github.com/notofonts/noto-cjk/tree/Sans2.004) (© 2014–2021 Adobe, [SIL Open Font License](internal/render/fonts/OFL.txt)).
- The logo uses the [GitHub favicon](https://github.githubassets.com/favicons/favicon.svg).
