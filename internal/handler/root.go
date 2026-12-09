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

// path 描述一条交互路由的值、类型与响应处理方法。
type path struct {
	value       string
	pathType    PathType
	alias       []string // 每个元素分别作为一个独立别名。
	description string
	rule        sdk.Rule // 链接匹配后决定是否执行预览。
	handle      any      // 命令的注册回调，或 SDK 正则处理方法。
}

// paths 按顺序声明链接正则和聊天命令。
var paths = []path{
	{value: githubLinkPattern, pathType: REGEX, rule: cards.AllowCard, handle: cards.Card},
	{value: "ghlink", pathType: COMMAND, description: "Turn automatic GitHub cards on or off", handle: func(command *sdk.CommandBuilder) {
		command.Args("state").Optional("state").Handle(chatCommands.Link)
	}},
	{value: "ghdefault", pathType: COMMAND, alias: []string{"ghdef"}, description: "Set or show the default repository", handle: func(command *sdk.CommandBuilder) {
		command.Args("repository").Optional("repository").Handle(chatCommands.DefaultRepo)
	}},
	{value: "ghissue", pathType: COMMAND, alias: []string{"ghis"}, description: "Look up a GitHub Issue", handle: func(command *sdk.CommandBuilder) {
		command.Args("reference", "number").Optional("reference").Optional("number").Handle(repoCommands.Issue)
	}},
	{value: "ghpr", pathType: COMMAND, description: "Look up a GitHub pull request", handle: func(command *sdk.CommandBuilder) {
		command.Args("reference", "number").Optional("reference").Optional("number").Handle(repoCommands.Pr)
	}},
	{value: "ghreadme", pathType: COMMAND, description: "Read a repository README", handle: func(command *sdk.CommandBuilder) {
		command.Args("repository").Optional("repository").Handle(repoCommands.Readme)
	}},
	{value: "ghlimit", pathType: COMMAND, alias: []string{"ghrate"}, description: "Show GitHub API rate limits", handle: func(command *sdk.CommandBuilder) {
		command.Handle(repoCommands.Limit)
	}},
	{value: "ghsub", pathType: COMMAND, description: "Subscribe to GitHub updates", handle: func(command *sdk.CommandBuilder) {
		command.Args("repository", "branch_or_events", "events").Optional("repository").Optional("branch_or_events").Optional("events").Handle(subscriptionCommands.Subscribe)
	}},
	{value: "ghunsub", pathType: COMMAND, description: "Unsubscribe from GitHub updates", handle: func(command *sdk.CommandBuilder) {
		command.Args("repository", "branch_or_events", "events").Optional("repository").Optional("branch_or_events").Optional("events").Handle(subscriptionCommands.Unsubscribe)
	}},
	{value: "ghlist", pathType: COMMAND, description: "List GitHub subscriptions", handle: func(command *sdk.CommandBuilder) {
		command.Handle(subscriptionCommands.List)
	}},
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, route := range paths {
		switch route.pathType {
		case COMMAND:
			command := p.Command(route.value).Menu().Description(route.description)
			for _, alias := range route.alias {
				command.Alias(alias)
			}
			route.handle.(func(*sdk.CommandBuilder))(command)
		case REGEX:
			regex := p.Regex(route.value)
			if route.rule != nil {
				regex.Rule(route.rule)
			}
			regex.Handle(route.handle.(func(*sdk.RegexContext) error))
		}
	}
}
