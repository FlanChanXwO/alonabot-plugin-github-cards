// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/notification"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// activePlugin 防止同一 Go 进程同时启动两个插件实例并覆盖共享配置和客户端。
var activePlugin atomic.Pointer[sdk.Plugin]

// New 创建并注册聊天响应和后台通知。
//
// 返回尚未启动的插件实例。每个插件进程只允许一个实例处于运行状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	store.RegisterMigrations(p)
	handler.Register(p)
	notification.Register(p)
	p.OnStart(func(ctx context.Context) error { return start(ctx, p) })
	p.OnStop(func(context.Context) error {
		activePlugin.CompareAndSwap(p, nil)
		return nil
	})
	return p
}

// start 初始化包级客户端、验证 SDK 数据库，并发布启动配置。
//
// 参数：
//   - ctx：SDK 启动上下文，用于访问本次启动的受管数据库。
//   - p：正在启动的插件实例及其配置。
//
// 初始化失败或同进程已有活动实例时返回错误。
func start(ctx context.Context, p *sdk.Plugin) (err error) {
	if !activePlugin.CompareAndSwap(nil, p) {
		return errors.New("another GitHub Cards instance is already active in this process")
	}
	defer func() {
		if err != nil {
			activePlugin.CompareAndSwap(p, nil)
		}
	}()
	cfg, err := config.Load(p.Config())
	if err != nil {
		return err
	}
	held, err := store.Current().HeldSessionCount(ctx)
	if err != nil {
		return err
	}
	if err := github.Current().Initialize(cfg.GitHubToken); err != nil {
		return err
	}
	if held > 0 {
		slog.Warn("GitHub Cards preserved legacy sessions whose chat type could not be confirmed; notifications for these sessions are paused", "session_count", held)
	}
	config.Publish(cfg)
	notification.Initialize(cfg)
	return nil
}
