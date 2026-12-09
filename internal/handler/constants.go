package handler

import "time"

const (
	githubLinkPattern        = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`
	linkTriggerConfig        = "github_link_trigger"
	linkRouteID              = "message.created" // 保留已有响应器的配置标识。
	pollJobID                = "github-poll"
	pollJobInterval          = time.Minute
	pollingTickAllowance     = time.Second
	pollDeliveryKeyPrefix    = "poll:"
	webhookJobID             = "github-webhook-delivery"
	webhookJobInterval       = 2 * time.Second
	webhookPath              = "/github/webhook"
	webhookPing              = "ping"
	webhookSignaturePrefix   = "sha256="
	webhookMaxBodyBytes      = 25 * 1024 * 1024
	webhookDeliveryKeyPrefix = "webhook:"
)

// webhookLabelKeys 列出支持的 GitHub 事件所使用的翻译键。
var webhookLabelKeys = map[string]string{
	"issues":                      "github.event.issues",
	"issue_comment":               "github.event.issue_comment",
	"pull_request":                "github.event.pull_request",
	"pull_request_review":         "github.event.pull_request_review",
	"pull_request_review_comment": "github.event.pull_request_review_comment",
	"pull_request_review_thread":  "github.event.pull_request_review_thread",
	"commit_comment":              "github.event.commit_comment",
	"discussion":                  "github.event.discussion",
	"discussion_comment":          "github.event.discussion_comment",
	"fork":                        "github.event.fork",
	"star":                        "github.event.star",
	"create":                      "github.event.create",
	"push":                        "github.event.push",
	"release":                     "github.event.release",
}
