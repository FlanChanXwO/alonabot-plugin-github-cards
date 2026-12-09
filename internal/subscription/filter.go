// Package subscription parses and matches GitHub subscription filters without I/O.
package subscription

import (
	"errors"
	"slices"
	"strings"

	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
)

// Filter 的三个字段也是会话内的订阅键；events 为空表示不过滤事件。
type Filter struct{ Repo, Branch, Events string }

var eventAliases = map[string]string{
	"issue": "issues", "pr": "prs", "pulls": "prs", "pull_request": "prs",
	"commit": "commits", "push": "commits", "release": "releases",
}
var eventNames = []string{
	"issues", "prs", "commits", "releases", "issue_comment", "pull_request_review",
	"pull_request_review_comment", "pull_request_review_thread", "commit_comment",
	"discussion", "discussion_comment", "fork", "star", "create",
}

// EventName 将事件别名映射为订阅中保存的规范名称。
//
// 参数：
//   - event：GitHub 事件名或订阅命令接受的别名。
//
// 返回规范名称；没有对应别名时原样返回。
func EventName(event string) string {
	if name := eventAliases[event]; name != "" {
		return name
	}
	return event
}

// ParseEvents 将事件列表转换为可持久化的订阅键：忽略大小写和首尾空白，解析别名后再排序、去重。
//
// 参数：
//   - input：以逗号分隔的事件名或别名。
//
// 返回规范化的事件列表及是否有效；包含空项或未知事件时返回空串和 false。
func ParseEvents(input string) (string, bool) {
	var names []string
	for _, item := range strings.Split(strings.ToLower(input), ",") {
		name := EventName(strings.TrimSpace(item))
		if !slices.Contains(eventNames, name) {
			return "", false
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(slices.Compact(names), ","), true
}

// Parse 解析聊天命令中的仓库、分支和事件筛选条件。单个可选参数优先按事件解析；分支与事件同名时可写成 owner/repo/branch。
//
// 参数：
//   - input：订阅或取消订阅命令的原始参数，不含命令名。
//
// 返回规范化后的筛选条件；仓库名或参数组合不合法时返回错误。
func Parse(input string) (Filter, error) {
	parts := strings.Fields(input)
	invalid := errors.New("expected owner/repo [branch] [event,event]")
	if len(parts) < 1 || len(parts) > 3 {
		return Filter{}, invalid
	}
	repoParts := strings.SplitN(parts[0], "/", 3)
	if len(repoParts) < 2 {
		return Filter{}, invalid
	}
	f := Filter{Repo: strings.ToLower(strings.Join(repoParts[:2], "/"))}
	if !github.ValidRepoName(f.Repo) {
		return Filter{}, invalid
	}
	if len(repoParts) == 3 {
		if len(parts) == 3 || repoParts[2] == "" {
			return Filter{}, invalid
		}
		f.Branch = repoParts[2]
	}
	switch {
	case len(parts) == 3:
		f.Branch = parts[1]
		var ok bool
		if f.Events, ok = ParseEvents(parts[2]); !ok {
			return Filter{}, invalid
		}
	case len(parts) == 2:
		// 单个可选参数优先按事件解析；例如分支也叫 release 时，用 owner/repo/release 明确指定。
		if events, ok := ParseEvents(parts[1]); ok {
			f.Events = events
		} else if f.Branch == "" && !strings.Contains(parts[1], ",") {
			f.Branch = parts[1]
		} else {
			return Filter{}, invalid
		}
	}
	return f, nil
}

// Allows 判断订阅是否包含指定事件；未设置事件筛选条件时接受所有事件。
//
// 参数：
//   - kind：已转换为订阅规范名称的事件类型。
//
// 返回事件是否在此次订阅的范围内。
func (f Filter) Allows(kind string) bool {
	return f.Events == "" || slices.Contains(strings.Split(f.Events, ","), kind)
}

// Label 将订阅仓库和已设置的分支、事件组成聊天列表中的展示文本。
//
// 返回订阅的可读标签；未设置的字段不占用分隔符。
func (f Filter) Label() string {
	text := f.Repo
	if f.Branch != "" {
		text += " · " + f.Branch
	}
	if f.Events != "" {
		text += " · " + f.Events
	}
	return text
}
