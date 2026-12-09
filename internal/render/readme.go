// Package render 生成 GitHub 链接预览与 README 分页图片。
package render

import (
	"bytes"
	_ "embed"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/NotoSansCJKsc-Regular.otf
var noto []byte

var readmeFont = sync.OnceValues(func() (*opentype.Font, error) { return opentype.Parse(noto) })

// README 以固定字号、页宽和行数排版，折行与绘制使用相同的像素尺寸。
const (
	fontSize   = 19
	fontDPI    = 72
	width      = 940
	pad        = 32
	lineHeight = 29
	pageLines  = 48
)

// Readme 将 README 全文按页面宽度折行，渲染成 PNG 图片。
//
// 参数：
//   - text：要显示的全文；保留换行，将制表符展开为四个空格。
//
// 返回：按阅读顺序排列的 PNG 字节切片；字体加载、PNG 编码或字体关闭失败时返回错误。
func Readme(text string) (out [][]byte, err error) {
	parsed, err := readmeFont()
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: fontSize, DPI: fontDPI, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, face.Close()) }()
	var lines []string
	for _, line := range strings.Split(strings.ReplaceAll(text, "\t", "    "), "\n") {
		var part strings.Builder
		var used fixed.Int26_6
		var previous rune
		for _, r := range line {
			advance, _ := face.GlyphAdvance(r)
			kern := face.Kern(previous, r)
			if used+advance+kern > fixed.I(width-2*pad) && part.Len() > 0 {
				lines = append(lines, part.String())
				part.Reset()
				used, kern = 0, 0
			}
			part.WriteRune(r)
			used += advance + kern
			previous = r
		}
		lines = append(lines, part.String())
	}
	for len(lines) > 0 {
		n := min(len(lines), pageLines)
		img := image.NewRGBA(image.Rect(0, 0, width, 2*pad+n*lineHeight))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{246, 248, 250, 255}), image.Point{}, draw.Src)
		d := font.Drawer{Dst: img, Src: image.NewUniform(color.RGBA{31, 35, 40, 255}), Face: face}
		for i, line := range lines[:n] {
			d.Dot = fixed.P(pad, pad+(i+1)*lineHeight-face.Metrics().Descent.Ceil())
			d.DrawString(line)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
		out = append(out, buf.Bytes())
		lines = lines[n:]
	}
	return out, nil
}
