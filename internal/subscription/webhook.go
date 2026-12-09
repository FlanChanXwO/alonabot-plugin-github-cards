package subscription

import (
	"slices"
	"strings"
)

// branchRefPrefix 标识 GitHub 载荷中的分支引用；标签等其他引用不用于匹配订阅分支。
const branchRefPrefix = "refs/heads/"

// AllowsWebhook 按事件和分支判断 Webhook 是否命中订阅。对指定分支的订阅，push 和 create 必须携带匹配的分支引用。
//
// 参数：
//   - kind：GitHub 的原始 Webhook 事件类型。
//   - ref：载荷中的 Git 引用；不提供引用的事件可传空串。
//
// 返回此 Webhook 是否匹配订阅。
func (f Filter) AllowsWebhook(kind, ref string) bool {
	if !f.Allows(EventName(kind)) {
		return false
	}
	if f.Branch == "" {
		return true
	}
	branch, ok := strings.CutPrefix(ref, branchRefPrefix)
	if ok {
		return f.Branch == branch
	}
	return kind != "push" && kind != "create"
}

// 每行分别列出一种原始 Webhook 事件允许入队的动作。未列出的事件不在此处筛选。
var webhookActions = map[string][]string{
	"issues":                      {"opened", "closed", "reopened"},
	"pull_request":                {"opened", "closed", "reopened"},
	"issue_comment":               {"created", "edited", "deleted"},
	"discussion_comment":          {"created", "edited", "deleted"},
	"pull_request_review_comment": {"created", "edited", "deleted"},
	"commit_comment":              {"", "created"},
	"discussion":                  {"created", "edited", "answered", "unanswered", "labeled", "unlabeled"},
	"pull_request_review":         {"submitted", "edited", "dismissed"},
	"pull_request_review_thread":  {"created", "resolved", "unresolved"},
	"star":                        {"created", "deleted"},
	"release":                     {"published", "created", "edited", "deleted", "prereleased", "released"},
}

// AllowsAction 判断 Webhook 动作是否可进入订阅队列。只限制决策表中列出的事件类型；其他类型的事件不在此处限制动作。commit_comment 也接受没有动作字段的通知。
//
// 参数：
//   - kind：GitHub 的原始 Webhook 事件类型。
//   - action：载荷中的动作；部分事件可能不提供该字段。
//
// 返回动作是否放行。
func AllowsAction(kind, action string) bool {
	allowed, restricted := webhookActions[kind]
	return !restricted || slices.Contains(allowed, action)
}
