package handler

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/i18n"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"
)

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
	filter, err := subscription.Parse(strings.Join([]string{repository, branchOrEvents, events}, " "))
	if err != nil {
		return c.Reply(c.T("github.filter_usage"))
	}
	filter.Repo, err = h.api.PublicRepo(c, filter.Repo)
	if err != nil {
		return githubFailure(c, err)
	}
	created, err := h.store.Subscribe(c, commandTarget(c), filter)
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
	var filter *subscription.Filter
	if input := strings.TrimSpace(repository + " " + branchOrEvents + " " + events); input != "" {
		value, err := subscription.Parse(input)
		if err != nil {
			return c.Reply(c.T("github.filter_usage"))
		}
		filter = &value
	}
	count, err := h.store.Unsubscribe(c, commandTarget(c), filter)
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
	subs, err := h.store.ForChat(c, commandTarget(c))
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

// notify 检查当前目标的去重记录，未投递过时发送通知并记录结果。
// 发送成功或虽报错但包含有效回执时，均尝试记录投递；无有效回执的发送错误不写入历史。
//
// 参数：
//   - ctx：控制去重查询与消息发送；发送后的记账不随其取消。
//   - to：目标实例和会话，用于限定去重记录并寻址消息。
//   - id：目标会话内用于去重的通知标识。
//   - text：本次要发送的纯文本通知。
//
// 通知已记录或本次发送、记账均成功时返回 nil；查询、发送或记账失败时返回相应错误，发送与记账同时失败则合并两者。
func (h *Handler) notify(ctx context.Context, to store.Target, id, text string) error {
	sent, err := h.store.Delivered(ctx, to, id)
	if err != nil || sent {
		return err
	}
	receipt, err := send.Send(ctx, to.Session, message.Text(text))
	if err != nil && (receipt == nil || receipt.Ref() == "") {
		return err
	}
	return errors.Join(err, h.store.RecordDelivery(context.WithoutCancel(ctx), to, id))
}

// subscriptionLabel 格式化订阅条件，必要时标注哪些事件只能通过 Webhook 投递。
// 仅在 Webhook 未开启且订阅显式列出了轮询不支持的事件时追加提示。
//
// 参数：
//   - ctx：用于选择提示文字语言的上下文。
//   - filter：包含仓库、分支和事件列表的订阅条件。
//
// 返回供订阅确认消息或列表显示的标签。
func (h *Handler) subscriptionLabel(ctx context.Context, filter subscription.Filter) string {
	label := filter.Label()
	if h.config.WebhookEnabled || filter.Events == "" {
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
