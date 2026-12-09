package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/i18n"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/subscription"
	"github.com/google/go-github/v93/github"
)

const (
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

type hookObject struct {
	Number  int
	Title   string
	Name    string
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Merged  bool
}
type hookPayload struct {
	Repository                                          *github.Repository
	Sender                                              *github.User
	Action                                              string
	Ref                                                 string
	RefType                                             string `json:"ref_type"`
	Compare                                             string
	Issue, Discussion, Comment, Review, Release, Forkee *hookObject
	PR                                                  *hookObject `json:"pull_request"`
}

// hook 处理已注册的 GitHub Webhook。204 表示已受理或忽略，不表示已投递到聊天。
//
// 参数：
//   - w：写入 GitHub 可见的 HTTP 状态。
//   - r：包含 GitHub 事件头、签名及原始请求体。
func (h *dispatcher) hook(w http.ResponseWriter, r *http.Request) {
	body, allowed := h.signedWebhookBody(w, r)
	if !allowed {
		return
	}
	event, accepted := readWebhookEvent(w, r, body)
	if !accepted {
		return
	}
	h.queueWebhookEvent(w, r, event)
}

type webhookEvent struct {
	kind     string
	delivery string
	payload  hookPayload
}

// signedWebhookBody 检查 Webhook 开关并验证受限大小的原始请求体；拒绝时直接写入 HTTP 状态。
//
// 参数：
//   - w：写入关闭或认证失败的响应。
//   - r：提供原始请求体和 SHA-256 签名。
//
// 成功时返回校验过的请求体和 true；拒绝时返回 nil 和 false。
func (h *dispatcher) signedWebhookBody(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	if !config.Current().WebhookEnabled {
		http.NotFound(w, r)
		return nil, false
	}
	if !strings.HasPrefix(r.Header.Get(github.SHA256SignatureHeader), webhookSignaturePrefix) {
		http.Error(w, "signature required", http.StatusUnauthorized)
		return nil, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, webhookMaxBodyBytes)
	body, err := github.ValidatePayload(r, []byte(config.Current().WebhookSecret))
	if err != nil {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return nil, false
	}
	return body, true
}

// readWebhookEvent 解析已签名的请求；向 GitHub 确认 ping 和应忽略的事件。
//
// 参数：
//   - w：写入终止处理的 HTTP 响应。
//   - r：提供事件名和投递 ID；签名必须已经验证。
//   - body：签名覆盖的原始请求体。
//
// 返回待处理的公开仓库事件和 true；已结束请求时返回零值和 false。
func readWebhookEvent(w http.ResponseWriter, r *http.Request, body []byte) (webhookEvent, bool) {
	kind := github.WebHookType(r)
	id := github.DeliveryID(r)
	_, supported := subscription.ParseEvents(kind)
	switch {
	case id == "":
		http.Error(w, "missing GitHub delivery ID", http.StatusBadRequest)
		return webhookEvent{}, false
	case kind != webhookPing && !supported:
		w.WriteHeader(http.StatusNoContent)
		return webhookEvent{}, false
	}
	event, err := github.ParseWebHook(kind, body)
	_, ping := event.(*github.PingEvent)
	switch {
	case err != nil:
		http.Error(w, "invalid GitHub event", http.StatusBadRequest)
		return webhookEvent{}, false
	case ping:
		slog.Info("GitHub webhook ping accepted", "delivery", id)
		w.WriteHeader(http.StatusNoContent)
		return webhookEvent{}, false
	}
	var payload hookPayload
	switch err := json.Unmarshal(body, &payload); {
	case err != nil || payload.Repository.GetFullName() == "":
		http.Error(w, "missing GitHub repository", http.StatusBadRequest)
		return webhookEvent{}, false
	case payload.Repository.GetPrivate():
		w.WriteHeader(http.StatusNoContent)
		return webhookEvent{}, false
	}
	return webhookEvent{kind: kind, delivery: id, payload: payload}, true
}

// queueWebhookEvent 查找订阅并先持久化通知、再确认请求；定时任务负责向聊天发送。
//
// 参数：
//   - w：写入入队、忽略或失败的 HTTP 响应。
//   - r：提供已验证的签名及请求上下文。
//   - event：已解析且属于公开仓库的事件。
func (h *dispatcher) queueWebhookEvent(w http.ResponseWriter, r *http.Request, event webhookEvent) {
	repo := strings.ToLower(event.payload.Repository.GetFullName())
	subs, err := h.data.ForRepository(r.Context(), repo)
	if err != nil {
		slog.Error("read GitHub webhook subscriptions", "error", err)
		http.Error(w, "subscription lookup failed", http.StatusInternalServerError)
		return
	}
	if !subscription.AllowsAction(event.kind, event.payload.Action) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := h.enqueueWebhook(r, subs, event.kind, event.delivery, event.payload); err != nil {
		slog.Error("queue GitHub webhook notifications", "delivery", event.delivery, "error", err)
		http.Error(w, "notification queue unavailable", http.StatusInternalServerError)
		return
	}
	slog.Info("GitHub webhook accepted", "delivery", event.delivery, "event", event.kind, "repository", repo)
	w.WriteHeader(http.StatusNoContent)
}

// message 组装 Webhook 聊天文案；已合并的 PR 不显示成普通关闭。
//
// 参数：
//   - ctx：提供插件的本地化上下文。
//   - kind：GitHub 事件名。
//
// 返回按当前语言生成的多行通知文本。
func (p hookPayload) message(ctx context.Context, kind string) string {
	label := kind
	if key, ok := webhookLabelKeys[kind]; ok {
		if translated := i18n.T(ctx, key); translated != "" {
			label = translated
		}
	}
	action := p.Action
	if kind == "pull_request" && action == "closed" && p.PR != nil && p.PR.Merged {
		action = "merged"
	}
	text := "GitHub · " + p.Repository.GetFullName() + "\n" + strings.TrimSpace(label+" "+action)
	if who := p.Sender.GetLogin(); who != "" {
		text += " · @" + who
	}
	for _, object := range []*hookObject{p.Issue, p.PR, p.Discussion, p.Release, p.Forkee} {
		if object == nil {
			continue
		}
		var title []string
		if object.Number != 0 {
			title = append(title, fmt.Sprintf("#%d", object.Number))
		}
		for _, part := range []string{object.Title, object.TagName, object.Name} {
			if part != "" {
				title = append(title, part)
			}
		}
		if len(title) > 0 {
			text += "\n" + strings.Join(title, " ")
		}
		if object.HTMLURL != "" {
			text += "\n" + object.HTMLURL
		}
	}
	for _, object := range []*hookObject{p.Comment, p.Review} {
		if object != nil && object.HTMLURL != "" {
			text += "\n" + object.HTMLURL
		}
	}
	if p.Ref != "" {
		text += "\n" + strings.TrimSpace(p.RefType+" "+p.Ref)
	}
	if p.Compare != "" {
		text += "\n" + p.Compare
	}
	return text
}

// enqueueWebhook 为匹配事件和分支的订阅者写入通知队列；去重键使用已验证的正文签名。
//
// 参数：
//   - r：提供原始签名与请求上下文。
//   - subs：当前仓库的订阅快照。
//   - kind：GitHub 事件名。
//   - delivery：GitHub 投递 ID，用于排错。
//   - payload：通知内容和分支来源。
//
// 入队成功时返回 nil，事务失败时返回错误。
func (h *dispatcher) enqueueWebhook(r *http.Request, subs []store.Subscription, kind, delivery string, payload hookPayload) error {
	ctx := r.Context()
	// 投递号用于查日志；去重键使用已验证的正文签名。
	id := webhookDeliveryKeyPrefix + kind + ":" + strings.ToLower(r.Header.Get(github.SHA256SignatureHeader))
	text := payload.message(ctx, kind)
	var targets []store.Target
	for _, sub := range subs {
		if sub.AllowsWebhook(kind, payload.Ref) {
			targets = append(targets, sub.Target)
		}
	}
	return h.data.EnqueueWebhook(ctx, targets, id, delivery, text)
}

// deliverWebhook 串行投递已入队的 Webhook，不与轮询同时修改投递状态。
//
// 参数：
//   - c：Core 定时任务的取消与调用上下文。
//
// 返回读取队列失败或本轮投递及写回错误；没有工作时返回 nil。
func (h *dispatcher) deliverWebhook(c *sdk.TaskContext) error {
	if !config.Current().WebhookEnabled {
		return nil
	}
	if !h.polls.TryLock() {
		return nil
	}
	defer h.polls.Unlock()
	if !h.modeRecorded {
		if err := h.data.RecordMode(c, config.Current().WebhookEnabled); err != nil {
			return err
		}
		h.modeRecorded = true
	}
	items, err := h.data.PendingWebhooks(c)
	if err != nil {
		return err
	}
	var problems []error
	for _, item := range items {
		if c.Err() != nil {
			break
		}
		sendErr := h.notify(c, item.Target, item.ID, item.Text)
		writeErr := h.data.FinishWebhook(context.WithoutCancel(c), item, sendErr != nil)
		if err := errors.Join(sendErr, writeErr); err != nil {
			problems = append(problems, fmt.Errorf("deliver GitHub webhook %s: %w", item.Delivery, err))
		}
	}
	return errors.Join(problems...)
}
