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
	githubClient         = github.Current()
	dataStore            = store.Current()
	cards                = card.Handler{Store: dataStore}
	chatCommands         = chat.Handler{API: githubClient, Store: dataStore}
	repoCommands         = repo.Handler{API: githubClient, Store: dataStore}
	subscriptionCommands = subscription.Handler{API: githubClient, Store: dataStore}
)

// commandSpec 定义一条位置参数命令的注册信息。
type commandSpec struct {
	name         string
	alias        string
	description  string
	optionalArgs []string // 按 SDK 绑定顺序列出可省略的位置参数。
	handle       any      // SDK 在注册时校验回调参数；表内使用具名处理器的方法值。
}

// commands 集中声明命令，增加同类命令时只添加一行。
var commands = []commandSpec{
	{name: "ghlink", description: "Turn automatic GitHub cards on or off", optionalArgs: []string{"state"}, handle: chatCommands.Link},
	{name: "ghdefault", alias: "ghdef", description: "Set or show the default repository", optionalArgs: []string{"repository"}, handle: chatCommands.DefaultRepo},
	{name: "ghissue", alias: "ghis", description: "Look up a GitHub Issue", optionalArgs: []string{"reference", "number"}, handle: repoCommands.Issue},
	{name: "ghpr", description: "Look up a GitHub pull request", optionalArgs: []string{"reference", "number"}, handle: repoCommands.Pr},
	{name: "ghreadme", description: "Read a repository README", optionalArgs: []string{"repository"}, handle: repoCommands.Readme},
	{name: "ghlimit", alias: "ghrate", description: "Show GitHub API rate limits", handle: repoCommands.Limit},
	{name: "ghsub", description: "Subscribe to GitHub updates", optionalArgs: []string{"repository", "branch_or_events", "events"}, handle: subscriptionCommands.Subscribe},
	{name: "ghunsub", description: "Unsubscribe from GitHub updates", optionalArgs: []string{"repository", "branch_or_events", "events"}, handle: subscriptionCommands.Unsubscribe},
	{name: "ghlist", description: "List GitHub subscriptions", handle: subscriptionCommands.List},
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(cards.AllowCard).Handle(cards.Card)
	for _, spec := range commands {
		command := p.Command(spec.name).Description(spec.description)
		if spec.alias != "" {
			command.Alias(spec.alias)
		}
		if len(spec.optionalArgs) != 0 {
			command.Args(spec.optionalArgs...)
			for _, name := range spec.optionalArgs {
				command.Optional(name)
			}
		}
		command.Handle(spec.handle)
	}
}
