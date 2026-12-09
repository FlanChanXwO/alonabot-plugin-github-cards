package handler

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/i18n"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

type window struct {
	since  int64
	needed map[string]bool
}

func (h *Handler) poll(c *sdk.TaskContext) error {
	if !h.polls.TryLock() {
		return nil
	}
	defer h.polls.Unlock()
	if !h.modeRecorded {
		if err := h.store.RecordMode(c, h.config.WebhookEnabled); err != nil {
			return err
		}
		h.modeRecorded = true
	}
	if h.config.WebhookEnabled {
		return nil
	}
	now := time.Now()
	if now.Before(h.nextPoll) {
		return nil
	}
	h.nextPoll = now.Add(h.config.PollInterval - time.Second)
	return h.pollUpdates(c, now.Unix())
}

func (h *Handler) pollUpdates(ctx context.Context, cutoff int64) error {
	subs, err := h.store.ForPolling(ctx)
	if err != nil {
		return err
	}
	var problems []error
	// 仓库级事件按仓库查询，提交按分支查询；会话各自推进游标。
	for len(subs) > 0 {
		end := 1
		for end < len(subs) && subs[end].Repo == subs[0].Repo {
			end++
		}
		group := subs[:end]
		subs = subs[end:]
		if err := h.pollRepo(ctx, group, cutoff); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", group[0].Repo, err))
		}
	}
	return errors.Join(problems...)
}

// pollRepo 合并同一仓库的查询，但仅在对应订阅的查询和投递都成功后推进游标。
func (h *Handler) pollRepo(ctx context.Context, group []store.Subscription, cutoff int64) error {
	// 1. 取各订阅最早的游标，按仓库和分支分别合并查询范围。
	repo := group[0].Repo
	if _, err := h.api.PublicRepo(ctx, repo); err != nil {
		return err
	}
	owner, name, _ := strings.Cut(repo, "/")
	base := window{since: cutoff, needed: map[string]bool{}}
	branches := map[string]int64{}
	for _, sub := range group {
		if sub.Since > cutoff {
			continue
		}
		base.since = min(base.since, sub.Since)
		for _, kind := range []string{"issues", "prs", "releases"} {
			base.needed[kind] = base.needed[kind] || sub.Allows(kind)
		}
		if sub.Allows("commits") {
			if since, ok := branches[sub.Branch]; !ok || sub.Since < since {
				branches[sub.Branch] = sub.Since
			}
		}
	}
	// 2. 每种来源只请求一次，分别保留其结果和错误。
	var repoItems []github.Update
	var issueErr, releaseErr error
	if base.needed["issues"] || base.needed["prs"] {
		repoItems, issueErr = h.api.IssuesSince(ctx, owner, name, base.since)
	}
	if base.needed["releases"] {
		releases, err := h.api.ReleasesSince(ctx, owner, name, base.since)
		releaseErr = err
		repoItems = append(repoItems, releases...)
	}
	type branchResult struct {
		updates []github.Update
		err     error
	}
	commits := map[string]branchResult{}
	for branch, since := range branches {
		items, err := h.api.CommitsSince(ctx, owner, name, branch, since)
		commits[branch] = branchResult{items, err}
	}
	// 3. 按各订阅自己的游标与筛选条件投递；保留失败来源的游标供下轮继续。
	var errs []error
	for _, sub := range group {
		if sub.Since > cutoff {
			continue
		}
		var prior error
		if sub.Allows("issues") || sub.Allows("prs") {
			prior = errors.Join(prior, issueErr)
		}
		if sub.Allows("releases") {
			prior = errors.Join(prior, releaseErr)
		}
		items := slices.Clone(repoItems)
		if sub.Allows("commits") {
			result := commits[sub.Branch]
			prior = errors.Join(prior, result.err)
			items = append(items, result.updates...)
		}
		slices.SortStableFunc(items, func(a, b github.Update) int {
			if a.At < b.At {
				return -1
			}
			if a.At > b.At {
				return 1
			}
			return 0
		})
		for _, item := range items {
			if item.At < sub.Since || item.At > cutoff || !sub.Allows(item.Kind) {
				continue
			}
			if err := h.notify(ctx, sub.Target, "poll:"+repo+":"+item.ID, updateText(ctx, repo, item)); err != nil {
				prior = errors.Join(prior, err)
			}
		}
		if prior != nil {
			errs = append(errs, prior)
			continue
		}
		if err := h.store.Advance(ctx, sub, cutoff); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// updateText 在响应层选择语言；事件 ID 和源数据与语言无关。
func updateText(ctx context.Context, repo string, item github.Update) string {
	switch item.Kind {
	case "issues", "prs":
		label := "Issue"
		if item.Kind == "prs" {
			label = "PR"
		}
		return i18n.T(ctx, "github.new_issue", "repo", repo, "label", label, "number", item.Number, "title", item.Title, "url", item.URL)
	case "commits":
		return i18n.T(ctx, "github.new_commit", "repo", repo, "title", item.Title, "url", item.URL)
	case "releases":
		return i18n.T(ctx, "github.new_release", "repo", repo, "tag", item.Tag, "title", item.Title, "url", item.URL)
	}
	return ""
}
