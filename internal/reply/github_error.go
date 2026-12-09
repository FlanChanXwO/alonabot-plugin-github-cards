// Package reply 记录并回复命令执行错误。
package reply

import (
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
)

// GitHubError 记录请求错误，并将错误原因作为本地化提示回复给用户。
//
// 参数：
//   - c：提供当前命令的语言和回复接口。
//   - err：要记录并展示的非 nil 错误。
//
// 提示发送成功时返回 nil，否则返回回复错误，而非传入的 err。
func GitHubError(c *sdk.CommandContext, err error) error {
	slog.Warn("GitHub API request failed", "error", err)
	return c.Reply(c.T("github.request_failed", "error", err.Error()))
}
