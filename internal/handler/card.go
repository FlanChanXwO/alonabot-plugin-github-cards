package handler

import (
	"regexp"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

var githubLink = regexp.MustCompile(`https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`)

// card 在当前会话启用自动卡片时，为消息中的第一个 GitHub 仓库、Issue 或 PR 链接单独发送预览图。
// 会话未指定开关时使用插件默认值；预览图不引用原消息。
//
// 参数：
//   - c：提供当前会话身份及消息发送接口。
//   - e：待检查的新消息，从其消息链中提取文本。
//
// 没有匹配链接、开关关闭或发送成功时返回 nil；读取开关或发送失败时返回相应错误。
func (h *Handler) card(c *sdk.MessageContext, e *message.CreatedPayload) error {
	ref := githubLink.FindStringSubmatch(e.Chain.Text())
	if ref == nil {
		return nil
	}
	enabled, err := h.store.AutoLinks(c, store.Target{Instance: c.Instance(), Session: c.Session()}, h.config.AutoResolveLinks)
	if err != nil || !enabled {
		return err
	}
	// 独立发送，不附带平台的回复提醒、引用或前缀。
	_, err = c.Send(render.Card(strings.TrimRight(ref[1], ".")))
	return err
}
