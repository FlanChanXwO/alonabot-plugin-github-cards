package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/preview"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/query"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/settings"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscriptions"
)

// githubLinkPattern 匹配 GitHub 仓库、Issue 和 PR 链接。
const githubLinkPattern = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`

// 路由表复用各处理器，依赖由各自的构造函数取得。
var (
	linkPreview          = preview.New()
	settingsCommands     = settings.New()
	queryCommands        = query.New()
	subscriptionCommands = subscriptions.New()
)

// routeType 区分聊天命令与正则路由。
type routeType string

const (
	// commandRoute 标记由命令名触发的路由。
	commandRoute = routeType("command")
	// regexRoute 标记由文本正则触发的路由。
	regexRoute = routeType("regex")
)

// route 描述一条交互路由的值、类型与响应处理方法。
type route struct {
	value       string
	routeType   routeType
	aliases     []string // 每个元素分别作为一个独立别名。
	description string
	rule        sdk.Rule // 链接匹配后决定是否执行预览。
	handle      any      // 直接交给 SDK 的命令或正则处理函数。
}

// routes 按顺序声明链接正则和聊天命令。
var routes = []route{
	{
		value:     githubLinkPattern,
		routeType: regexRoute,
		rule:      linkPreview.AllowPreview,
		handle:    linkPreview.SendPreview,
	},
	{
		value:       "ghlink",
		routeType:   commandRoute,
		description: "Turn automatic GitHub cards on or off",
		handle: func(c *sdk.CommandContext, args struct {
			State string `arg:"state" default:""`
		}) error {
			return settingsCommands.SetAutoPreview(c, args.State)
		},
	},
	{
		value:       "ghdefault",
		routeType:   commandRoute,
		aliases:     []string{"ghdef"},
		description: "Set or show the default repository",
		handle: func(c *sdk.CommandContext, args struct {
			Repository string `arg:"repository" default:""`
		}) error {
			return settingsCommands.DefaultRepository(c, args.Repository)
		},
	},
	{
		value:       "ghissue",
		routeType:   commandRoute,
		aliases:     []string{"ghis"},
		description: "Look up a GitHub Issue",
		handle: func(c *sdk.CommandContext, args struct {
			Reference string `arg:"reference" default:""`
			Number    string `arg:"number" default:""`
		}) error {
			return queryCommands.Issue(c, args.Reference, args.Number)
		},
	},
	{
		value:       "ghpr",
		routeType:   commandRoute,
		description: "Look up a GitHub pull request",
		handle: func(c *sdk.CommandContext, args struct {
			Reference string `arg:"reference" default:""`
			Number    string `arg:"number" default:""`
		}) error {
			return queryCommands.PullRequest(c, args.Reference, args.Number)
		},
	},
	{
		value:       "ghreadme",
		routeType:   commandRoute,
		description: "Read a repository README",
		handle: func(c *sdk.CommandContext, args struct {
			Repository string `arg:"repository" default:""`
		}) error {
			return queryCommands.Readme(c, args.Repository)
		},
	},
	{
		value:       "ghlimit",
		routeType:   commandRoute,
		aliases:     []string{"ghrate"},
		description: "Show GitHub API rate limits",
		handle: func(c *sdk.CommandContext) error {
			return queryCommands.RateLimits(c)
		},
	},
	{
		value:       "ghsub",
		routeType:   commandRoute,
		description: "Subscribe to GitHub updates",
		handle: func(c *sdk.CommandContext, args struct {
			Repository     string `arg:"repository" default:""`
			BranchOrEvents string `arg:"branch_or_events" default:""`
			Events         string `arg:"events" default:""`
		}) error {
			return subscriptionCommands.Subscribe(c, args.Repository, args.BranchOrEvents, args.Events)
		},
	},
	{
		value:       "ghunsub",
		routeType:   commandRoute,
		description: "Unsubscribe from GitHub updates",
		handle: func(c *sdk.CommandContext, args struct {
			Repository     string `arg:"repository" default:""`
			BranchOrEvents string `arg:"branch_or_events" default:""`
			Events         string `arg:"events" default:""`
		}) error {
			return subscriptionCommands.Unsubscribe(c, args.Repository, args.BranchOrEvents, args.Events)
		},
	},
	{
		value:       "ghlist",
		routeType:   commandRoute,
		description: "List GitHub subscriptions",
		handle: func(c *sdk.CommandContext) error {
			return subscriptionCommands.ListSubscriptions(c)
		},
	},
}
