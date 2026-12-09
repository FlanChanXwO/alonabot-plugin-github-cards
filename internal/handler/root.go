// Package handler 装配 GitHub Cards 的聊天命令和链接响应。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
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

// 交互处理器在此装配一次，共享同一个 GitHub 客户端和存储。
var (
	githubClient         = github.Shared()
	dataStore            = store.Shared()
	cards                = card.Handler{Store: dataStore}
	chatCommands         = chat.Handler{API: githubClient, Store: dataStore}
	repoCommands         = repo.Handler{API: githubClient, Store: dataStore}
	subscriptionCommands = subscription.Handler{API: githubClient, Store: dataStore}
)

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(cards.AllowCard).Handle(cards.Card)
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").
		Args("state").Optional("state").Handle(chatCommands.Link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").
		Args("repository").Optional("repository").Handle(chatCommands.DefaultRepo)
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").
		Args("reference", "number").Optional("reference").Optional("number").Handle(repoCommands.Issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").
		Args("reference", "number").Optional("reference").Optional("number").Handle(repoCommands.Pr)
	p.Command("ghreadme").Description("Read a repository README").
		Args("repository").Optional("repository").Handle(repoCommands.Readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(repoCommands.Limit)
	p.Command("ghsub").Description("Subscribe to GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(subscriptionCommands.Subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(subscriptionCommands.Unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(subscriptionCommands.List)
}
