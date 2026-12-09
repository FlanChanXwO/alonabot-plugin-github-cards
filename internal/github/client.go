// Package github 通过 GitHub REST API 查询仓库及其更新，并提供公开性检查。
package github

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	gh "github.com/google/go-github/v93/github"
)

// Client 管理向 GitHub 发起请求所使用的客户端。
type Client struct {
	api atomic.Pointer[gh.Client] // 启动时配置令牌，处理请求时只读。
}

// processClient 保存插件进程复用的 GitHub 客户端。
var processClient Client

// Current 返回进程内复用的 GitHub 客户端对象。
func Current() *Client { return &processClient }

// Initialize 为本次启动配置进程内共享的 GitHub 客户端。
//
// 参数：
//   - token：GitHub 访问令牌；空字符串表示匿名访问。
//
// 创建客户端失败时返回错误。
func (c *Client) Initialize(token string) error {
	var options []gh.ClientOptionsFunc
	if token != "" {
		options = append(options, gh.WithAuthToken(token))
	}
	api, err := gh.NewClient(options...)
	if err != nil {
		return err
	}
	c.api.Store(api)
	return nil
}

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9_.-]+$`)

// ValidRepoName 检查仓库名是否符合插件接受的 owner/repo 格式。
// 此检查不会访问 GitHub。
//
// 参数：
//   - name：待检查的完整仓库名。
//
// 返回：格式符合时为 true；不代表仓库存在或公开。
func ValidRepoName(name string) bool { return repoName.MatchString(name) }

// PublicRepo 向 GitHub 确认仓库是否公开，并取得规范名称。
// 即使令牌可以访问私有仓库，也不返回其名称。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - name：待验证的 owner/repo。
//
// 返回：小写的完整仓库名；名称格式无效、请求失败或仓库私有时返回空字符串和错误。
func (c *Client) PublicRepo(ctx context.Context, name string) (string, error) {
	if !ValidRepoName(name) {
		return "", fmt.Errorf("invalid repository: %q", name)
	}
	owner, repo, _ := strings.Cut(name, "/")
	data, _, err := c.api.Load().Repositories.Get(ctx, owner, repo)
	if err != nil {
		return "", err
	}
	if data.GetPrivate() {
		return "", fmt.Errorf("private repository access is disabled in chat")
	}
	return strings.ToLower(data.GetFullName()), nil
}

// Issue 按编号查询指定仓库的议题。
// 本方法不检查仓库可见性；用于聊天时先调用 [Client.PublicRepo]。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - number：仓库内的议题编号。
//
// 返回：GitHub 返回的议题；请求失败时原样返回错误。
func (c *Client) Issue(ctx context.Context, owner, repo string, number int) (*gh.Issue, error) {
	item, _, err := c.api.Load().Issues.Get(ctx, owner, repo, number)
	return item, err
}

// PullRequest 调用 GitHub API 查询指定的拉取请求。
// 此方法不检查仓库是否公开；如果只允许查询公开仓库，先调用 [Client.PublicRepo]。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - number：拉取请求编号，例如 #42 传入 42。
//
// 成功时返回 *gh.PullRequest；请求失败时原样返回错误。
func (c *Client) PullRequest(ctx context.Context, owner, repo string, number int) (*gh.PullRequest, error) {
	item, _, err := c.api.Load().PullRequests.Get(ctx, owner, repo, number)
	return item, err
}

// Readme 获取并解码仓库默认分支的 README。
// 本方法不检查仓库可见性；用于聊天时先调用 [Client.PublicRepo]。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//
// 返回：README 原文；请求或解码失败时返回错误。
func (c *Client) Readme(ctx context.Context, owner, repo string) (string, error) {
	content, _, err := c.api.Load().Repositories.GetReadme(ctx, owner, repo, nil)
	if err != nil {
		return "", err
	}
	return content.GetContent()
}

// RateLimit 保留聊天命令所展示的 GitHub 配额类别、余量和重置时间。
type RateLimit struct {
	Name      string
	Remaining int
	Limit     int
	Reset     time.Time
}

// RateLimits 查询当前客户端的 GitHub API 配额。
// 只列出 GitHub 实际提供的类别，顺序为 Core、Search、GraphQL。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//
// 返回：各类别的余量、上限和重置时间；请求失败时返回 nil 和错误。
func (c *Client) RateLimits(ctx context.Context) ([]RateLimit, error) {
	limits, _, err := c.api.Load().RateLimit.Get(ctx)
	if err != nil {
		return nil, err
	}
	var result []RateLimit
	for _, item := range []struct {
		name string
		rate *gh.Rate
	}{{"Core", limits.Core}, {"Search", limits.Search}, {"GraphQL", limits.GraphQL}} {
		if item.rate != nil {
			result = append(result, RateLimit{Name: item.name, Remaining: item.rate.Remaining, Limit: item.rate.Limit, Reset: item.rate.Reset.Time})
		}
	}
	return result, nil
}
