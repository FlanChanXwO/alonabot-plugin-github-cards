// Package notification 处理轮询、Webhook 入队和后台投递。
package notification

import (
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/service"
)

// dispatcher 管理当前实例的通知模式和投递进度。
type dispatcher struct {
	services     *service.Services // 复用当前插件实例的共享服务。
	startedAt    time.Time
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex // 串行化轮询与 Webhook 投递任务。
}

// Register 注册 Webhook 入口和两个定时任务。
//
// 参数：
//   - p：承载 HTTP 路由和定时任务的 SDK 插件实例。
func Register(p *sdk.Plugin) {
	h := &dispatcher{services: service.For(p)}
	p.HTTP(http.MethodPost, webhookPath).Auth(web.AuthCallbackSignature).Handle(http.HandlerFunc(h.hook))
	p.Every(pollJobID, pollJobInterval).Handle(h.poll)
	p.Every(webhookJobID, webhookJobInterval).Handle(h.deliverWebhook)
}
