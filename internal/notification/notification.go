// Package notification 处理轮询、Webhook 入队和后台投递。
package notification

import (
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/permission/request"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// dispatcher 管理当前实例的通知模式和投递进度。
type dispatcher struct {
	api          *github.Client // 查询轮询所需的 GitHub 更新。
	data         *store.Store   // 管理订阅游标、待发队列和去重。
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex // 串行化轮询与 Webhook 投递任务。
}

// background 保存当前插件进程的轮询和投递状态。
var background = dispatcher{api: github.Current(), data: store.Current()}

// Initialize 按启动配置重置通知任务的首轮执行点。
//
// 参数：
//   - cfg：本次插件启动的配置。
func Initialize(cfg config.Config) {
	background.polls.Lock()
	defer background.polls.Unlock()
	background.nextPoll = time.Now().Add(cfg.PollInterval - pollJobInterval)
	background.modeRecorded = false
}

// Register 注册 Webhook 入口和两个定时任务。
//
// 参数：
//   - p：承载 HTTP 路由和定时任务的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	h := &background
	p.HTTP(http.MethodPost, webhookPath).Permission(request.Anyone).Handle(http.HandlerFunc(h.hook))
	p.Every(pollJobID, pollJobInterval).Handle(h.poll)
	p.Every(webhookJobID, webhookJobInterval).Handle(h.deliverWebhook)
}
