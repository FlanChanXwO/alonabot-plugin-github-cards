// alonabot-plugin-github-cards 命令运行独立插件进程。
package main

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	plugin "github.com/FlanChanXwO/alonabot-plugin-github-cards"
	"log/slog"
	"os"
)

func main() {
	if err := sdk.Run(plugin.New()); err != nil {
		slog.Error("Plugin process stopped", "error", err)
		os.Exit(1)
	}
}
