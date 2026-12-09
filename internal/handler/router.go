// Package handler assembles GitHub Cards responses, polling, and webhook delivery.
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/event"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler holds one plugin session's API client, store and notification state.
// polls serializes polling and delivery, including changes to nextPoll and modeRecorded.
type Handler struct {
	config       config.Config
	api          *github.Client
	store        *store.Store
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex
}

// Register 为 GitHub Cards 注册数据库迁移、启动回调、消息与命令处理器、Webhook 路由及定时任务。
//
// 参数：
//   - p：承载上述回调和路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	h := &Handler{}
	store.RegisterMigrations(p)
	p.OnStart(func(ctx context.Context) error { return h.start(ctx, p) })
	p.OnMessage().Filter(event.MessageFilter{WakeWordsConfig: "github_link_trigger"}).Handle(h.card)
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
	p.HTTP(http.MethodPost, webhookPath).Auth(web.AuthCallbackSignature).Handle(http.HandlerFunc(h.hook))
	p.Every(pollJobID, pollJobInterval).Handle(h.poll)
	p.Every(webhookJobID, webhookJobInterval).Handle(h.deliverWebhook)
}

// start 读取插件配置、安排首次轮询时间，并初始化 GitHub 客户端与存储。
// 发现因聊天类型不明而暂停投递的旧会话时，只记录警告，不阻止启动。
//
// 参数：
//   - ctx：插件启动上下文，用于打开存储和统计暂停投递的会话。
//   - p：提供本次启动所需配置的 SDK 插件实例。
//
// 初始化完成时返回 nil；读取配置、创建客户端、打开存储或查询旧会话数量失败时返回相应错误。
func (h *Handler) start(ctx context.Context, p *sdk.Plugin) error {
	var err error
	if h.config, err = config.Load(p.Config()); err != nil {
		return err
	}
	h.nextPoll = time.Now().Add(h.config.PollInterval - pollJobInterval)
	if h.api, err = github.NewClient(h.config.GitHubToken); err != nil {
		return err
	}
	if h.store, err = store.Open(ctx); err != nil {
		return err
	}
	held, err := h.store.HeldSessionCount(ctx)
	if err != nil {
		return err
	}
	if held > 0 {
		slog.Warn("GitHub Cards preserved legacy sessions whose chat type could not be confirmed; notifications for these sessions are paused", "session_count", held)
	}
	return nil
}

type chatIdentity interface {
	Instance() string
	Session() string
}

// target 从聊天上下文中提取实例与会话标识，组成存储使用的会话键。
//
// 参数：
//   - c：可提供 Instance 和 Session 的聊天上下文。
//
// 返回包含这两个标识的 store.Target。
func target(c chatIdentity) store.Target {
	return store.Target{Instance: c.Instance(), Session: c.Session()}
}
