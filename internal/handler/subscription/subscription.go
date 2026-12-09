// Package subscription 处理订阅、取消订阅和列表命令。
package subscription

import (
	"context"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/i18n"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/shared"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
	filters "github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"
)

// Handler 处理订阅、取消订阅和列表命令。
type Handler struct {
	API            *github.Client // 查询 GitHub 仓库及资源。
	Store          *store.Store   // 访问当前插件的会话数据。
	WebhookEnabled bool
}

// RegisterCommands 注册订阅管理命令和位置参数，不启动后台通知任务。
//
// 参数：
//   - p：承载本组命令的 SDK 插件实例。
func (h *Handler) RegisterCommands(p *sdk.Plugin) {
	p.Command("ghsub").Description("Subscribe to GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(h.list)
}

// subscribe 为当前会话订阅公开 GitHub 仓库的更新，并回复新建或已订阅的结果。
// 仓库经 GitHub 验证后保存，订阅同时将该仓库设为会话默认仓库。
//
// 参数：
//   - c：标识当前会话，并用于查询 GitHub 和回复命令。
//   - repository：要订阅的 owner/repo，也可写成 owner/repo/branch。
//   - branchOrEvents：可选分支或逗号分隔的事件列表；单独传入时优先按事件解析。
//   - events：显式指定分支后可传入的逗号分隔事件列表，留空则省略该参数。
//
// 成功回复订阅结果、用法或 GitHub 错误提示时返回 nil；保存订阅或回复失败时返回相应错误。
func (h *Handler) subscribe(c *sdk.CommandContext, repository, branchOrEvents, events string) error {
	filter, err := filters.Parse(strings.Join([]string{repository, branchOrEvents, events}, " "))
	if err != nil {
		return c.Reply(c.T("github.filter_usage"))
	}
	filter.Repo, err = h.API.PublicRepo(c, filter.Repo)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	created, err := h.Store.Subscribe(c, shared.Target(c), filter)
	if err != nil {
		return err
	}
	if !created {
		return c.Reply(c.T("github.already_subscribed", "label", filter.Label()))
	}
	return c.Reply(c.T("github.subscribed", "label", h.subscriptionLabel(c, filter)))
}

// unsubscribe 从当前会话删除与条件完全匹配的订阅，并回复删除条数。
// 不提供任何订阅条件时，删除该会话的全部订阅。
//
// 参数：
//   - c：标识要取消订阅的会话，并用于回复命令。
//   - repository：要匹配的 owner/repo，也可写成 owner/repo/branch。
//   - branchOrEvents：可选分支或逗号分隔的事件列表，与订阅命令的解析规则相同。
//   - events：显式指定分支后可传入的逗号分隔事件列表。
//
// 成功回复删除条数或用法时返回 nil；删除订阅或回复失败时返回相应错误。
func (h *Handler) unsubscribe(c *sdk.CommandContext, repository, branchOrEvents, events string) error {
	var filter *filters.Filter
	if input := strings.TrimSpace(repository + " " + branchOrEvents + " " + events); input != "" {
		value, err := filters.Parse(input)
		if err != nil {
			return c.Reply(c.T("github.filter_usage"))
		}
		filter = &value
	}
	count, err := h.Store.Unsubscribe(c, shared.Target(c), filter)
	if err != nil {
		return err
	}
	return c.Reply(c.T("github.unsubscribed", "count", count))
}

// list 列出当前会话的 GitHub 订阅；没有订阅时回复空列表提示。
//
// 参数：
//   - c：标识要查询的会话，并提供当前语言及回复接口。
//
// 成功回复时返回 nil；读取订阅或回复失败时返回相应错误。
func (h *Handler) list(c *sdk.CommandContext) error {
	subs, err := h.Store.ForChat(c, shared.Target(c))
	if err != nil {
		return err
	}
	if len(subs) == 0 {
		return c.Reply(c.T("github.no_subscriptions"))
	}
	var lines []string
	for _, sub := range subs {
		lines = append(lines, h.subscriptionLabel(c, sub.Filter))
	}
	return c.Reply(c.T("github.subscriptions", "entries", strings.Join(lines, "\n")))
}

// subscriptionLabel 格式化订阅条件，必要时标注哪些事件只能通过 Webhook 投递。
// 仅在 Webhook 未开启且订阅显式列出了轮询不支持的事件时追加提示。
//
// 参数：
//   - ctx：用于选择提示文字语言的上下文。
//   - filter：包含仓库、分支和事件列表的订阅条件。
//
// 返回供订阅确认消息或列表显示的标签。
func (h *Handler) subscriptionLabel(ctx context.Context, filter filters.Filter) string {
	label := filter.Label()
	if h.WebhookEnabled || filter.Events == "" {
		return label
	}
	var pending []string
	for _, event := range strings.Split(filter.Events, ",") {
		if !slices.Contains([]string{"issues", "prs", "commits", "releases"}, event) {
			pending = append(pending, event)
		}
	}
	if len(pending) > 0 {
		label = i18n.T(ctx, "github.webhook_only", "label", label, "events", strings.Join(pending, ","))
	}
	return label
}
