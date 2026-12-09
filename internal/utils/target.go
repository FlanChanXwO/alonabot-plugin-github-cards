package utils

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Target 取出命令所在的适配器实例与会话地址，供存储定位当前会话。
//
// 参数：
//   - c：当前命令的 SDK 上下文。
//
// 返回由实例和会话地址组成的存储键。
func Target(c *sdk.CommandContext) store.Target {
	return store.Target{Instance: c.Instance(), Session: c.Session()}
}
