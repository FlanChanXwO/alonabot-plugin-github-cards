package githubcards

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/i18n"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

type subscriber struct {
	instance, session string
	filter
	since int64
}

func (s *cards) subscribe(c *sdk.CommandContext, args rawArgs) (err error) {
	f, err := parseFilter(args.text())
	if err != nil {
		return c.Reply(c.T("github.filter_usage"))
	}
	f.repo, err = publicRepo(c, s.api, f.repo)
	if err != nil {
		return githubFailure(c, err)
	}
	tx, err := s.db.BeginTx(c, nil)
	if err != nil {
		return err
	}
	// 成功提交后的 ErrTxDone 无需回滚；其他清理错误保留在返回值中。
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, rollbackErr)
		}
	}()
	result, err := tx.ExecContext(c, `INSERT INTO subscriptions(instance,session,repo,branch,events,since)
 VALUES(?,?,?,?,?,?) ON CONFLICT DO NOTHING`, c.Instance(), c.Session(), f.repo, f.branch, f.events, time.Now().Unix()+1)
	if err != nil {
		return err
	}
	if err = setDefault(c, tx, c.Instance(), c.Session(), f.repo); err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if changed == 0 {
		return c.Reply(c.T("github.already_subscribed", "label", f.label()))
	}
	return c.Reply(c.T("github.subscribed", "label", s.subscriptionLabel(c, f)))
}

func (s *cards) unsubscribe(c *sdk.CommandContext, args rawArgs) error {
	conditions := "instance=? AND session=?"
	values := []any{c.Instance(), c.Session()}
	if input := args.text(); input != "" {
		f, err := parseFilter(input)
		if err != nil {
			return c.Reply(c.T("github.filter_usage"))
		}
		conditions += " AND repo=? AND branch=? AND events=?"
		values = append(values, f.repo, f.branch, f.events)
	}
	res, err := s.db.ExecContext(c, "DELETE FROM subscriptions WHERE "+conditions, values...)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	return c.Reply(c.T("github.unsubscribed", "count", count))
}

func (s *cards) subscribers(ctx context.Context, instance, session, repo string) (out []subscriber, err error) {
	var where string
	var args []any
	switch {
	case instance != "":
		where = " WHERE instance=? AND session=?"
		args = []any{instance, session}
	case repo != "":
		where = " WHERE repo=?"
		args = []any{repo}
	default:
		// 轮询不推进待核对的旧会话游标；Webhook 按仓库查询时仍可为它们保留待发消息。
		where = " WHERE session NOT LIKE ?"
		args = []any{legacySessionPrefix + "%"}
	}
	rows, err := s.db.QueryContext(ctx, "SELECT instance,session,repo,branch,events,since FROM subscriptions"+where+
		" ORDER BY repo,branch,events,instance,session", args...)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var sub subscriber
		if err := rows.Scan(&sub.instance, &sub.session, &sub.repo, &sub.branch, &sub.events, &sub.since); err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (s *cards) list(c *sdk.CommandContext) error {
	subs, err := s.subscribers(c, c.Instance(), c.Session(), "")
	if err != nil {
		return err
	}
	if len(subs) == 0 {
		return c.Reply(c.T("github.no_subscriptions"))
	}
	var lines []string
	for _, sub := range subs {
		lines = append(lines, s.subscriptionLabel(c, sub.filter))
	}
	return c.Reply(c.T("github.subscriptions", "entries", strings.Join(lines, "\n")))
}

// notify 在适配器确认收入回执后登记去重键；没有回执的失败不写入投递历史。
func (s *cards) notify(ctx context.Context, sub subscriber, id, text string) error {
	var sent bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM deliveries
   WHERE instance=? AND session=? AND id=?)`, sub.instance, sub.session, id).Scan(&sent); err != nil {
		return err
	}
	if sent {
		return nil
	}
	res, sendErr := send.Send(ctx, sub.session, message.Text(text))
	if sendErr != nil && (res == nil || res.Ref() == "") {
		return sendErr
	}
	_, writeErr := s.db.ExecContext(context.WithoutCancel(ctx), "INSERT INTO deliveries(instance,session,id) VALUES(?,?,?)", sub.instance, sub.session, id)
	return errors.Join(sendErr, writeErr)
}

func (s *cards) advance(ctx context.Context, sub subscriber, cutoff int64, prior error) error {
	if prior != nil {
		return prior
	}
	_, err := s.db.ExecContext(ctx, `UPDATE subscriptions SET since=?
  WHERE instance=? AND session=? AND repo=? AND branch=? AND events=? AND since=?`,
		cutoff, sub.instance, sub.session, sub.repo, sub.branch, sub.events, sub.since)
	if err != nil {
		return err
	}
	return nil
}

func (s *cards) subscriptionLabel(ctx context.Context, f filter) string {
	label := f.label()
	if s.webhook || f.events == "" {
		return label
	}
	var pending []string
	for _, kind := range strings.Split(f.events, ",") {
		if !slices.Contains([]string{"issues", "prs", "commits", "releases"}, kind) {
			pending = append(pending, kind)
		}
	}
	if len(pending) > 0 {
		label = i18n.T(ctx, "github.webhook_only", "label", label, "events", strings.Join(pending, ","))
	}
	return label
}
