// Package handler 装配 GitHub Cards 的聊天命令和链接响应。
package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/card"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/chat"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/repo"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/subscription"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handlers 组装聊天命令和链接响应，不持有后台任务。
type Handlers struct {
	card         card.Handler         // GitHub 链接预览。
	chat         chat.Handler         // 会话设置命令。
	repo         repo.Handler         // 仓库查询命令。
	subscription subscription.Handler // 订阅管理命令。
}

// Register 注册聊天命令和 GitHub 链接预览规则。
//
// 参数：
//   - p：承载交互路由的 SDK 插件实例。
func (h *Handlers) Register(p *sdk.Plugin) {
	h.card.Register(p)
	h.chat.Register(p)
	h.repo.Register(p)
	h.subscription.RegisterCommands(p)
}

// Start 将启动配置、GitHub 客户端和存储注入已注册的聊天处理器。
//
// 参数：
//   - cfg：本实例的启动配置。
//   - api：已初始化的 GitHub 客户端。
//   - data：SDK 托管的插件存储。
func (h *Handlers) Start(cfg config.Config, api *github.Client, data *store.Store) {
	h.card = card.Handler{Store: data, DefaultEnabled: cfg.AutoResolveLinks}
	h.chat = chat.Handler{API: api, Store: data}
	h.repo = repo.Handler{API: api, Store: data}
	h.subscription = subscription.Handler{API: api, Store: data, WebhookEnabled: cfg.WebhookEnabled}
}
