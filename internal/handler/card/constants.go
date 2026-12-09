package card

const (
	githubLinkPattern = `https://github\.com/([A-Za-z0-9-]+/[A-Za-z0-9_.-]+(?:/(?:issues|pull)/[0-9]+)?)`
	linkTriggerConfig = "github_link_trigger"
	linkRouteID       = "message.created" // 保留已有响应器的配置标识。
)
