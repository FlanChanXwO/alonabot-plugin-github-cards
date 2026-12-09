// Package service 管理每个插件实例共享的 GitHub 客户端、存储和启动配置。
package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Services 保存同一插件实例的共享服务，只在启动时写入。
type Services struct {
	StartedAt time.Time      // 启动时间，供轮询设定首次执行点。
	Config    config.Config  // 本次启动生效的配置。
	API       *github.Client // 本实例的 GitHub 客户端。
	Store     *store.Store   // 本实例的 SDK 托管存储。
}

// assembling 只在同步装配期间登记实例；运行中的服务由 SDK 回调持有。
var assembling sync.Map

// For 返回插件实例在注册期间的唯一服务对象。处理器应持有该对象，不在运行时重新查找。
//
// 参数：
//   - p：正在注册处理器的 SDK 插件实例。
//
// 返回由本实例各处理器共享、在 OnStart 中初始化的服务。
func For(p *sdk.Plugin) *Services {
	value, _ := assembling.LoadOrStore(p, &Services{})
	return value.(*Services)
}

// Register 在各处理器注册完毕后登记启动回调，并释放装配期间的查找记录。
//
// 参数：
//   - p：已完成处理器装配的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	services := For(p)
	assembling.Delete(p)
	p.OnStart(func(ctx context.Context) error { return services.start(ctx, p) })
}

// start 加载启动配置、初始化客户端和存储，并检查暂停通知的旧会话。
//
// 参数：
//   - ctx：SDK 启动上下文，用于打开当前实例的数据库。
//   - p：提供本次启动配置的 SDK 插件实例。
//
// 初始化失败时返回错误；只有全部步骤成功才写入共享服务。
func (s *Services) start(ctx context.Context, p *sdk.Plugin) error {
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
	s.Config, s.API, s.Store = cfg, api, data
	s.StartedAt = time.Now()
	return nil
}
