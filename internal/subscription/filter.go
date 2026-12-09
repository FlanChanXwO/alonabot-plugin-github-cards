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

// EventName 把 GitHub 事件名转换为统一的订阅名。
func EventName(event string) string {
	if name := eventAliases[event]; name != "" {
		return name
	}
	return event
}

// ParseEvents 统一别名、排序并去重，让不同写法在订阅和取消订阅时命中同一条记录。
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

// Parse 接受 owner/repo、可选分支和逗号分隔事件。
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

// Allows 判断是否包含该事件，空事件列表表示全部。
func (f Filter) Allows(kind string) bool {
	return f.Events == "" || slices.Contains(strings.Split(f.Events, ","), kind)
}

// Label 生成用于聊天列表的订阅标签。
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
