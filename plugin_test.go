package plugin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
	"github.com/google/go-github/v93/github"
)

//go:embed testdata/sql/set_subscription_cursor.sql
var setSubscriptionCursorSQL string

//go:embed testdata/sql/read_subscription_cursor.sql
var readSubscriptionCursorSQL string

// githubFixture 启动本地 GitHub API 替身并构造 GitHub Cards 插件。
//
// 参数：
//   - t：登记替身和临时 HTTP 重定向的清理。
//
// 返回尚未启动的插件实例。
func githubFixture(t *testing.T) *sdk.Plugin {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/org/repo":
			_, _ = fmt.Fprint(w, `{"full_name":"org/repo"}`)
		case "/repos/org/repo/issues/7":
			_, _ = fmt.Fprint(w, `{"title":"Example issue","state":"open","user":{"login":"alice"},"html_url":"https://github.com/org/repo/issues/7"}`)
		case "/repos/org/repo/readme":
			_, _ = fmt.Fprint(w, `{"encoding":"base64","content":"IyBHaXRIdWIgUmVhZG1l"}`)
		case "/repos/org/repo/pulls/3":
			_, _ = fmt.Fprint(w, `{"title":"Example PR","state":"open","base":{"ref":"main"},"head":{"ref":"test"}}`)
		case "/repos/org/repo/issues":
			_, _ = fmt.Fprintf(w, `[{"number":7,"title":"Example issue","created_at":%q},{"number":6,"title":"Old issue","created_at":"2019-12-01T00:00:00Z"}]`, time.Now().Add(-time.Minute).UTC().Format(time.RFC3339))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	redirectFixture(t, server)
	return New()
}

