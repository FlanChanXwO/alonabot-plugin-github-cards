// Package handler 装配 GitHub Cards 的命令、链接响应和后台投递。
package handler

import (
	"context"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/card"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/chat"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/notification"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/repo"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscription"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// handlers 保存同一插件实例各处理器的地址，注册后由启动回调注入共享依赖。
type handlers struct {
	card         card.Handler         // GitHub 链接预览。
	chat         chat.Handler         // 会话设置命令。
	repo         repo.Handler         // 仓库查询命令。
	subscription subscription.Handler // 订阅管理命令。
	notification notification.Handler // Webhook 与后台通知。
}

// Register 注册各处理器及数据库迁移，在插件启动时装配共享依赖。
//
// 参数：
//   - p：承载各处理器的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	h := &handlers{}
	store.RegisterMigrations(p)
	p.OnStart(func(ctx context.Context) error { return h.start(ctx, p) })
	h.card.Register(p)
	h.chat.Register(p)
	h.repo.Register(p)
	h.subscription.Register(p)
	h.notification.Register(p)
}

// start 读取启动配置、打开持久化存储，并把同一份客户端和存储交给相应处理器。
//
// 参数：
//   - ctx：插件启动上下文，用于打开存储和检查暂停投递的会话。
//   - p：提供本次启动配置的 SDK 插件实例。
//
// 初始化完成时返回 nil；配置、客户端或存储初始化失败时返回对应错误。
func (h *handlers) start(ctx context.Context, p *sdk.Plugin) error {
	cfg, err := config.Load(p.Config())
	if err != nil {
		return err
	}
	api, err := github.NewClient(cfg.GitHubToken)
	if err != nil {
		return err
	}
	data, err := store.Open(ctx)
	if err != nil {
		return err
	}
	held, err := data.HeldSessionCount(ctx)
	if err != nil {
		return err
	}
	if held > 0 {
		slog.Warn("GitHub Cards preserved legacy sessions whose chat type could not be confirmed; notifications for these sessions are paused", "session_count", held)
	}
	h.card = card.Handler{Store: data, DefaultEnabled: cfg.AutoResolveLinks}
	h.chat = chat.Handler{API: api, Store: data}
	h.repo = repo.Handler{API: api, Store: data}
	h.subscription = subscription.Handler{API: api, Store: data, WebhookEnabled: cfg.WebhookEnabled}
	h.notification.Start(cfg, api, data)
	return nil
}
