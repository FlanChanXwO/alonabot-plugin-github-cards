package render

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"net/url"
	"strings"
)

// Card 生成 GitHub 原生 OpenGraph 图片段；随机路径避免沿用旧卡片。
func Card(ref string) message.Segment {
	var nonce [16]byte
	rand.Read(nonce[:])
	return message.ImageURL("https://opengraph.githubassets.com/" + hex.EncodeToString(nonce[:]) + "/" + strings.ReplaceAll(url.PathEscape(ref), "%2F", "/"))
}
