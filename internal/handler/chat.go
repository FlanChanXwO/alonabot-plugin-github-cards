package handler

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	"strings"
)

func (h *Handler) link(c *sdk.CommandContext, value string) error {
	state := strings.ToLower(strings.TrimSpace(value))
	if state != "on" && state != "off" {
		return c.Reply(c.T("github.link_usage"))
	}
	if err := h.store.SetAutoLinks(c, target(c), state == "on"); err != nil {
		return err
	}
	return c.Reply(c.T("github.link_status", "state", state))
}

func (h *Handler) defaultRepo(c *sdk.CommandContext, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		repo, found, err := h.store.DefaultRepo(c, target(c))
		if err != nil {
			return err
		}
		if !found {
			return c.Reply(c.T("github.default_none"))
		}
		return c.Reply(c.T("github.default_repo", "repo", repo))
	}
	name, err := h.api.PublicRepo(c, name)
	if err != nil {
		return githubFailure(c, err)
	}
	if err := h.store.SetDefaultRepo(c, target(c), name); err != nil {
		return err
	}
	return c.Reply(c.T("github.default_repo", "repo", name))
}
