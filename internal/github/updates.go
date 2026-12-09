package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"
)

// updatesPerPage 使用 GitHub 列表接口允许的单页上限，减少轮询请求次数。
const updatesPerPage = 100

// Update 提供轮询通知所需的 GitHub 仓库事件信息。
type Update struct {
	Kind string // 决定事件筛选与通知文案。
	ID   string // 沿用既有格式的投递去重键。
	At   int64  // 参与轮询比较的事件时间，单位为 Unix 秒。

	Title  string
	URL    string
	Number int
	Tag    string
}

// IssuesSince 分页读取自指定时间起创建的议题和拉取请求。
// 按创建时间倒序读取；遇到早于起点的记录后停止翻页。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - since：轮询起点，单位为 Unix 秒。
//
// 返回：包含起点在内的更新；某页请求失败时返回此前已读的更新和错误。
func (c *Client) IssuesSince(ctx context.Context, owner, repo string, since int64) ([]Update, error) {
	api := c.api.Load()
	opts := &gh.IssueListByRepoOptions{State: "all", Sort: "created", Direction: "desc", Since: time.Unix(since-1, 0).UTC(), ListOptions: gh.ListOptions{PerPage: updatesPerPage}}
	var out []Update
	for {
		items, resp, err := api.Issues.ListByRepo(ctx, owner, repo, opts)
		if err != nil {
			return out, err
		}
		for _, item := range items {
			at := item.GetCreatedAt().Unix()
			if at < since {
				return out, nil
			}
			kind := "issues"
			if item.IsPullRequest() {
				kind = "prs"
			}
			out = append(out, Update{
				Kind: kind, ID: fmt.Sprintf("%s:%d", kind, item.GetNumber()), At: at,
				Number: item.GetNumber(), Title: item.GetTitle(), URL: item.GetHTMLURL(),
			})
		}
		if resp.NextPage == 0 {
			return out, nil
		}
		opts.ListOptions.Page = resp.NextPage
	}
}

// CommitsSince 分页读取分支上的提交并提取首行标题。
// 为保留边界上的提交，向 GitHub 查询时起点提前一秒；最终时间窗口由调用方筛选。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - branch：分支名；为空时使用仓库的默认分支。
//   - since：轮询起点，单位为 Unix 秒。
//
// 返回：已读的提交；空仓库的 409 响应不算错误，其他分页失败返回已读提交和错误。
func (c *Client) CommitsSince(ctx context.Context, owner, repo, branch string, since int64) ([]Update, error) {
	api := c.api.Load()
	opts := &gh.CommitsListOptions{SHA: branch, Since: time.Unix(since-1, 0).UTC(), ListOptions: gh.ListOptions{PerPage: updatesPerPage}}
	var out []Update
	for {
		items, resp, err := api.Repositories.ListCommits(ctx, owner, repo, opts)
		// 空仓库没有提交；GitHub 在此接口用 409 而不是空列表表示。
		if resp != nil && resp.StatusCode == http.StatusConflict {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		for _, item := range items {
			commit := item.GetCommit()
			title, _, _ := strings.Cut(commit.GetMessage(), "\n")
			out = append(out, Update{
				Kind: "commits", ID: "commit:" + item.GetSHA(), At: commit.GetCommitter().GetDate().Unix(),
				Title: title, URL: item.GetHTMLURL(),
			})
		}
		if resp.NextPage == 0 {
			return out, nil
		}
		opts.Page = resp.NextPage
	}
}

// ReleasesSince 分页读取自指定时间起发布的非草稿版本。
// 按发布时间筛选每一页；遇到较旧版本不代表后续页没有更新。
//
// 参数：
//   - ctx：控制请求的取消和超时。
//   - owner：仓库所属的用户或组织名。
//   - repo：仓库名，不含 owner。
//   - since：轮询起点，单位为 Unix 秒。
//
// 返回：包含起点在内的发布记录；某页请求失败时返回此前已读的记录和错误。
func (c *Client) ReleasesSince(ctx context.Context, owner, repo string, since int64) ([]Update, error) {
	api := c.api.Load()
	opts := &gh.ListOptions{PerPage: updatesPerPage}
	var out []Update
	for {
		items, resp, err := api.Repositories.ListReleases(ctx, owner, repo, opts)
		if err != nil {
			return out, err
		}
		for _, item := range items {
			at := item.GetPublishedAt().Unix()
			if item.GetDraft() || at < since {
				continue
			}
			out = append(out, Update{
				Kind: "releases", ID: fmt.Sprintf("release:%d", item.GetID()), At: at,
				Title: item.GetName(), Tag: item.GetTagName(), URL: item.GetHTMLURL(),
			})
		}
		if resp.NextPage == 0 {
			return out, nil
		}
		opts.Page = resp.NextPage
	}
}
