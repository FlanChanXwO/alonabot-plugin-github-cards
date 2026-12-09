package render

import (
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/message"
)

// Card 为 GitHub 资源生成 OpenGraph 预览图消息段。
// 每次生成不同的 URL，避免聊天客户端沿用旧卡片。
//
// 参数：
//   - ref：不含域名的 GitHub 资源路径，例如 owner/repo/pull/42。
//
// 返回：引用远程图片 URL 的消息段；不下载图片。
func Card(ref string) message.Segment {
	var nonce [16]byte
	rand.Read(nonce[:])
	return message.ImageURL("https://opengraph.githubassets.com/" + hex.EncodeToString(nonce[:]) + "/" + strings.ReplaceAll(url.PathEscape(ref), "%2F", "/"))
}
