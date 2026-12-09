// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/notification"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/service"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// New 创建插件实例，分别装配聊天响应、后台通知和启动服务。
//
// 返回尚未启动的插件实例；每次调用都建立独立的服务和处理状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	store.RegisterMigrations(p)
	handler.Register(p)
	notification.Register(p)
	service.Register(p)
	return p
}
