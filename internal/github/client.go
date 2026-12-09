// Package github 通过 GitHub REST API 查询公开仓库及其更新。
package github

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"
)

// Client 复用同一个 GitHub 客户端及其可选访问令牌。
type Client struct {
	api *gh.Client
}

// NewClient 在未提供令牌时使用匿名访问。
func NewClient(token string) (*Client, error) {
	var options []gh.ClientOptionsFunc
	if token != "" {
		options = append(options, gh.WithAuthToken(token))
	}
	api, err := gh.NewClient(options...)
	if err != nil {
		return nil, err
	}
	return &Client{api: api}, nil
}

var repoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9_.-]+$`)

// ValidRepoName 检查 owner/repo 的语法，不请求 GitHub。
func ValidRepoName(name string) bool { return repoName.MatchString(name) }

// PublicRepo 返回规范化的公开仓库名。即使令牌有私库权限，也不能把私库内容发到聊天中。
func (c *Client) PublicRepo(ctx context.Context, name string) (string, error) {
	if !ValidRepoName(name) {
		return "", fmt.Errorf("invalid repository: %q", name)
	}
	owner, repo, _ := strings.Cut(name, "/")
	data, _, err := c.api.Repositories.Get(ctx, owner, repo)
	if err != nil {
		return "", err
	}
	if data.GetPrivate() {
		return "", fmt.Errorf("private repository access is disabled in chat")
	}
	return strings.ToLower(data.GetFullName()), nil
}

// Issue 读取已经过 PublicRepo 检查的仓库中的议题。
func (c *Client) Issue(ctx context.Context, owner, repo string, number int) (*gh.Issue, error) {
	item, _, err := c.api.Issues.Get(ctx, owner, repo, number)
	return item, err
}

// PullRequest 调用 GitHub API 查询指定的拉取请求。
//
// # 参数
//
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - number：拉取请求编号，例如 #42 传入 42。
//
// # 返回值
//
// 成功时返回 *gh.PullRequest，失败时原样返回 API 错误。
//
// 本方法不检查仓库是否公开。只允许查询公开仓库时，先调用 [Client.PublicRepo]。
func (c *Client) PullRequest(ctx context.Context, owner, repo string, number int) (*gh.PullRequest, error) {
	item, _, err := c.api.PullRequests.Get(ctx, owner, repo, number)
	return item, err
}

// Readme 取得默认分支的 README，返回解码后的原文。
func (c *Client) Readme(ctx context.Context, owner, repo string) (string, error) {
	content, _, err := c.api.Repositories.GetReadme(ctx, owner, repo, nil)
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

// RateLimits 按 Core、Search、GraphQL 的顺序返回 GitHub 实际提供的配额。
func (c *Client) RateLimits(ctx context.Context) ([]RateLimit, error) {
	limits, _, err := c.api.RateLimit.Get(ctx)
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
