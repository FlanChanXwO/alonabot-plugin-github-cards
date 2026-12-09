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

func (h *Handler) subscribe(c *sdk.CommandContext, repository, branchOrEvents, events string) error {
	filter, err := subscription.Parse(strings.Join([]string{repository, branchOrEvents, events}, " "))
	if err != nil {
		return c.Reply(c.T("github.filter_usage"))
	}
	filter.Repo, err = h.api.PublicRepo(c, filter.Repo)
	if err != nil {
		return githubFailure(c, err)
	}
	created, err := h.store.Subscribe(c, target(c), filter)
	if err != nil {
		return err
	}
	if !created {
		return c.Reply(c.T("github.already_subscribed", "label", filter.Label()))
	}
	return c.Reply(c.T("github.subscribed", "label", h.subscriptionLabel(c, filter)))
}

func (h *Handler) unsubscribe(c *sdk.CommandContext, repository, branchOrEvents, events string) error {
	var filter *subscription.Filter
	if input := strings.TrimSpace(repository + " " + branchOrEvents + " " + events); input != "" {
		value, err := subscription.Parse(input)
		if err != nil {
			return c.Reply(c.T("github.filter_usage"))
		}
		filter = &value
	}
	count, err := h.store.Unsubscribe(c, target(c), filter)
	if err != nil {
		return err
	}
	return c.Reply(c.T("github.unsubscribed", "count", count))
}

func (h *Handler) list(c *sdk.CommandContext) error {
	subs, err := h.store.ForChat(c, target(c))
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

// notify 在适配器提供回执后记录去重键；无回执的错误不写入投递历史。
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
