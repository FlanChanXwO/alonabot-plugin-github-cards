// Package command 注册并处理 GitHub Cards 的位置参数命令。
package command

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handlers 提供仓库查询、会话设置和订阅命令使用的依赖。
type Handlers struct {
	API            *github.Client // 查询公开仓库及其资源。
	Store          *store.Store   // 访问当前插件实例的会话状态和订阅。
	WebhookEnabled bool
}

// Register 为 GitHub Cards 注册命令及位置参数绑定。
// 启动回调完成依赖初始化后才能执行这些命令。
//
// 参数：
//   - p：承载命令路由的 SDK 插件实例。
func (h *Handlers) Register(p *sdk.Plugin) {
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").
		Args("state").Optional("state").Handle(h.link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").
		Args("repository").Optional("repository").Handle(h.defaultRepo)
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.pr)
	p.Command("ghreadme").Description("Read a repository README").
		Args("repository").Optional("repository").Handle(h.readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(h.limit)
	p.Command("ghsub").Description("Subscribe to GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(h.list)
}

// commandTarget 取出命令所在的适配器实例与会话地址，供存储定位当前会话。
//
// 参数：
//   - c：当前命令的 SDK 上下文。
//
// 返回由实例和会话地址组成的存储键。
func commandTarget(c *sdk.CommandContext) store.Target {
	return store.Target{Instance: c.Instance(), Session: c.Session()}
}
