// Package notification 处理轮询、Webhook 入队和后台投递。
package notification

import (
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// dispatcher 管理当前实例的通知模式和投递进度。
type dispatcher struct {
	config       config.Config  // 提供轮询间隔和 Webhook 配置。
	api          *github.Client // 获取轮询所需的 GitHub 更新。
	store        *store.Store   // 保存游标、待发队列和去重记录。
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex // 串行化轮询与 Webhook 投递任务。
}

// start 注入已初始化的依赖并设定首次轮询时间。只在插件启动阶段调用。
//
// 参数：
//   - cfg：本实例的启动配置。
//   - api：已初始化的 GitHub 客户端。
//   - data：SDK 管理的插件存储。
func (h *dispatcher) start(cfg config.Config, api *github.Client, data *store.Store) {
	h.config, h.api, h.store = cfg, api, data
	h.nextPoll = time.Now().Add(cfg.PollInterval - pollJobInterval)
}

// Register 注册 Webhook 入口和两个定时任务。
//
// 参数：
//   - p：承载 HTTP 路由和定时任务的 SDK 插件实例。
//   - addInitializer：登记启动时的依赖初始化步骤。
func Register(p *sdk.Plugin, addInitializer func(func(config.Config, *github.Client, *store.Store))) {
	h := &dispatcher{}
	p.HTTP(http.MethodPost, webhookPath).Auth(web.AuthCallbackSignature).Handle(http.HandlerFunc(h.hook))
	p.Every(pollJobID, pollJobInterval).Handle(h.poll)
	p.Every(webhookJobID, webhookJobInterval).Handle(h.deliverWebhook)
	addInitializer(h.start)
}
