package plugin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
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

func testCommandsAndCards(t *testing.T) {
	p := githubFixture(t)
	p.Raw().ID("test.raw").Handle(func(*sdk.CommandContext) error { return nil })
	h := plugintest.Start(t, plugintest.Plugin(p), plugintest.Config(p, `{"check_interval":1}`))
	alice, bob := plugintest.User{ID: "alice"}, plugintest.User{ID: "bob"}
	a, b := plugintest.Private(alice.ID), plugintest.Group("github-cards")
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
	reply(a, alice, "/ghpr org/repo 3", "Example PR")
	readme := h.Text(a, alice, "/ghreadme org/repo")
	if len(readme.Sends) != 1 || len(readme.Sends[0].Chain) != 1 {
		t.Fatalf("README response: %+v", readme)
	}
	if _, ok := readme.Sends[0].Chain[0].(message.ImageSegment); !ok {
		t.Fatalf("README did not send a PNG: %+v", readme.Sends[0])
	}
	reply(a, alice, "/ghlink off", "off")
	ordinary := h.Text(b, bob, "普通聊天消息")
	if len(ordinary.Outcomes) != 1 || ordinary.Outcomes[0].RouteID != "test.raw" {
		t.Fatalf("ordinary message went through the link route: %+v", ordinary.Outcomes)
	}
	link := "https://github.com/org/repo/pull/3"
	if got := h.Text(a, alice, link); len(got.Sends) != 0 {
		t.Fatalf("card after /ghlink off: %+v", got.Sends)
	}
	debug := h.DebugClient()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, debug.URL+"/api/v1/profiles/default/platform", strings.NewReader(`{"command_prefixes":["/"],"reply":{"mention_sender":true,"quote":true,"prefix":"提示：","forward_threshold":0}}`))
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
	sent := h.Text(b, bob, link).Sends
	if len(sent) != 1 || len(sent[0].Chain) != 1 {
		t.Fatalf("expected one standalone image: %+v", sent)
	}
	seg, ok := sent[0].Chain[0].(message.ImageSegment)
	if !ok || !strings.HasSuffix(seg.Source.HTTPSURL, "/org/repo/pull/3") {
		t.Fatalf("card image: %+v", sent[0])
	}
	reply(a, alice, "/ghunsub org/repo main issues,issue_comment", "Unsubscribed 1 subscriptions")
}

func testPollingUsesBaselineAndCursor(t *testing.T) {
	p := githubFixture(t)
	var session context.Context
	var db *sql.DB
	p.OnReady(func(ctx context.Context) error {
		session = context.WithoutCancel(ctx)
		var err error
		db, err = sqlitedb.Open(ctx)
		return err
	})
	h := plugintest.Start(t, plugintest.Plugin(p), plugintest.Config(p, `{"check_interval":1}`))
	alice := plugintest.User{ID: "alice"}
	got := h.Text(plugintest.Private(alice.ID), alice, "/ghsub org/repo issues")
	if len(got.Sends) != 1 {
		t.Fatalf("subscribe: %+v", got)
	}
	ctx := t.Context()
	_, err := db.ExecContext(ctx, "UPDATE subscriptions SET since=?", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Unix())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE subscriptions SET since=?", time.Now().Add(-time.Hour).Unix()); err != nil {
		t.Fatal(err)
	}
	_ = session
	first := h.Trigger(p, "github-poll")
	second := h.Trigger(p, "github-poll")
	if len(second.Sends) != 0 {
		t.Fatalf("duplicate poll: %+v", second)
	}
	sent := first.Sends
	if len(sent) != 1 || !strings.Contains(sent[0].Text(), "Example issue") {
		t.Fatalf("poll messages: %+v", sent)
	}
}

func testWebhookSignatureFilterAndDeduplication(t *testing.T) {
	p := githubFixture(t)
	const secret = "test secret"
	h := plugintest.Start(t, plugintest.Plugin(p), plugintest.Config(p, `{"enable_webhook":true,"webhook_secret":"test secret"}`))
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
	if got := hook("issues", "alternate", body, "wrong key"); got != 401 {
		t.Fatalf("invalid signature: %d", got)
	}
	for _, kind := range []string{"issues", "issues", "star"} {
		if got := hook(kind, "same", body, secret); got != 204 {
			t.Fatalf("%s: %d", kind, got)
		}
	}
	result := h.Trigger(p, "github-webhook-delivery")
	sent := result.Sends
	if len(sent) != 1 || !strings.Contains(sent[0].Text(), "Webhook example") {
		t.Fatalf("webhook messages: %+v", sent)
	}
}

type fixtureTransport struct {
	origin *url.URL
	base   http.RoundTripper
}

func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != "api.github.com" && request.URL.Host != "api.lolicon.app" && request.URL.Host != "i.pximg.net" {
		return f.base.RoundTrip(request)
	}
	local := request.Clone(request.Context())
	local.URL.Scheme, local.URL.Host = f.origin.Scheme, f.origin.Host
	return f.base.RoundTrip(local)
}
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

// TestGitHubCards 通过公开 New、真实 Core、SQLite 和公开 HTTP 路由验证卡片、订阅及签名。
func TestGitHubCards(t *testing.T) {
	t.Run("commands and cards", testCommandsAndCards)
	t.Run("polling", testPollingUsesBaselineAndCursor)
	t.Run("webhook", testWebhookSignatureFilterAndDeduplication)
}
