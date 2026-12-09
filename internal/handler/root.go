// Package handler 装配 GitHub Cards 的聊天命令和链接响应。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/card"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/chat"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/repo"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscription"
)

const (
	githubLinkPattern = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`
	linkRouteID       = "message.created" // 保留已有响应器的配置标识。
)

// 各处理器负责获取自身依赖，根入口只管理交互路由。
var (
	cards                = card.New()
	chatCommands         = chat.New()
	repoCommands         = repo.New()
	subscriptionCommands = subscription.New()
)

// path 描述交互路由；每一行只绑定一种 SDK 构建器。
type path struct {
	value       string
	alias       string
	description string
	command     func(*sdk.CommandBuilder) // 绑定命令处理方法及参数规则。
	regex       func(*sdk.RegexBuilder)   // 绑定正则路由 ID、过滤规则和响应方法。
}

// paths 按注册顺序声明链接正则与聊天命令。
var paths = []path{
	{value: githubLinkPattern, regex: bindCardPreview},
	{value: "ghlink", description: "Turn automatic GitHub cards on or off", command: bindCommand(chatCommands.Link, "state")},
	{value: "ghdefault", alias: "ghdef", description: "Set or show the default repository", command: bindCommand(chatCommands.DefaultRepo, "repository")},
	{value: "ghissue", alias: "ghis", description: "Look up a GitHub Issue", command: bindCommand(repoCommands.Issue, "reference", "number")},
	{value: "ghpr", description: "Look up a GitHub pull request", command: bindCommand(repoCommands.Pr, "reference", "number")},
	{value: "ghreadme", description: "Read a repository README", command: bindCommand(repoCommands.Readme, "repository")},
	{value: "ghlimit", alias: "ghrate", description: "Show GitHub API rate limits", command: bindCommand(repoCommands.Limit)},
	{value: "ghsub", description: "Subscribe to GitHub updates", command: bindCommand(subscriptionCommands.Subscribe, "repository", "branch_or_events", "events")},
	{value: "ghunsub", description: "Unsubscribe from GitHub updates", command: bindCommand(subscriptionCommands.Unsubscribe, "repository", "branch_or_events", "events")},
	{value: "ghlist", description: "List GitHub subscriptions", command: bindCommand(subscriptionCommands.List)},
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, route := range paths {
		switch {
		case route.command != nil:
			command := p.Command(route.value).Menu().Description(route.description)
			if route.alias != "" {
				command.Alias(route.alias)
			}
			route.command(command)
		case route.regex != nil:
			route.regex(p.Regex(route.value))
		}
	}
}

// bindCardPreview 绑定链接预览响应及其会话开关规则。
//
// 参数：
//   - builder：由 GitHub 链接模式创建的正则构建器。
func bindCardPreview(builder *sdk.RegexBuilder) {
	builder.ID(linkRouteID).Rule(cards.AllowCard).Handle(cards.Card)
}

// bindCommand 把处理方法与可省略的位置参数放在一起，避免省略参数时被 SDK 拒绝。
//
// 参数：
//   - handler：SDK 在注册时校验签名的命令处理方法。
//   - optionalArgs：可省略参数的名称，顺序与处理方法签名一致。
//
// 返回应用参数绑定的命令注册回调。
func bindCommand(handler any, optionalArgs ...string) func(*sdk.CommandBuilder) {
	return func(builder *sdk.CommandBuilder) {
		if len(optionalArgs) != 0 {
			builder.Args(optionalArgs...)
			for _, name := range optionalArgs {
				builder.Optional(name)
			}
		}
		builder.Handle(handler)
	}
}
