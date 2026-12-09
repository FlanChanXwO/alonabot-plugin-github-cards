// Package repo 处理仓库查询、Issue、PR、README 和配额命令。
package repo

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/shared"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/render"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler 处理仓库查询、Issue、PR、README 和配额命令。
type Handler struct {
	API   *github.Client // 查询 GitHub 仓库及资源。
	Store *store.Store   // 访问当前插件的会话数据。
}

// Register 注册本组命令和位置参数。
//
// 参数：
//   - p：承载本组命令的 SDK 插件实例。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.pr)
	p.Command("ghreadme").Description("Read a repository README").
		Args("repository").Optional("repository").Handle(h.readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(h.limit)
}

// reference 从 Issue 或 PR 的引用中解析编号，并向 GitHub 确认目标是公开仓库。
// 只提供编号时优先使用会话的默认仓库；没有默认值时，只能回退到该会话唯一订阅的仓库。
//
// 参数：
//   - c：提供当前会话身份及请求上下文。
//   - ref：owner/repo#42、owner/repo/42、owner/repo 42 或单独的正整数编号。
//
// 成功时返回仓库所有者、仓库名、编号和 nil；引用无效、没有可用仓库、读取存储或 GitHub 查询失败时返回错误。
func (h *Handler) reference(c *sdk.CommandContext, ref string) (owner, repo string, number int, err error) {
	var name string
	if match := itemRef.FindStringSubmatch(ref); match != nil {
		name, ref = match[1], match[2]
	} else if number, err = strconv.Atoi(ref); err == nil && number > 0 {
		name, err = h.Store.ReferenceRepo(c, shared.Target(c))
		if err != nil {
			return "", "", 0, err
		}
	}
	number, err = strconv.Atoi(ref)
	if number < 1 || err != nil || name == "" {
		return "", "", 0, fmt.Errorf("specify owner/repo#number or set a default repository first")
	}
	name, err = h.API.PublicRepo(c, name)
	owner, repo, _ = strings.Cut(name, "/")
	return owner, repo, number, err
}

// issue 查询公开仓库中的 GitHub Issue，并以详情和预览图回复。
// 引用无效或查询失败时改为回复错误提示。
//
// 参数：
//   - c：提供当前会话、GitHub 请求上下文和回复接口。
//   - reference：完整引用（如 owner/repo#42）、单独的编号，或与 number 配合使用的仓库名。
//   - number：单独传入的 Issue 编号；reference 已包含编号时留空。
//
// 成功回复详情或错误提示时返回 nil；回复失败时返回发送错误。
func (h *Handler) issue(c *sdk.CommandContext, reference, number string) error {
	o, r, n, err := h.reference(c, strings.TrimSpace(reference+" "+number))
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	issue, err := h.API.Issue(c, o, r, n)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	text := c.T("github.issue", "number", n, "title", issue.GetTitle(), "state", issue.GetState(), "user", issue.GetUser().GetLogin(), "comments", issue.GetComments(), "url", issue.GetHTMLURL(), "body", issue.GetBody())
	return c.Reply(text, render.Card(fmt.Sprintf("%s/%s/issues/%d", o, r, n)))
}

// pr 查询公开仓库中的拉取请求，并以详情和预览图回复。
// 已合并的拉取请求显示为 merged；引用无效或查询失败时改为回复错误提示。
//
// 参数：
//   - c：提供当前会话、GitHub 请求上下文和回复接口。
//   - reference：完整引用（如 owner/repo#42）、单独的编号，或与 number 配合使用的仓库名。
//   - number：单独传入的 PR 编号；reference 已包含编号时留空。
//
// 成功回复详情或错误提示时返回 nil；回复失败时返回发送错误。
func (h *Handler) pr(c *sdk.CommandContext, reference, number string) error {
	o, r, n, err := h.reference(c, strings.TrimSpace(reference+" "+number))
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	pr, err := h.API.PullRequest(c, o, r, n)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	state := pr.GetState()
	if pr.GetMerged() {
		state = "merged"
	}
	text := c.T("github.pr", "number", n, "title", pr.GetTitle(), "state", state, "user", pr.GetUser().GetLogin(), "head", pr.GetHead().GetRef(), "base", pr.GetBase().GetRef(), "additions", pr.GetAdditions(), "deletions", pr.GetDeletions(), "url", pr.GetHTMLURL(), "body", pr.GetBody())
	return c.Reply(text, render.Card(fmt.Sprintf("%s/%s/pull/%d", o, r, n)))
}

// readme 获取公开仓库的 README，将其渲染成分页图片并发送到当前会话。
// 渲染页面或准备图片消息失败时改发完整文本；发送已准备好的图片失败时不再重发。
//
// 参数：
//   - c：提供 GitHub 请求、图片处理及会话发送所需的上下文。
//   - repository：包含 owner/repo 的命令参数；只读取首个以 #、空格或制表符分隔的片段。
//
// 成功发送内容、用法或 GitHub 错误提示时返回 nil；发送或回复失败时返回相应错误。
func (h *Handler) readme(c *sdk.CommandContext, repository string) error {
	name := strings.FieldsFunc(repository, func(r rune) bool { return r == '#' || r == ' ' || r == '\t' })
	if len(name) == 0 {
		return c.Reply(c.T("github.readme_usage"))
	}
	repo, err := h.API.PublicRepo(c, name[0])
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	o, r, _ := strings.Cut(repo, "/")
	body, err := h.API.Readme(c, o, r)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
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

// limit 查询 GitHub API 的配额，逐项回复剩余次数、总限额和 UTC 重置时间。
// 查询失败时改为回复错误提示。
//
// 参数：
//   - c：提供 GitHub 请求上下文、当前会话的语言及回复接口。
//
// 成功回复配额或错误提示时返回 nil；回复失败时返回发送错误。
func (h *Handler) limit(c *sdk.CommandContext) error {
	limits, err := h.API.RateLimits(c)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	var lines []string
	for _, rate := range limits {
		lines = append(lines, c.T("github.rate", "name", rate.Name, "remaining", rate.Remaining, "limit", rate.Limit, "reset", rate.Reset.UTC().Format(time.RFC3339)))
	}
	return c.Reply(strings.Join(lines, "\n"))
}
