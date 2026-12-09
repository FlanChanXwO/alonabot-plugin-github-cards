// Package handler 装配 GitHub Cards 的聊天命令和链接响应。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/card"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/chat"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/repo"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscription"
)

const githubLinkPattern = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`

// 各处理器负责获取自身依赖，根入口只管理交互路由。
var (
	cards                = card.New()
	chatCommands         = chat.New()
	repoCommands         = repo.New()
	subscriptionCommands = subscription.New()
)

// PathType 区分聊天命令与正则路由。
type PathType string

const (
	// COMMAND 标记由命令名触发的路由。
	COMMAND = PathType("command")
	// REGEX 标记由文本正则触发的路由。
	REGEX = PathType("regex")
)

// path 将路由类型与对应的 SDK 注册函数放在一起。
type path struct {
	pathType PathType
	register func(*sdk.Plugin) // 直接调用对应的 SDK 构建器。
}

// paths 按顺序声明链接正则和聊天命令。
var paths = []path{
	{pathType: REGEX, register: func(p *sdk.Plugin) {
		p.Regex(githubLinkPattern).Rule(cards.AllowCard).Handle(cards.Card)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghlink").
			Menu().
			Description("Turn automatic GitHub cards on or off").
			Args("state").
			Optional("state").
			Handle(chatCommands.Link)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghdefault").
			Menu().
			Description("Set or show the default repository").
			Alias("ghdef").
			Args("repository").
			Optional("repository").
			Handle(chatCommands.DefaultRepo)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghissue").
			Menu().
			Description("Look up a GitHub Issue").
			Alias("ghis").
			Args("reference", "number").
			Optional("reference").
			Optional("number").
			Handle(repoCommands.Issue)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghpr").
			Menu().
			Description("Look up a GitHub pull request").
			Args("reference", "number").
			Optional("reference").
			Optional("number").
			Handle(repoCommands.Pr)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghreadme").
			Menu().
			Description("Read a repository README").
			Args("repository").
			Optional("repository").
			Handle(repoCommands.Readme)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghlimit").
			Menu().
			Description("Show GitHub API rate limits").
			Alias("ghrate").
			Handle(repoCommands.Limit)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghsub").
			Menu().
			Description("Subscribe to GitHub updates").
			Args("repository", "branch_or_events", "events").
			Optional("repository").
			Optional("branch_or_events").
			Optional("events").
			Handle(subscriptionCommands.Subscribe)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghunsub").
			Menu().
			Description("Unsubscribe from GitHub updates").
			Args("repository", "branch_or_events", "events").
			Optional("repository").
			Optional("branch_or_events").
			Optional("events").
			Handle(subscriptionCommands.Unsubscribe)
	}},
	{pathType: COMMAND, register: func(p *sdk.Plugin) {
		p.Command("ghlist").
			Menu().
			Description("List GitHub subscriptions").
			Handle(subscriptionCommands.List)
	}},
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, route := range paths {
		route.register(p)
	}
}
