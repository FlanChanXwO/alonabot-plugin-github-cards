// Package chat 处理当前会话的卡片开关和默认仓库命令。
package chat

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/handler/shared"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler 处理当前会话的卡片开关和默认仓库命令。
type Handler struct {
	API   *github.Client // 查询 GitHub 仓库及资源。
	Store *store.Store   // 访问当前插件的会话数据。
}

// Register 注册本组命令和位置参数。
//
// 参数：
//   - p：承载本组命令的 SDK 插件实例。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").
		Args("state").Optional("state").Handle(h.link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").
		Args("repository").Optional("repository").Handle(h.defaultRepo)
}

// link 设置当前会话的 GitHub 链接自动预览开关，并回复设置结果。
// 输入无效时不修改设置，只回复用法。
//
// 参数：
//   - c：标识要修改的会话，并用于回复命令。
//   - value：on 表示开启，off 表示关闭，忽略大小写和首尾空白。
//
// 成功回复时返回 nil；保存设置或回复失败时返回相应错误。
func (h *Handler) link(c *sdk.CommandContext, value string) error {
	state := strings.ToLower(strings.TrimSpace(value))
	if state != "on" && state != "off" {
		return c.Reply(c.T("github.link_usage"))
	}
	if err := h.Store.SetAutoLinks(c, shared.Target(c), state == "on"); err != nil {
		return err
	}
	return c.Reply(c.T("github.link_status", "state", state))
}

// defaultRepo 查询或设置当前会话的默认 GitHub 仓库。
// 设置前向 GitHub 确认仓库公开，并保存 API 返回的仓库名。
//
// 参数：
//   - c：标识当前会话，并用于查询 GitHub 和回复命令。
//   - name：要设为默认值的 owner/repo；留空则查询当前设置。
//
// 成功回复查询结果、设置结果或 GitHub 错误提示时返回 nil；读写设置或回复失败时返回相应错误。
func (h *Handler) defaultRepo(c *sdk.CommandContext, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		repo, found, err := h.Store.DefaultRepo(c, shared.Target(c))
		if err != nil {
			return err
		}
		if !found {
			return c.Reply(c.T("github.default_none"))
		}
		return c.Reply(c.T("github.default_repo", "repo", repo))
	}
	name, err := h.API.PublicRepo(c, name)
	if err != nil {
		return shared.ReplyGitHubError(c, err)
	}
	if err := h.Store.SetDefaultRepo(c, shared.Target(c), name); err != nil {
		return err
	}
	return c.Reply(c.T("github.default_repo", "repo", name))
}