// testCommandsAndCards 验证命令绑定、会话隔离及卡片的独立发送。
//
// 参数：
//   - t：运行真实 Core 夹具，并报告可观察行为的差异。
func testCommandsAndCards(t *testing.T) {
	p := githubFixture(t)
	h := plugintest.New(t).Plugin(p).Config(p, `{"check_interval":1}`).Start()
	alice, bob := plugintest.User{ID: "alice"}, plugintest.User{ID: "bob"}
	// 刻意给私聊与群聊使用相同的平台 ID，验证 SDK 0.6 会话键区分两者。
	a, b := plugintest.Private(alice.ID), plugintest.Group(alice.ID)
	reply := func(chat plugintest.Chat, user plugintest.User, input, want string) {
		t.Helper()
		got := h.Text(chat, user, input)
		if len(got.Sends) != 1 || !strings.Contains(got.Sends[0].Text(), want) {
			t.Fatalf("%s: %+v, want %q", input, got, want)
		}
	}
	reply(a, alice, "/ghsub org/repo main issues,issue_comment", "Subscribed")
	reply(a, alice, "/ghlist", "org/repo · main · issue_comment,issues")
	reply(b, bob, "/ghlist", "No GitHub subscriptions")
	reply(a, alice, "/ghdef", "org/repo")
	reply(a, alice, "/ghis 7", "Example issue")
	reply(a, alice, "/ghissue org/repo#7", "Example issue")
	reply(a, alice, "/ghpr org/repo 3", "Example PR")
	readme := h.Text(a, alice, "/ghreadme org/repo")
	if len(readme.Sends) != 1 || len(readme.Sends[0].Chain) != 1 {
		t.Fatalf("README response: %+v", readme)
	}
	if _, ok := readme.Sends[0].Chain[0].(message.ImageSegment); !ok {
		t.Fatalf("README did not send a PNG: %+v", readme.Sends[0])
	}
	reply(a, alice, "/ghlink off", "off")
	for _, input := range []string{"普通聊天消息", "https://github.com/"} {
		ordinary := h.Text(b, bob, input)
		if len(ordinary.Outcomes) != 0 || len(ordinary.Sends) != 0 {
			t.Fatalf("non-link message went through the link route: %+v", ordinary)
		}
	}
	link := "https://github.com/org/repo/pull/3"
	if got := h.Text(a, alice, link); len(got.Sends) != 0 {
		t.Fatalf("card after /ghlink off: %+v", got.Sends)
	}
	debug := h.DebugClient()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, debug.URL+"/api/v2/profiles/default/platform", strings.NewReader(`{"command_prefixes":["/"],"reply":{"mention_sender":true,"quote":true,"prefix":"提示：","forward_threshold":0}}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Host = debug.Host
	req.Header.Set("Authorization", "Bearer "+debug.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("set platform reply policy: %s", res.Status)
	}
	sent := h.Text(b, bob, "看这里："+link+" 再看 https://github.com/other/repo.").Sends
	if len(sent) != 1 || len(sent[0].Chain) != 1 {
		t.Fatalf("expected one standalone image: %+v", sent)
	}
	seg, ok := sent[0].Chain[0].(message.ImageSegment)
	if !ok || !strings.HasSuffix(seg.Source.HTTPSURL, "/org/repo/pull/3") {
		t.Fatalf("card image: %+v", sent[0])
	}
	reply(a, alice, "/ghunsub org/repo main issues,issue_comment", "Unsubscribed 1 subscriptions")
	reply(a, alice, "/ghsub org/repo/main issues,issue_comment", "Subscribed")
	reply(a, alice, "/ghlist", "org/repo · main · issue_comment,issues")
	reply(a, alice, "/ghunsub", "Unsubscribed 1 subscriptions")
}

// triggerJobSends 触发任务并合并事件内和后台的发送回执。主动发送不继承事件 trace。
//
// 参数：
//   - t：记录任务回调失败。
//   - h：已启动的 Core 测试夹具。
//   - p：注册该任务的插件。
//   - id：已注册的任务 ID。
//
// 返回本次任务产生的发送记录。
func triggerJobSends(t *testing.T, h *plugintest.Harness, p *sdk.Plugin, id string) []plugintest.Sent {
	t.Helper()
	result := h.Trigger(p, id)
	for _, outcome := range result.Outcomes {
		if outcome.Err != nil {
			t.Fatalf("%s: %v", id, outcome.Err)
		}
	}
	return append(result.Sends, h.TakeBackgroundSends()...)
}

// testPollingUsesBaselineAndCursor 验证初次轮询使用游标过滤旧事件，并检查重跑时没有重复通知。
//
// 参数：
//   - t：管理带 SQLite 和模拟 GitHub API 的集成夹具。
func testPollingUsesBaselineAndCursor(t *testing.T) {
	p := githubFixture(t)
	var db *sql.DB
	p.OnReady(func(ctx context.Context) error {
		var err error
		db, err = sqlitedb.Open(ctx)
		return err
	})
	h := plugintest.New(t).Plugin(p).Config(p, `{"check_interval":1}`).Start()
	alice := plugintest.User{ID: "alice"}
	got := h.Text(plugintest.Private(alice.ID), alice, "/ghsub org/repo issues")
	if len(got.Sends) != 1 {
		t.Fatalf("subscribe: %+v", got)
	}
	ctx := t.Context()
	// 游标应排除 2019 年的旧 issue，并接收一分钟前的新 issue。
	baseline := time.Now().Add(-time.Hour).Unix()
	if _, err := db.ExecContext(ctx, setSubscriptionCursorSQL, baseline); err != nil {
		t.Fatal(err)
	}
	sent := triggerJobSends(t, h, p, "github-poll")
	second := triggerJobSends(t, h, p, "github-poll")
	if len(second) != 0 {
		t.Fatalf("duplicate poll: %+v", second)
	}
	if len(sent) != 1 || sent[0].To != message.SID(plugintest.InstanceID, message.ChatPrivate, alice.ID, "") || !strings.Contains(sent[0].Text(), "Example issue") {
		t.Fatalf("poll messages: %+v", sent)
	}
	var cursor int64
	if err := db.QueryRowContext(ctx, readSubscriptionCursorSQL).Scan(&cursor); err != nil {
		t.Fatal(err)
	}
	if cursor <= baseline {
		t.Fatalf("poll kept old cursor: baseline=%d, got=%d", baseline, cursor)
	}
}

// testWebhookSignatureFilterAndDeduplication 通过 HTTP 和任务入口核对签名、筛选与出队后去重。
//
// 参数：
//   - t：管理插件夹具并报告意外的响应状态或投递结果。
func testWebhookSignatureFilterAndDeduplication(t *testing.T) {
	p := githubFixture(t)
	const secret = "test secret"
	h := plugintest.New(t).Plugin(p).Config(p, `{"enable_webhook":true,"webhook_secret":"test secret"}`).Start()
	alice := plugintest.User{ID: "alice"}
	a := plugintest.Private(alice.ID)
	h.Text(a, alice, "/ghsub org/repo issues")
	h.Text(a, alice, "/ghsub org/repo main issues")
	hook := func(kind, id, body, key string) int {
		t.Helper()
		debug := h.DebugClient()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, debug.URL+"/plugins/alonabot-plugin-github-cards/github/webhook", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Host = debug.Host
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-GitHub-Event", kind)
		req.Header.Set("X-GitHub-Delivery", id)
		mac := hmac.New(sha256.New, []byte(key))
		mac.Write([]byte(body))
		req.Header.Set(github.SHA256SignatureHeader, "sha256="+hex.EncodeToString(mac.Sum(nil)))
		response, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = response.Body.Close() }()
		return response.StatusCode
	}
	body := `{"repository":{"full_name":"org/repo"},"action":"opened","issue":{"number":1,"title":"Webhook example"}}`
	for _, check := range []struct {
		name, kind, id, body, key string
		want                      int
	}{
		{"invalid signature", "issues", "alternate", body, "wrong key", http.StatusUnauthorized},
		{"missing delivery", "issues", "", body, secret, http.StatusBadRequest},
		{"unsupported event", "unsupported-event", "unhandled", body, secret, http.StatusNoContent},
		{"invalid event JSON", "issues", "malformed", "{", secret, http.StatusBadRequest},
		{"ping", "ping", "ping", `{"zen":"example"}`, secret, http.StatusNoContent},
	} {
		if got := hook(check.kind, check.id, check.body, check.key); got != check.want {
			t.Fatalf("%s: HTTP %d, want %d", check.name, got, check.want)
		}
	}
	for _, kind := range []string{"issues", "issues", "star"} {
		if got := hook(kind, "same", body, secret); got != 204 {
			t.Fatalf("%s: %d", kind, got)
		}
	}
	sent := triggerJobSends(t, h, p, "github-webhook-delivery")
	if len(sent) != 1 || sent[0].To != message.SID(plugintest.InstanceID, message.ChatPrivate, alice.ID, "") || !strings.Contains(sent[0].Text(), "Webhook example") {
		t.Fatalf("webhook messages: %+v", sent)
	}
	// 首次投递出队后重放，不能只靠待处理队列的唯一键来去重。
	if got := hook("issues", "same", body, secret); got != http.StatusNoContent {
		t.Fatalf("redelivery: HTTP %d", got)
	}
	if again := triggerJobSends(t, h, p, "github-webhook-delivery"); len(again) != 0 {
		t.Fatalf("duplicate webhook delivery: %+v", again)
	}
}

type fixtureTransport struct {
	origin *url.URL
	base   http.RoundTripper
}

// RoundTrip 将 GitHub API 请求接到本地替身；其他请求仍交给原 Transport。
//
// 参数：
//   - request：待发送的 HTTP 请求，改路由时不修改原对象。
//
// 返回底层 Transport 的响应和错误。
func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "api.github.com" {
		return f.base.RoundTrip(request)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme, local.URL.Host = f.origin.Scheme, f.origin.Host
	return f.base.RoundTrip(local)
}

// redirectFixture 暂时替换测试进程的默认 HTTP Transport，并登记还原。
//
// 参数：
//   - t：提供清理回调。
//   - server：本地替身 HTTP 服务。
func redirectFixture(t *testing.T, server *httptest.Server) {
	t.Helper()
	origin, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	previous := http.DefaultTransport
	http.DefaultTransport = fixtureTransport{origin, previous}
	t.Cleanup(func() { http.DefaultTransport = previous })
}

// TestGitHubCards 通过插件入口验证命令与卡片、轮询和签名 Webhook。
//
// 参数：
//   - t：Go 集成测试的入口。
func TestGitHubCards(t *testing.T) {
	t.Run("commands and cards", testCommandsAndCards)
	t.Run("polling", testPollingUsesBaselineAndCursor)
	t.Run("webhook", testWebhookSignatureFilterAndDeduplication)
}
