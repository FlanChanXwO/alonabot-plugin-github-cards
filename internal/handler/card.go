package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"regexp"
	"strings"
)

var githubLink = regexp.MustCompile(`https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`)

func (h *Handler) card(c *sdk.MessageContext, e *message.CreatedPayload) error {
	ref := githubLink.FindStringSubmatch(e.Chain.Text())
	if ref == nil {
		return nil
	}
	enabled, err := h.store.AutoLinks(c, target(c), h.config.AutoResolveLinks)
	if err != nil || !enabled {
		return err
	}
	// 独立发送，不附带平台的回复提醒、引用或前缀。
	_, err = c.Send(render.Card(strings.TrimRight(ref[1], ".")))
	return err
}
