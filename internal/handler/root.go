// Package handler 装配 GitHub Cards 的聊天命令和链接响应。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/card"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/chat"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/repo"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscription"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

const (
	githubLinkPattern = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`
	linkRouteID       = "message.created" // 保留已有响应器的配置标识。
)

// Handlers 保存每个插件实例注册的交互处理器，以便启动时注入依赖。
type Handlers struct {
	card         card.Handler         // GitHub 链接预览。
	chat         chat.Handler         // 会话设置命令。
	repo         repo.Handler         // 仓库查询命令。
	subscription subscription.Handler // 订阅管理命令。
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
//
// 返回供启动回调注入依赖的处理器集合。
func Register(p *sdk.Plugin) *Handlers {
	h := &Handlers{}
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(h.card.AllowCard).Handle(h.card.Card)
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").
		Args("state").Optional("state").Handle(h.chat.Link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").
		Args("repository").Optional("repository").Handle(h.chat.DefaultRepo)
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.repo.Issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.repo.Pr)
	p.Command("ghreadme").Description("Read a repository README").
		Args("repository").Optional("repository").Handle(h.repo.Readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(h.repo.Limit)
	p.Command("ghsub").Description("Subscribe to GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.subscription.Subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.subscription.Unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(h.subscription.List)
	return h
}

// Start 将启动配置、GitHub 客户端和存储注入已注册的交互处理器。
//
// 参数：
//   - cfg：本实例的启动配置。
//   - api：已初始化的 GitHub 客户端。
//   - data：SDK 托管的插件存储。
func (h *Handlers) Start(cfg config.Config, api *github.Client, data *store.Store) {
	h.card = card.Handler{Store: data, DefaultEnabled: cfg.AutoResolveLinks}
	h.chat = chat.Handler{API: api, Store: data}
	h.repo = repo.Handler{API: api, Store: data}
	h.subscription = subscription.Handler{API: api, Store: data, WebhookEnabled: cfg.WebhookEnabled}
}
