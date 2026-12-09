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
	alias       string
	description string
	rule        sdk.Rule // 链接匹配后决定是否执行预览。
	handle      any      // 命令绑定或正则处理方法。
}

// commandHandler 将命令处理方法和可省略的位置参数放在同一条声明中。
type commandHandler struct {
	method   any      // 交给 SDK 校验签名的处理方法。
	optional []string // 可省略的参数名，顺序与方法签名一致。
}

// paths 按顺序声明链接正则和聊天命令。
var paths = []path{
	{value: githubLinkPattern, pathType: REGEX, rule: cards.AllowCard, handle: cards.Card},
	{value: "ghlink", pathType: COMMAND, description: "Turn automatic GitHub cards on or off", handle: commandHandler{method: chatCommands.Link, optional: []string{"state"}}},
	{value: "ghdefault", pathType: COMMAND, alias: "ghdef", description: "Set or show the default repository", handle: commandHandler{method: chatCommands.DefaultRepo, optional: []string{"repository"}}},
	{value: "ghissue", pathType: COMMAND, alias: "ghis", description: "Look up a GitHub Issue", handle: commandHandler{method: repoCommands.Issue, optional: []string{"reference", "number"}}},
	{value: "ghpr", pathType: COMMAND, description: "Look up a GitHub pull request", handle: commandHandler{method: repoCommands.Pr, optional: []string{"reference", "number"}}},
	{value: "ghreadme", pathType: COMMAND, description: "Read a repository README", handle: commandHandler{method: repoCommands.Readme, optional: []string{"repository"}}},
	{value: "ghlimit", pathType: COMMAND, alias: "ghrate", description: "Show GitHub API rate limits", handle: commandHandler{method: repoCommands.Limit}},
	{value: "ghsub", pathType: COMMAND, description: "Subscribe to GitHub updates", handle: commandHandler{method: subscriptionCommands.Subscribe, optional: []string{"repository", "branch_or_events", "events"}}},
	{value: "ghunsub", pathType: COMMAND, description: "Unsubscribe from GitHub updates", handle: commandHandler{method: subscriptionCommands.Unsubscribe, optional: []string{"repository", "branch_or_events", "events"}}},
	{value: "ghlist", pathType: COMMAND, description: "List GitHub subscriptions", handle: commandHandler{method: subscriptionCommands.List}},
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
			if route.alias != "" {
				command.Alias(route.alias)
			}
			handler := route.handle.(commandHandler)
			if names := handler.optional; len(names) != 0 {
				command.Args(names...)
				for _, name := range names {
					command.Optional(name)
				}
			}
			command.Handle(handler.method)
		case REGEX:
			regex := p.Regex(route.value)
			if route.rule != nil {
				regex.Rule(route.rule)
			}
			regex.Handle(route.handle.(func(*sdk.RegexContext) error))
		}
	}
}
