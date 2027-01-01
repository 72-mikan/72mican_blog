package markdown

import (
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

// ExcerptLength は本文から作る概要の文字数（設計/06 API-M03）。
const ExcerptLength = 120

var plainParser = goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()

// Excerpt は Markdown の記号を取り除いた本文の先頭 n 文字を返す（概要が空のときに使う）。
// コードブロックと画像は概要に含めない。
func Excerpt(src string, n int) string {
	source := []byte(src)
	doc := plainParser.Parse(text.NewReader(source))

	var b strings.Builder
	space := func() {
		if b.Len() > 0 && !strings.HasSuffix(b.String(), " ") {
			b.WriteByte(' ')
		}
	}
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		switch v := node.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock, *ast.Image, *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			if entering {
				b.Write(v.Segment.Value(source))
				if v.SoftLineBreak() || v.HardLineBreak() {
					space()
				}
			}
		case *ast.String:
			if entering {
				b.Write(v.Value)
			}
		case *ast.AutoLink:
			if entering {
				b.Write(v.Label(source))
			}
		default:
			if !entering && node.Type() == ast.TypeBlock {
				space()
			}
		}
		return ast.WalkContinue, nil
	})

	out := strings.Join(strings.Fields(b.String()), " ")
	if utf8.RuneCountInString(out) <= n {
		return out
	}
	return string([]rune(out)[:n])
}
