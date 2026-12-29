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
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.5"></a>
  <a href="#install"><img src="https://img.shields.io/badge/AlonaBot%20Protocol-3.0-22B8CF?style=flat-square" alt="AlonaBot component protocol 3.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-github-cards/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-github-cards.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

<p align="center">
  <a href="#install">Install</a> ·
  <a href="#commands">Commands</a> ·
  <a href="#notifications">Notifications</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

## Source install

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

```fish
alonabot plugin install --source FlanChanXwO/alonabot-plugin-github-cards
```

To install from source, [build an archive](docs/development/releasing.md#package-local) and import it in WebUI.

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

</details>
