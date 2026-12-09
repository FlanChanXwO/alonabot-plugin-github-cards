package githubcards

import (
	"errors"
	"slices"
	"strings"
)

// filter 的三个字段也是会话内的订阅键；events 为空表示不过滤事件。
type filter struct{ repo, branch, events string }

var eventAliases = map[string]string{
	"issue": "issues", "pr": "prs", "pulls": "prs", "pull_request": "prs",
	"commit": "commits", "push": "commits", "release": "releases",
}
var eventNames = []string{
	"issues", "prs", "commits", "releases", "issue_comment", "pull_request_review",
	"pull_request_review_comment", "pull_request_review_thread", "commit_comment",
	"discussion", "discussion_comment", "fork", "star", "create",
}

func eventName(event string) string {
	if name := eventAliases[event]; name != "" {
		return name
	}
	return event
}

// parseEvents 统一别名、排序并去重，让不同写法在订阅和取消订阅时命中同一条记录。
func parseEvents(input string) (string, bool) {
	var names []string
	for _, item := range strings.Split(strings.ToLower(input), ",") {
		name := eventName(strings.TrimSpace(item))
		if !slices.Contains(eventNames, name) {
			return "", false
		}
		names = append(names, name)
	}
	slices.Sort(names)
	return strings.Join(slices.Compact(names), ","), true
}

func parseFilter(input string) (filter, error) {
	parts := strings.Fields(input)
	invalid := errors.New("expected owner/repo [branch] [event,event]")
	if len(parts) < 1 || len(parts) > 3 {
		return filter{}, invalid
	}
	repoParts := strings.SplitN(parts[0], "/", 3)
	if len(repoParts) < 2 {
		return filter{}, invalid
	}
	f := filter{repo: strings.ToLower(strings.Join(repoParts[:2], "/"))}
	if !repoName.MatchString(f.repo) {
		return filter{}, invalid
	}
	if len(repoParts) == 3 {
		if len(parts) == 3 || repoParts[2] == "" {
			return filter{}, invalid
		}
		f.branch = repoParts[2]
	}
	switch {
	case len(parts) == 3:
		f.branch = parts[1]
		var ok bool
		if f.events, ok = parseEvents(parts[2]); !ok {
			return filter{}, invalid
		}
	case len(parts) == 2:
		// 单个可选参数优先按事件解析；例如分支也叫 release 时，用 owner/repo/release 明确指定。
		if events, ok := parseEvents(parts[1]); ok {
			f.events = events
		} else if f.branch == "" && !strings.Contains(parts[1], ",") {
			f.branch = parts[1]
		} else {
			return filter{}, invalid
		}
	}
	return f, nil
}

func (f filter) allows(kind string) bool {
	return f.events == "" || slices.Contains(strings.Split(f.events, ","), kind)
}

func (f filter) label() string {
	text := f.repo
	if f.branch != "" {
		text += " · " + f.branch
	}
	if f.events != "" {
		text += " · " + f.events
	}
	return text
}
