package github

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	gh "github.com/google/go-github/v93/github"
)

// Update 是可投递的仓库事件；ID 沿用历史格式以便跨版本去重，At 是 Unix 秒。
type Update struct {
	Kind, ID string
	At       int64
	Title    string
	URL      string
	Number   int
	Tag      string
}

// IssuesSince 按创建时间倒序分页。一旦遇到早于游标的议题，后续页也不需要再请求。
func (c *Client) IssuesSince(ctx context.Context, owner, repo string, since int64) ([]Update, error) {
	opts := &gh.IssueListByRepoOptions{State: "all", Sort: "created", Direction: "desc", Since: time.Unix(since-1, 0).UTC(), ListOptions: gh.ListOptions{PerPage: 100}}
	var out []Update
	for {
		items, resp, err := c.api.Issues.ListByRepo(ctx, owner, repo, opts)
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

// CommitsSince 读取指定分支的提交，branch 为空时由 GitHub 选择默认分支。
func (c *Client) CommitsSince(ctx context.Context, owner, repo, branch string, since int64) ([]Update, error) {
	opts := &gh.CommitsListOptions{SHA: branch, Since: time.Unix(since-1, 0).UTC(), ListOptions: gh.ListOptions{PerPage: 100}}
	var out []Update
	for {
		items, resp, err := c.api.Repositories.ListCommits(ctx, owner, repo, opts)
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

// ReleasesSince 排除草稿并逐页检查发布时间，不能把遇到旧版本当作分页终点。
func (c *Client) ReleasesSince(ctx context.Context, owner, repo string, since int64) ([]Update, error) {
	opts := &gh.ListOptions{PerPage: 100}
	var out []Update
	for {
		items, resp, err := c.api.Repositories.ListReleases(ctx, owner, repo, opts)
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
