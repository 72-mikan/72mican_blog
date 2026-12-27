// Package markdown は記事の Markdown を表示用の HTML に変換し、サニタイズする（設計/06 API-M03）。
// 変換とサニタイズはここに集約する（保存時・プレビューで共通）。この HTML を Next.js はそのまま表示する。
//
// 処理の順番:
//  1. goldmark（GFM 拡張）で HTML に変換する。生の HTML タグは出力しない
//  2. 見出しに id を付ける（"h-" で始める。ページの他の要素の id とぶつからないように）
//  3. コードブロックを chroma で色付けする（色は class で出力し、CSS は Next.js 側に置く）
//  4. 外部リンクに rel="noopener noreferrer"、アフィリエイトのドメインへのリンクに rel="sponsored noopener" を付ける
//  5. bluemonday で許可したタグ・属性以外を取り除く
package markdown

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// MaxLength は本文の上限（文字数。設計/06 API-M03）。
const MaxLength = 100_000

// Options は変換の設定。
type Options struct {
	// SponsoredDomains はアフィリエイト用のドメイン（設定で管理する）。サブドメインも含む。
	SponsoredDomains []string
}

// Renderer は Markdown を HTML に変換する。並行に使ってよい。
type Renderer struct {
	md     goldmark.Markdown
	policy *policyWrapper
}

// New は Renderer を作る。
func New(opts Options) *Renderer {
	sponsored := make([]string, 0, len(opts.SponsoredDomains))
	for _, d := range opts.SponsoredDomains {
		if d = strings.ToLower(strings.TrimSpace(d)); d != "" {
			sponsored = append(sponsored, strings.TrimPrefix(d, "."))
		}
	}
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
				// 言語が指定されていないときは色付けしない（推測で誤った色にしない）
				highlighting.WithGuessLanguage(false),
			),
		),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
			parser.WithASTTransformers(util.Prioritized(&linkRel{sponsored: sponsored}, 100)),
		),
		// 生の HTML は出力しない（goldmark の既定。WithUnsafe を付けない）
	)
	return &Renderer{md: md, policy: newPolicy()}
}

// Render は Markdown を HTML に変換し、サニタイズした結果を返す。
func (r *Renderer) Render(src string) (string, error) {
	if n := len([]rune(src)); n > MaxLength {
		return "", fmt.Errorf("markdown: too long (%d > %d characters)", n, MaxLength)
	}
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(newHeadingIDs()))
	if err := r.md.Convert([]byte(src), &buf, parser.WithContext(ctx)); err != nil {
		return "", fmt.Errorf("markdown: %w", err)
	}
	return r.policy.Sanitize(buf.String()), nil
}

// linkRel は外部リンクに rel を付ける。
type linkRel struct{ sponsored []string }

func (l *linkRel) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		var dest []byte
		switch v := n.(type) {
		case *ast.Link:
			dest = v.Destination
		case *ast.AutoLink:
			dest = v.URL(source)
		default:
			return ast.WalkContinue, nil
		}
		if rel := l.relFor(string(dest)); rel != "" {
			n.SetAttributeString("rel", []byte(rel))
		}
		return ast.WalkContinue, nil
	})
}

func (l *linkRel) relFor(dest string) string {
	u, err := url.Parse(dest)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "" // 相対リンク（サイト内）や mailto は対象外
	}
	host := strings.ToLower(u.Hostname())
	for _, d := range l.sponsored {
		if host == d || strings.HasSuffix(host, "."+d) {
			return "sponsored noopener"
		}
	}
	return "noopener noreferrer"
}

// headingIDs は見出しの id を作る。日本語の見出しも読める id にし、重複には番号を付ける。
type headingIDs struct{ used map[string]int }

func newHeadingIDs() *headingIDs { return &headingIDs{used: map[string]int{}} }

func (h *headingIDs) Generate(value []byte, _ ast.NodeKind) []byte {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(string(value)) {
		switch {
		case isIDRune(r):
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	base := strings.TrimRight(b.String(), "-")
	if base == "" {
		base = "section"
	}
	id := "h-" + base
	if n := h.used[id]; n > 0 {
		h.used[id] = n + 1
		id = fmt.Sprintf("%s-%d", id, n)
	} else {
		h.used[id] = 1
	}
	return []byte(id)
}

func (h *headingIDs) Put(value []byte) { h.used[string(value)]++ }

func isIDRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		return true
	case r < 0x80:
		return false
	}
	// 記号・空白以外の文字（ひらがな・カタカナ・漢字など）は残す
	return !strings.ContainsRune("　、。・「」『』（）【】！？：；〜", r)
}
