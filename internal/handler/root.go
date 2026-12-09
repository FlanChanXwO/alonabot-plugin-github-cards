// Package handler 组织 GitHub Cards 的命令、链接响应和后台投递。
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/command"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler 管理当前插件实例的响应和后台投递。
type Handler struct {
	command.Handlers               // 命令及其他处理器共用的 GitHub 客户端和会话存储。
	config           config.Config // 插件启动时的配置快照。
	nextPoll         time.Time
	modeRecorded     bool
	polls            sync.Mutex // 串行执行通知任务并保护轮询状态。
}

// Register 为 GitHub Cards 注册数据库迁移、启动回调、消息与命令处理器、Webhook 路由及定时任务。
//
// 参数：
//   - p：承载上述回调和路由的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	h := &Handler{}
	store.RegisterMigrations(p)
	p.OnStart(func(ctx context.Context) error { return h.start(ctx, p) })
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(h.allowCard).Handle(h.card)
	h.Handlers.Register(p)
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
	if h.API, err = github.NewClient(h.config.GitHubToken); err != nil {
		return err
	}
	if h.Store, err = store.Open(ctx); err != nil {
		return err
	}
	h.WebhookEnabled = h.config.WebhookEnabled
	held, err := h.Store.HeldSessionCount(ctx)
	if err != nil {
		return err
	}
	if held > 0 {
		slog.Warn("GitHub Cards preserved legacy sessions whose chat type could not be confirmed; notifications for these sessions are paused", "session_count", held)
	}
	return nil
}
