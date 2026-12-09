// Package config 读取 GitHub Cards 的启动配置，不持有运行中的插件状态。
package config

import (
	"errors"
	"time"

	sdkconfig "github.com/AlonaBot/AlonaBot/sdk/config"
)

// Config 是插件启动时的配置快照。凭据只在构造客户端和校验 Webhook 时使用。
type Config struct {
	AutoResolveLinks bool
	WebhookEnabled   bool
	WebhookSecret    string
	GitHubToken      string
	PollInterval     time.Duration
}

// Load 读取 SDK 已按 schema 解析的值，补充跨字段约束和时长换算的边界检查。
func Load(values sdkconfig.Values) (Config, error) {
	cfg := Config{
		AutoResolveLinks: values.Bool("auto_resolve_links"),
		WebhookEnabled:   values.Bool("enable_webhook"),
		WebhookSecret:    values.String("webhook_secret"),
		GitHubToken:      values.String("github_token"),
	}
	if cfg.WebhookEnabled && cfg.WebhookSecret == "" {
		return Config{}, errors.New("webhook_secret is required when enable_webhook is true")
	}
	minutes := values.Int("check_interval")
	if minutes < 1 || minutes > int64((1<<63-1)/time.Minute) {
		return Config{}, errors.New("check_interval is outside the supported range")
	}
	cfg.PollInterval = time.Duration(minutes) * time.Minute
	return cfg, nil
}
