// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler"
)

// New 创建并注册 GitHub Cards 的命令、通知任务和 HTTP 回调。
//
// 返回尚未启动的插件实例；每次调用都建立独立的处理状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	handler.Register(p)
	return p
}
