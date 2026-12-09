// Package card 为匹配的 GitHub 链接发送预览。
package card

import (
	"regexp"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler 为当前会话提供 GitHub 自动卡片响应。
type Handler struct {
	Store          *store.Store // 读取当前会话的预览开关。
	DefaultEnabled bool
}

// Register 组装 SDK 正则规则和预览响应。
//
// 参数：
//   - p：承载自动卡片路由的 SDK 插件实例。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Regex(githubLinkPattern).ID(linkRouteID).Rule(h.allowCard).Handle(h.card)
}

// allowCard 保留按会话生效的触发词和自动卡片开关。关闭时不让正则路由消费消息。
//
// 参数：
//   - c：提供当前会话、文本和生效的插件配置。
//
// 返回是否发送卡片；读取开关失败时返回错误。
func (h *Handler) allowCard(c *sdk.RuleContext) (bool, error) {
	for _, word := range c.Config().Strings(linkTriggerConfig) {
		if word == "" {
			continue
		}
		matched, err := regexp.MatchString("(?i)"+regexp.QuoteMeta(word), c.Text())
		if err != nil {
			return false, err
		}
		if matched {
			return h.Store.AutoLinks(c, store.Target{Instance: c.Instance(), Session: c.Session()}, h.DefaultEnabled)
		}
	}
	return false, nil
}

// card 为 SDK 正则匹配到的第一个 GitHub 仓库、Issue 或 PR 链接发送独立预览图。
//
// 参数：
//   - c：提供 SDK 的链接捕获组和当前会话的发送接口。
//
// 发送失败时返回错误。
func (h *Handler) card(c *sdk.RegexContext) error {
	_, err := c.Send(render.Card(strings.TrimRight(c.Match()[1], ".")))
	return err
}
