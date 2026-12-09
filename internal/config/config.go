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

// Load 读取 SDK 配置并校验 Webhook 密钥与轮询间隔。
//
// 参数：
//   - values：SDK 按插件 schema 解析的配置值。
//
// 返回：插件配置；启用 Webhook 却缺少密钥、轮询间隔非正或换算时长会溢出时，返回零值和错误。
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
