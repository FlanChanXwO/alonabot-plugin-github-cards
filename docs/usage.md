# Using GitHub Cards

English · [简体中文](usage.zh-CN.md)

[Install](#install) · [Commands](#commands) · [Notifications](#notifications) · [Upgrade and recovery](#upgrade-013)

<a id="install"></a>

## Install and paste a link

GitHub Cards 0.2.0 requires **AlonaBot Core v0.6.0** (component protocol 2). If you already run v0.1.3, read the [upgrade notes](#upgrade-013) first.

To build from source, follow the [development guide](agent/development.en-US.md#prepare) to set up Go and a matching CLI. Then run this from the plugin directory:

```fish
alonabot pack .
```

Start Core and upload the appropriate archive from `bin/` in WebUI, or run `alonabot install path/to/archive.tar.gz`. When a packaged release is available, you can also install from GitHub:

```fish
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

Confirm the source, enable the plugin, and allow the Adapter instance and conversation in WebUI. Then paste a GitHub repository, Issue, or PR link. See the [AlonaBot documentation](https://alonabot.github.io/en/) for Core setup and permissions.

<a id="commands"></a>

## Commands

Examples use the `/` prefix. Use your configured prefix if it differs. Queries and subscriptions work with public repositories.

Command descriptions and replies use the language supplied by AlonaBot. Configuration descriptions and hints follow the WebUI language. Both support Simplified Chinese and English.

### Preview and look up

| Example | Result |
| --- | --- |
| `/ghlink off` or `/ghlink on` | Turn previews off or on for the conversation. The plugin's `auto_resolve_links` setting defaults to on. |
| `/ghdefault owner/repo` | Set the default repository, or omit the repository to see the current one. Alias: `/ghdef`. |
| `/ghissue owner/repo#123` | Look up an Issue. Alias: `/ghis`. |
| `/ghpr owner/repo 123` | Look up a PR. |
| `/ghreadme owner/repo` | Get the README as images, or as full text if rendering or image preparation fails. |
| `/ghlimit` | See remaining GitHub API requests and reset times. Alias: `/ghrate`. |

For an Issue or PR number without a repository, GitHub Cards uses the default repository or, if none is set, the conversation's only subscribed repository.

### Manage subscriptions

| Example | Result |
| --- | --- |
| `/ghsub owner/repo main issues,commits` | Subscribe to updates. `/ghsub owner/repo/main issues,commits` works too. A new subscription also sets the conversation's default repository. |
| `/ghlist` | List the conversation's subscriptions. |
| `/ghunsub owner/repo main issues,commits` | Unsubscribe using the original filter, or omit every argument to remove all subscriptions in the conversation. |

<a id="notifications"></a>

## Choose how to receive updates

| Mode | When to use it |
| --- | --- |
| **Polling** (default) | Check public repositories without exposing a callback endpoint. |
| **Webhook** | Receive events from GitHub, including comments, reviews, and stars. |

### Polling

Set `check_interval` in WebUI. The default is **30 minutes** and the minimum is one minute. Polling checks for newly created `issues`, `prs`, and `commits`, and newly published `releases`. Branch filters apply to commits. Polling uses commit creation time; use Webhook mode for older commits pushed later.

A subscription starts from the current time, as does polling when you switch back from Webhook mode. Optionally set the `github_token` Secret field for a higher public GitHub API limit.

### Webhook

1. Set `webhook_secret` in the plugin, turn on `enable_webhook`, save, and reload. Webhook mode replaces polling.
2. In the repository's **Settings → Webhooks**, set **Content type** to `application/json` and enter the same secret.
3. Use the HTTPS callback URL below and select only the events you need.

```text
https://<AlonaBot domain>/plugins/alonabot-plugin-github-cards/github/webhook
```

Branch filters apply to deliveries with a branch; repository-wide events remain eligible. In polling mode, the subscription list labels events that require a webhook.

<details>
<summary>GitHub events and subscription filters</summary>

| GitHub webhook event | Filter |
| --- | --- |
| Issues / Issue comments | `issues` / `issue_comment` |
| Pull requests / Pull request reviews | `prs` / `pull_request_review` |
| Pull request review comments / threads | `pull_request_review_comment` / `pull_request_review_thread` |
| Commit comments / Pushes | `commit_comment` / `commits` |
| Discussions / Discussion comments | `discussion` / `discussion_comment` |
| Releases / Forks / Stars | `releases` / `fork` / `star` |
| Branch or tag creation | `create` |

</details>

See the [configuration schema](../plugin_config_schema.json) for the full field definitions.

<a id="upgrade-013"></a>

## Upgrade from v0.1.3 or roll back

Stop Core and back up the entire data directory before upgrading Core and GitHub Cards together. To roll back, restore the old binaries and the pre-upgrade data directory.

- **Recognized conversations:** OneBot11 and QQ keys are migrated across four tables. Settings, cursors, delivered IDs, and queued messages are preserved.
- **Unknown conversation types:** Some legacy addresses, such as some Telegram conversations, are retained with a `!legacy:` prefix. Deliveries stay paused and the records are absent from the new conversation's `/ghlist`. Subscribing again receives new events only.
- **Recover old state:** Confirm the original target from trusted Core conversation records, then verify the mapping against an offline database copy. An ID alone is insufficient to identify a chat type or Adapter instance.
