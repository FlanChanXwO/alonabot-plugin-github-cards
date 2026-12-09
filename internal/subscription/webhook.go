package subscription

import (
	"slices"
	"strings"
)

// AllowsWebhook 判断事件类型及分支是否匹配订阅。
func (f Filter) AllowsWebhook(kind, ref string) bool {
	if !f.Allows(EventName(kind)) {
		return false
	}
	if f.Branch == "" {
		return true
	}
	branch, ok := strings.CutPrefix(ref, "refs/heads/")
	if ok {
		return f.Branch == branch
	}
	return kind != "push" && kind != "create"
}

// AllowsAction 判断此事件动作是否应投递给订阅者。
func AllowsAction(kind, action string) bool {
	var allowed []string
	switch kind {
	case "issues", "pull_request":
		allowed = []string{"opened", "closed", "reopened"}
	case "issue_comment", "discussion_comment", "pull_request_review_comment":
		allowed = []string{"created", "edited", "deleted"}
	case "commit_comment":
		allowed = []string{"", "created"}
	case "discussion":
		allowed = []string{"created", "edited", "answered", "unanswered", "labeled", "unlabeled"}
	case "pull_request_review":
		allowed = []string{"submitted", "edited", "dismissed"}
	case "pull_request_review_thread":
		allowed = []string{"created", "resolved", "unresolved"}
	case "star":
		allowed = []string{"created", "deleted"}
	case "release":
		allowed = []string{"published", "created", "edited", "deleted", "prereleased", "released"}
	default:
		return true
	}
	return slices.Contains(allowed, action)
}
