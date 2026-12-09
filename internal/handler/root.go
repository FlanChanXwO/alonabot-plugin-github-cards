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

// routes 按顺序注册所有交互路由，包括链接正则和聊天命令。
var routes = []func(*sdk.Plugin){
	registerLinkPreview,
	command("ghlink", "Turn automatic GitHub cards on or off", chatCommands.Link, withOptionalArgs("state")),
	command("ghdefault", "Set or show the default repository", chatCommands.DefaultRepo, withAlias("ghdef"), withOptionalArgs("repository")),
	command("ghissue", "Look up a GitHub Issue", repoCommands.Issue, withAlias("ghis"), withOptionalArgs("reference", "number")),
	command("ghpr", "Look up a GitHub pull request", repoCommands.Pr, withOptionalArgs("reference", "number")),
	command("ghreadme", "Read a repository README", repoCommands.Readme, withOptionalArgs("repository")),
	command("ghlimit", "Show GitHub API rate limits", repoCommands.Limit, withAlias("ghrate")),
	command("ghsub", "Subscribe to GitHub updates", subscriptionCommands.Subscribe, withOptionalArgs("repository", "branch_or_events", "events")),
	command("ghunsub", "Unsubscribe from GitHub updates", subscriptionCommands.Unsubscribe, withOptionalArgs("repository", "branch_or_events", "events")),
	command("ghlist", "List GitHub subscriptions", subscriptionCommands.List),
}

// Register 注册各交互路由，不创建处理器。
//
// 参数：
//   - p：承载这些路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	for _, register := range routes {
		register(p)
	}
}

// registerLinkPreview 注册 GitHub 链接正则及其会话开关规则。
//
// 参数：
//   - p：承载链接匹配器的 SDK 插件实例。
func registerLinkPreview(p *sdk.Plugin) {
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(cards.AllowCard).Handle(cards.Card)
}

// command 组装普通命令的注册步骤。SDK 校验处理器签名。
//
// 参数：
//   - name：命令名。
//   - description：帮助列表中的说明。
//   - handler：处理命令的对象方法。
//   - options：按顺序应用到 SDK 构建器的选项。
//
// 返回绑定指定命令的注册函数。
func command(name, description string, handler any, options ...func(*sdk.CommandBuilder)) func(*sdk.Plugin) {
	return func(p *sdk.Plugin) {
		builder := p.Command(name).Description(description)
		for _, apply := range options {
			apply(builder)
		}
		builder.Handle(handler)
	}
}

// withAlias 为命令设置别名。
//
// 参数：
//   - name：与主命令等效的别名。
//
// 返回应用别名的构建器选项。
func withAlias(name string) func(*sdk.CommandBuilder) {
	return func(builder *sdk.CommandBuilder) { builder.Alias(name) }
}

// withOptionalArgs 按声明顺序绑定可省略的位置参数。
//
// 参数：
//   - names：传给处理器的参数名，顺序与方法参数一致。
//
// 返回声明这些可选参数的构建器选项。
func withOptionalArgs(names ...string) func(*sdk.CommandBuilder) {
	return func(builder *sdk.CommandBuilder) {
		builder.Args(names...)
		for _, name := range names {
			builder.Optional(name)
		}
	}
}
