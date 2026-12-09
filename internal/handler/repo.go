package handler

import (
	"fmt"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var itemRef = regexp.MustCompile(`^([A-Za-z0-9-]+/[A-Za-z0-9_.-]+)[#/\s]+([0-9]+)$`)

func (h *Handler) reference(c *sdk.CommandContext, ref string) (owner, repo string, number int, err error) {
	var name string
	if match := itemRef.FindStringSubmatch(ref); match != nil {
		name, ref = match[1], match[2]
	} else if number, err = strconv.Atoi(ref); err == nil && number > 0 {
		name, err = h.store.ReferenceRepo(c, target(c))
		if err != nil {
			return "", "", 0, err
		}
	}
	number, err = strconv.Atoi(ref)
	if number < 1 || err != nil || name == "" {
		return "", "", 0, fmt.Errorf("specify owner/repo#number or set a default repository first")
	}
	name, err = h.api.PublicRepo(c, name)
	owner, repo, _ = strings.Cut(name, "/")
	return owner, repo, number, err
}

func githubFailure(c *sdk.CommandContext, err error) error {
	slog.Warn("GitHub API request failed", "error", err)
	return c.Reply(c.T("github.request_failed", "error", err.Error()))
}

func (h *Handler) issue(c *sdk.CommandContext, reference, number string) error {
	o, r, n, err := h.reference(c, strings.TrimSpace(reference+" "+number))
	if err != nil {
		return githubFailure(c, err)
	}
	issue, err := h.api.Issue(c, o, r, n)
	if err != nil {
		return githubFailure(c, err)
	}
	text := c.T("github.issue", "number", n, "title", issue.GetTitle(), "state", issue.GetState(), "user", issue.GetUser().GetLogin(), "comments", issue.GetComments(), "url", issue.GetHTMLURL(), "body", issue.GetBody())
	return c.Reply(text, render.Card(fmt.Sprintf("%s/%s/issues/%d", o, r, n)))
}

func (h *Handler) pr(c *sdk.CommandContext, reference, number string) error {
	o, r, n, err := h.reference(c, strings.TrimSpace(reference+" "+number))
	if err != nil {
		return githubFailure(c, err)
	}
	pr, err := h.api.PullRequest(c, o, r, n)
	if err != nil {
		return githubFailure(c, err)
	}
	state := pr.GetState()
	if pr.GetMerged() {
		state = "merged"
	}
	text := c.T("github.pr", "number", n, "title", pr.GetTitle(), "state", state, "user", pr.GetUser().GetLogin(), "head", pr.GetHead().GetRef(), "base", pr.GetBase().GetRef(), "additions", pr.GetAdditions(), "deletions", pr.GetDeletions(), "url", pr.GetHTMLURL(), "body", pr.GetBody())
	return c.Reply(text, render.Card(fmt.Sprintf("%s/%s/pull/%d", o, r, n)))
}

func (h *Handler) readme(c *sdk.CommandContext, repository string) error {
	name := strings.FieldsFunc(repository, func(r rune) bool { return r == '#' || r == ' ' || r == '\t' })
	if len(name) == 0 {
		return c.Reply(c.T("github.readme_usage"))
	}
	repo, err := h.api.PublicRepo(c, name[0])
	if err != nil {
		return githubFailure(c, err)
	}
	o, r, _ := strings.Cut(repo, "/")
	body, err := h.api.Readme(c, o, r)
	if err != nil {
		return githubFailure(c, err)
	}
	full := repo + " README\n\n" + body
	var images message.Chain
	pages, err := render.Readme(full)
	if err == nil {
		for _, page := range pages {
			var image message.Segment
			image, err = media.Image(c, page)
			if err != nil {
				break
			}
			images = append(images, image)
		}
	}
	if err != nil {
		slog.Warn("GitHub README image rendering failed; sending the full text", "error", err)
		return c.Reply(full)
	}
	_, err = c.Send(images)
	return err
}

func (h *Handler) limit(c *sdk.CommandContext) error {
	limits, err := h.api.RateLimits(c)
	if err != nil {
		return githubFailure(c, err)
	}
	var lines []string
	for _, rate := range limits {
		lines = append(lines, c.T("github.rate", "name", rate.Name, "remaining", rate.Remaining, "limit", rate.Limit, "reset", rate.Reset.UTC().Format(time.RFC3339)))
	}
	return c.Reply(strings.Join(lines, "\n"))
}
