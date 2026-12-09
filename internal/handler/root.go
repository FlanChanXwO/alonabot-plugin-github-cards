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
)

// PathType 处理器类型
type PathType string

const (
	COMMAND = PathType("command")
	REGEX   = PathType("regex")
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

// path 定义处理器的注册信息。
type path struct {
	value       string
	pathType    PathType
	alias       string
	description string
	rule 		sdk.Rule
	handle      any
}

// paths 集中声明命令，增加同类命令时只添加一行。
var paths = []path{
	{value: githubLinkPattern, pathType: REGEX, description: "Turn automatic GitHub cards on or off", handle: chatCommands.Link},
	{value: "ghlink", pathType: COMMAND, description: "Turn automatic GitHub cards on or off", handle: chatCommands.Link},
	{value: "ghdefault", pathType: COMMAND, alias: "ghdef", description: "Set or show the default repository", handle: chatCommands.DefaultRepo},
	{value: "ghissue", pathType: COMMAND, alias: "ghis", description: "Look up a GitHub Issue", handle: repoCommands.Issue},
	{value: "ghpr", pathType: COMMAND, description: "Look up a GitHub pull request", handle: repoCommands.Pr},
	{value: "ghreadme", pathType: COMMAND, description: "Read a repository README", handle: repoCommands.Readme},
	{value: "ghlimit", pathType: COMMAND, alias: "ghrate", description: "Show GitHub API rate limits", handle: repoCommands.Limit},
	{value: "ghsub", pathType: COMMAND, description: "Subscribe to GitHub updates", handle: subscriptionCommands.Subscribe},
	{value: "ghunsub", pathType: COMMAND, description: "Unsubscribe from GitHub updates", handle: subscriptionCommands.Unsubscribe},
	{value: "ghlist", pathType: COMMAND, description: "List GitHub subscriptions", handle: subscriptionCommands.List},
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, path := range paths {
		if path.pathType == COMMAND
		path := p.Command(spec.value).Menu().Description(spec.description)
		if spec.alias != "" {
			command.Alias(spec.alias)
		}
		if len(spec.optionalArgs) != 0 {
			command.Args(spec.optionalArgs...)
			for _, value := range spec.optionalArgs {
				command.Optional(value)
			}
		}
		command.Handle(spec.handle)
	}
}
