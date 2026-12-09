package handler

import (
	"regexp"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// previewHandler 处理会话中的 GitHub 链接预览。
type previewHandler struct {
	store *store.Store // 访问当前会话的持久数据。
}

// newPreviewHandler 装配读取会话预览开关的链接卡片处理器。
//
// 返回新的处理器实例，与其他处理器共用会话存储。
func newPreviewHandler() *previewHandler {
	return &previewHandler{store: store.Current()}
}

const (
	linkTriggerConfig = "github_link_trigger"
)

// allowPreview 检查触发词及当前聊天目标的预览开关。规则未通过时正则路由不消费消息。
//
// 参数：
//   - c：提供当前会话、文本和生效的插件配置。
//
// 返回是否发送卡片；读取开关失败时返回错误。
func (h *previewHandler) allowPreview(c *sdk.RuleContext) (bool, error) {
	for _, word := range c.Config().Strings(linkTriggerConfig) {
		if word == "" {
			continue
		}
		matched, err := regexp.MatchString("(?i)"+regexp.QuoteMeta(word), c.Text())
		if err != nil {
			return false, err
		}
		if matched {
			return h.store.AutoLinks(c, store.Target{Instance: c.Instance(), Session: c.Session()}, config.Current().AutoResolveLinks)
		}
	}
	return false, nil
}

// sendPreview 为 SDK 正则匹配到的第一个 GitHub 仓库、Issue 或 PR 链接发送独立预览图。
//
// 参数：
//   - c：提供 SDK 的链接捕获组和当前会话的发送接口。
//
// 发送失败时返回错误。
func (h *previewHandler) sendPreview(c *sdk.RegexContext) error {
	_, err := c.Send(render.Card(strings.TrimRight(c.Match()[1], ".")))
	return err
}
