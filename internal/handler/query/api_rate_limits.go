package query

import (
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/reply"
)

// RateLimits 查询 GitHub API 的配额，逐项回复剩余次数、总限额和 UTC 重置时间。
// 查询失败时改为回复错误提示。
//
// 参数：
//   - c：提供 GitHub 请求上下文、当前会话的语言及回复接口。
//
// 成功回复配额或错误提示时返回 nil；回复失败时返回发送错误。
func (h *Handler) RateLimits(c *sdk.CommandContext) error {
	limits, err := h.api.RateLimits(c)
	if err != nil {
		return reply.GitHubError(c, err)
	}
	var lines []string
	for _, rate := range limits {
		lines = append(lines, c.T("github.rate", "name", rate.Name, "remaining", rate.Remaining, "limit", rate.Limit, "reset", rate.Reset.UTC().Format(time.RFC3339)))
	}
	return c.Reply(strings.Join(lines, "\n"))
}
