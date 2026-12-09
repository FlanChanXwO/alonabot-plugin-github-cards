package notification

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

// poll 在轮询模式下按配置间隔检查 GitHub 更新；Webhook 模式只记录模式，不拉取。
//
// 参数：
//   - c：本轮 Core 定时任务的调用与取消上下文。
//
// 返回模式写入或轮询错误；本轮不执行轮询时返回 nil。
func (h *dispatcher) poll(c *sdk.TaskContext) error {
	if !h.polls.TryLock() {
		return nil
	}
	defer h.polls.Unlock()
	if !h.modeRecorded {
		if err := h.services.Store.RecordMode(c, h.services.Config.WebhookEnabled); err != nil {
			return err
		}
		h.modeRecorded = true
	}
	if h.services.Config.WebhookEnabled {
		return nil
	}
	// 以本轮启动时间为基准，不占用 SDK 的额外生命周期回调。
	if startedAt := h.services.StartedAt; !h.startedAt.Equal(startedAt) {
		h.startedAt = startedAt
		h.nextPoll = startedAt.Add(h.services.Config.PollInterval - pollJobInterval)
	}
	now := time.Now()
	if now.Before(h.nextPoll) {
		return nil
	}
	h.nextPoll = now.Add(h.services.Config.PollInterval - pollingTickAllowance)
	return h.pollUpdates(c, now.Unix())
}

// pollUpdates 把待投递的订阅按仓库分组，逐仓库处理并合并错误。
//
// 参数：
//   - ctx：控制 SQLite 查询、API 请求及发送的取消。
//   - cutoff：本轮包含的最晚事件时间，Unix 秒。
//
// 返回读取订阅的错误，或各仓库错误的合并结果。
func (h *dispatcher) pollUpdates(ctx context.Context, cutoff int64) error {
	subs, err := h.services.Store.ForPolling(ctx)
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

// pollRepo 合并同一仓库的查询，仅在对应订阅的查询和投递成功后推进游标。
//
// 参数：
//   - ctx：控制查询和投递的取消。
//   - group：属于同一仓库的非空订阅列表。
//   - cutoff：本轮包含的最晚事件时间，Unix 秒。
//
// 返回仓库访问错误或该组订阅的合并错误。
func (h *dispatcher) pollRepo(ctx context.Context, group []store.Subscription, cutoff int64) error {
	// 1. 取各订阅最早的游标，按仓库和分支分别合并查询范围。
	repo := group[0].Repo
	if _, err := h.services.API.PublicRepo(ctx, repo); err != nil {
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
		repoItems, issueErr = h.services.API.IssuesSince(ctx, owner, name, base.since)
	}
	if base.needed["releases"] {
		releases, err := h.services.API.ReleasesSince(ctx, owner, name, base.since)
		releaseErr = err
		repoItems = append(repoItems, releases...)
	}
	type branchResult struct {
		updates []github.Update
		err     error
	}
	commits := map[string]branchResult{}
	for branch, since := range branches {
		items, err := h.services.API.CommitsSince(ctx, owner, name, branch, since)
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
			if err := h.notify(ctx, sub.Target, pollDeliveryKeyPrefix+repo+":"+item.ID, updateText(ctx, repo, item)); err != nil {
				prior = errors.Join(prior, err)
			}
		}
		if prior != nil {
			errs = append(errs, prior)
			continue
		}
		if err := h.services.Store.Advance(ctx, sub, cutoff); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// updateText 将仓库更新格式化为当前语言的通知；不改变事件去重键。
//
// 参数：
//   - ctx：提供插件的本地化上下文。
//   - repo：通知中显示的 owner/repo 名称。
//   - item：GitHub 返回的更新记录。
//
// 返回通知文本；不支持的更新类型返回空串。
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
