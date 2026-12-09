// Package commandcontext 将 SDK 命令上下文转换为存储键和本地化错误回复。
package commandcontext

import (
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Target 取出当前聊天目标的存储键。
//
// 参数：
//   - c：当前命令的 SDK 上下文。
//
// 返回由适配器实例和会话地址组成的键。
func Target(c *sdk.CommandContext) store.Target {
	return store.Target{Instance: c.Instance(), Session: c.Session()}
}

// ReplyGitHubError 记录请求错误，并将错误原因作为本地化提示回复给用户。
//
// 参数：
//   - c：提供当前命令的语言和回复接口。
//   - err：要记录并展示的非 nil 错误。
//
// 提示发送成功时返回 nil，否则返回回复错误，而非传入的 err。
func ReplyGitHubError(c *sdk.CommandContext, err error) error {
	slog.Warn("GitHub API request failed", "error", err)
	return c.Reply(c.T("github.request_failed", "error", err.Error()))
}
