// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"context"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/notification"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// New 创建插件实例，分别装配聊天响应和后台通知。
//
// 返回尚未启动的插件实例；每次调用都建立独立的处理状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	store.RegisterMigrations(p)
	startResponses := handler.Register(p)
	startNotifications := notification.Register(p)
	p.OnStart(func(ctx context.Context) error { return start(ctx, p, startResponses, startNotifications) })
	return p
}

// start 初始化一份 GitHub 客户端和 SDK 托管存储，供聊天与通知处理器共用。
//
// 参数：
//   - ctx：插件启动上下文。
//   - p：提供本次启动配置的 SDK 插件实例。
//   - startResponses：为已注册的聊天处理器注入依赖。
//   - startNotifications：为已注册的后台通知注入依赖。
//
// 启动成功时返回 nil；配置、客户端或存储初始化失败时返回对应错误。
func start(ctx context.Context, p *sdk.Plugin, startResponses, startNotifications func(config.Config, *github.Client, *store.Store)) error {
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
	startResponses(cfg, api, data)
	startNotifications(cfg, api, data)
	return nil
}
