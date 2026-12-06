// Package githubcards 管理 GitHub 卡片、查询和持久化订阅。
package githubcards

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
	"github.com/google/go-github/v93/github"
)

type cards struct {
	db           *sql.DB
	api          *github.Client
	auto         bool
	secret       string
	webhook      bool
	interval     time.Duration
	nextPoll     time.Time
	modeRecorded bool
	polls        sync.Mutex
}

// Register 注册 GitHub 卡片、查询、订阅、轮询与签名 Webhook。
func Register(p *sdk.Plugin) {
	s := &cards{}
	sqlitedb.Migrations(p, []sqlitedb.Migration{{ID: 1, Up: migrate}})
	p.OnStart(func(ctx context.Context) error {
		cfg := p.Config()
		s.auto = cfg.Bool("auto_resolve_links")
		s.webhook, s.secret = cfg.Bool("enable_webhook"), cfg.String("webhook_secret")
		if s.webhook && s.secret == "" {
			return fmt.Errorf("webhook_secret is required when enable_webhook is true")
		}
		minutes := cfg.Int("check_interval")
		if minutes < 1 || minutes > int64((1<<63-1)/time.Minute) {
			return fmt.Errorf("check_interval is outside the supported range")
		}
		s.interval = time.Duration(minutes) * time.Minute
		s.nextPoll = time.Now().Add(s.interval - time.Minute)
		var clientOptions []github.ClientOptionsFunc
		if token := cfg.String("github_token"); token != "" {
			clientOptions = append(clientOptions, github.WithAuthToken(token))
		}
		var err error
		s.api, err = github.NewClient(clientOptions...)
		if err != nil {
			return err
		}
		s.db, err = sqlitedb.Open(ctx)
		return err
	})
	// 链接卡片旁路发送；其他插件的 Raw 路由匹配后仍应识别链接。
	p.On(sdk.MessageCreated).Filter(sdk.MessageFilter{WakeWordsConfig: "github_link_trigger"}).Handle(s.card)
	p.Command("ghlink").Description("Turn automatic GitHub cards on or off").Handle(s.link)
	p.Command("ghdefault").Alias("ghdef").Description("Set or show the default repository").Handle(s.defaultRepo)
	p.Command("ghissue").Alias("ghis").Description("Look up a GitHub Issue").Handle(s.issue)
	p.Command("ghpr").Description("Look up a GitHub pull request").Handle(s.pr)
	p.Command("ghreadme").Description("Read a repository README").Handle(s.readme)
	p.Command("ghlimit").Alias("ghrate").Description("Show GitHub API rate limits").Handle(s.limit)
	p.Command("ghsub").Description("Subscribe to GitHub updates").Handle(s.subscribe)
	p.Command("ghunsub").Description("Unsubscribe from GitHub updates").Handle(s.unsubscribe)
	p.Command("ghlist").Description("List GitHub subscriptions").Handle(s.list)
	p.Route(http.MethodPost, "/github/webhook").Public(sdk.AuthCallbackSignature).HandleFunc(s.hook)
	p.Every("github-poll", time.Minute).Handle(s.poll)
	p.Every("github-webhook-delivery", 2*time.Second).Handle(s.deliverWebhook)
}
