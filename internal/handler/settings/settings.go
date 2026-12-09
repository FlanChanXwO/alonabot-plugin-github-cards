// Package settings 处理聊天目标的预览开关与默认仓库命令。
package settings

import (
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/errors"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler 处理当前会话的预览开关和默认仓库。
type Handler struct {
	api   *github.Client // 查询公开仓库及其资源。
	store *store.Store   // 访问当前会话的持久数据。
}

// New 装配会话设置命令的处理器。
//
// 返回新的处理器实例，与其他处理器共用 GitHub 客户端和会话存储。
func New() *Handler {
	return &Handler{api: github.Current(), store: store.Current()}
}

// SetAutoPreview 设置当前会话的 GitHub 链接自动预览开关，并回复设置结果。
// 输入无效时不修改设置，只回复用法。
//
// 参数：
//   - c：标识要修改的会话，并用于回复命令。
//   - value：on 表示开启，off 表示关闭，忽略大小写和首尾空白。
//
// 成功回复时返回 nil；保存设置或回复失败时返回相应错误。
func (h *Handler) SetAutoPreview(c *sdk.CommandContext, value string) error {
	state := strings.ToLower(strings.TrimSpace(value))
	enabled := state == "on"
	if !enabled && state != "off" {
		return c.Reply(c.T("github.link_usage"))
	}
	if err := h.store.SetAutoLinks(c, store.Target{Instance: c.Instance(), Session: c.Session()}, enabled); err != nil {
		return err
	}

	statusKey := "github.link_off"
	if enabled {
		statusKey = "github.link_on"
	}
	return c.Reply(c.T("github.link_status", "state", c.T(statusKey)))
}

// DefaultRepository 查询或设置当前会话的默认 GitHub 仓库。
// 设置前向 GitHub 确认仓库公开，并保存 API 返回的仓库名。
//
// 参数：
//   - c：标识当前会话，并用于查询 GitHub 和回复命令。
//   - name：要设为默认值的 owner/repo；留空则查询当前设置。
//
// 成功回复查询结果、设置结果或 GitHub 错误提示时返回 nil；读写设置或回复失败时返回相应错误。
func (h *Handler) DefaultRepository(c *sdk.CommandContext, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		repo, found, err := h.store.DefaultRepo(c, store.Target{Instance: c.Instance(), Session: c.Session()})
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
		return errors.HandleErr(c, err)
	}
	if err := h.store.SetDefaultRepo(c, store.Target{Instance: c.Instance(), Session: c.Session()}, name); err != nil {
		return err
	}
	return c.Reply(c.T("github.default_repo", "repo", name))
}
