// Package plugin 提供插件的公开构造入口。
package plugin

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/githubcards"
)

// New 创建独立插件并登记其处理函数与状态。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	githubcards.Register(p)
	return p
}
