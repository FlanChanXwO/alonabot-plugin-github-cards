// Package handler assembles GitHub Cards responses, polling, and webhook delivery.
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/event"
	"github.com/AlonaBot/AlonaBot/sdk/web"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/config"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/github"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// Handler holds one plugin session's API client, store and notification state.
// polls serializes polling and delivery, including changes to nextPoll and modeRecorded.
type Handler struct {
	config       config.Config
	api          *github.Client
	store        *store.Store
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex
}

// Register binds chat responses, notifications and the signed webhook to p.
func Register(p *sdk.Plugin) {
	h := &Handler{}
	store.RegisterMigrations(p)
	p.OnStart(func(ctx context.Context) error { return h.start(ctx, p) })
	p.OnMessage().Filter(event.MessageFilter{WakeWordsConfig: "github_link_trigger"}).Handle(h.card)
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").
		Args("state").Optional("state").Handle(h.link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").
		Args("repository").Optional("repository").Handle(h.defaultRepo)
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").
		Args("reference", "number").Optional("reference").Optional("number").Handle(h.pr)
	p.Command("ghreadme").Description("Read a repository README").
		Args("repository").Optional("repository").Handle(h.readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(h.limit)
	p.Command("ghsub").Description("Subscribe to GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").
		Args("repository", "branch_or_events", "events").
		Optional("repository").Optional("branch_or_events").Optional("events").Handle(h.unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(h.list)
	p.HTTP(http.MethodPost, "/github/webhook").Auth(web.AuthCallbackSignature).Handle(http.HandlerFunc(h.hook))
	p.Every("github-poll", time.Minute).Handle(h.poll)
	p.Every("github-webhook-delivery", 2*time.Second).Handle(h.deliverWebhook)
}

func (h *Handler) start(ctx context.Context, p *sdk.Plugin) error {
	var err error
	if h.config, err = config.Load(p.Config()); err != nil {
		return err
	}
	h.nextPoll = time.Now().Add(h.config.PollInterval - time.Minute)
	if h.api, err = github.NewClient(h.config.GitHubToken); err != nil {
		return err
	}
	if h.store, err = store.Open(ctx); err != nil {
		return err
	}
	held, err := h.store.HeldSessionCount(ctx)
	if err != nil {
		return err
	}
	if held > 0 {
		slog.Warn("GitHub Cards preserved legacy sessions whose chat type could not be confirmed; notifications for these sessions are paused", "session_count", held)
	}
	return nil
}

type chatIdentity interface {
	Instance() string
	Session() string
}

func target(c chatIdentity) store.Target {
	return store.Target{Instance: c.Instance(), Session: c.Session()}
}
