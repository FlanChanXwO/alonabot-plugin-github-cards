# 使用 GitHub Cards

[English](usage.md) · 简体中文

[安装](#install) · [命令](#commands) · [订阅通知](#notifications) · [升级与回退](#upgrade-013)

<a id="install"></a>

## 安装并试发链接

GitHub Cards 0.2.0 需要 **AlonaBot Core v0.6.0**（组件协议 2）。已有 v0.1.3 环境请先看[升级与回退](#upgrade-013)。

从源码构建时，按[源码开发](agent/development.md#prepare)准备 Go 和匹配的 CLI，再在插件根目录执行：

```fish
alonabot pack .
```

启动 Core 后，在 WebUI 导入 `bin/` 中适合目标系统的归档，或用 `alonabot install path/to/archive.tar.gz` 安装。已有正式发行包时，也可从 GitHub 来源安装：

```fish
alonabot install --source FlanChanXwO/alonabot-plugin-github-cards
```

确认来源，在 WebUI 启用插件并允许对应的 Adapter 实例和会话。发送一条 GitHub 仓库、Issue 或 PR 链接即可看到卡片。Core 的安装和权限设置见 [AlonaBot 文档](https://alonabot.github.io/)。

<a id="commands"></a>

## 在聊天里用命令

示例使用 `/` 前缀。如果你改过 AlonaBot 的命令前缀，请使用实际前缀。查询和订阅面向公开仓库。

命令说明和聊天提示沿用 AlonaBot 提供的语言。WebUI 的配置说明和提示按界面语言显示，支持简体中文和英文。

### 预览与查询

| 命令示例 | 效果 |
| --- | --- |
| `/ghlink off` 或 `/ghlink on` | 为当前会话关闭或开启链接预览。插件配置 `auto_resolve_links` 默认开启。 |
| `/ghdefault owner/repo` | 设置默认仓库；省略仓库时查看当前值。别名：`/ghdef`。 |
| `/ghissue owner/repo#123` | 查询 Issue。别名：`/ghis`。 |
| `/ghpr owner/repo 123` | 查询 PR。 |
| `/ghreadme owner/repo` | 发送 README 分页图片；渲染或准备图片失败时发送全文。 |
| `/ghlimit` | 查看 GitHub API 剩余次数和重置时间。别名：`/ghrate`。 |

Issue 和 PR 查询只填编号时，先用当前会话的默认仓库；没有默认值时，可用唯一的订阅仓库。

### 管理订阅

| 命令示例 | 效果 |
| --- | --- |
| `/ghsub owner/repo main issues,commits` | 订阅仓库更新；也可写成 `/ghsub owner/repo/main issues,commits`。新建订阅后，该仓库成为当前会话的默认仓库。 |
| `/ghlist` | 查看当前会话的订阅。 |
| `/ghunsub owner/repo main issues,commits` | 按订阅时的条件取消；省略全部参数时，取消当前会话的全部订阅。 |

<a id="notifications"></a>

## 选择通知方式

| 方式 | 适合的情况 |
| --- | --- |
| **轮询**（默认） | 每隔一段时间检查公开仓库，无需暴露回调地址。 |
| **Webhook** | 希望接收 GitHub 主动推送，或需要评论、审查、Star 等事件。 |

### 轮询

在 WebUI 的插件配置中设置 `check_interval`，默认 **30 分钟**，最短 1 分钟。轮询按时间窗口检查新建的 `issues`、`prs`、`commits` 和已发布的 `releases`。分支条件用于提交；轮询按提交创建时间检查，较早创建、随后推入分支的提交请用 Webhook。

订阅从当前时间开始；从 Webhook 切回轮询时也从当前时间检查。可在 Secret 字段 `github_token` 填写 GitHub 令牌以提高公开 API 限额。

### Webhook

1. 在插件中设置 `webhook_secret`，开启 `enable_webhook`，保存后重载。Webhook 生效后停止轮询。
2. 在目标仓库打开 **Settings → Webhooks**，将 **Content type** 设为 `application/json`，填写和插件相同的 Secret。
3. 使用下面的 HTTPS 回调地址。只选订阅所需的 GitHub 事件。

```text
https://<AlonaBot 域名>/plugins/alonabot-plugin-github-cards/github/webhook
```

分支条件用于带分支的投递；仓库级事件仍然有效。轮询模式下，订阅列表会标明仅 Webhook 可用的事件。

<details>
<summary>GitHub 事件与订阅筛选名</summary>

| GitHub Webhook 事件 | 筛选名 |
| --- | --- |
| Issues / Issue comments | `issues` / `issue_comment` |
| Pull requests / Pull request reviews | `prs` / `pull_request_review` |
| Pull request review comments / threads | `pull_request_review_comment` / `pull_request_review_thread` |
| Commit comments / Pushes | `commit_comment` / `commits` |
| Discussions / Discussion comments | `discussion` / `discussion_comment` |
| Releases / Forks / Stars | `releases` / `fork` / `star` |
| Branch or tag creation | `create` |

</details>

配置字段完整定义见[配置声明](../plugin_config_schema.json)。

<a id="upgrade-013"></a>

## 从 v0.1.3 升级与回退

先停止 Core 并备份完整数据目录，再配套升级 Core 与 GitHub Cards。回退时要同时恢复旧二进制和升级前的数据目录。

- **可识别的旧会话**：OneBot11 和 QQ 的会话键会在四张表中一并更新；设置、游标、已投递 ID 和待发消息保留。
- **无法确认类型的旧会话**：例如部分 Telegram 地址，原记录保留并标为 `!legacy:`，暂停投递，也不会出现在新会话的 `/ghlist` 中。在正确会话重新订阅只接收新事件。
- **要恢复旧状态**：先用可信的 Core 会话记录确认原目标，再在离线数据库副本中核对映射；不要仅凭 ID 猜测类型或实例。
