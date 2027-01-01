package markdown

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

// policyWrapper は bluemonday のポリシー（許可したタグ・属性だけを残す）。
type policyWrapper struct{ p *bluemonday.Policy }

func (w *policyWrapper) Sanitize(html string) string { return w.p.Sanitize(html) }

var (
	// コードの色付けの class（chroma が出すもの）と、コードブロックの言語の class
	codeClass = regexp.MustCompile(`^[a-zA-Z0-9_ -]{1,100}$`)
	// 見出しの id（headingIDs が作るもの）
	headingID = regexp.MustCompile(`^h-[\p{L}\p{N}-]{1,200}$`)
	// linkRel が付ける rel
	linkRelValue = regexp.MustCompile(`^(noopener noreferrer|sponsored noopener)$`)
	// 表のセルの揃え
	tableAlign = regexp.MustCompile(`^text-align:(left|center|right)$`)
)

func newPolicy() *policyWrapper {
	p := bluemonday.NewPolicy()

	p.AllowElements(
		"p", "br", "hr", "blockquote",
		"h1", "h2", "h3", "h4", "h5", "h6",
		"ul", "ol", "li",
		"strong", "em", "del", "code", "pre", "span",
		"table", "thead", "tbody", "tr", "th", "td",
	)
	p.AllowAttrs("id").Matching(headingID).OnElements("h1", "h2", "h3", "h4", "h5", "h6")
	p.AllowAttrs("class").Matching(codeClass).OnElements("pre", "code", "span")
	p.AllowAttrs("start").Matching(bluemonday.Integer).OnElements("ol")
	p.AllowAttrs("style").Matching(tableAlign).OnElements("th", "td")

	// GFM のタスクリスト（表示だけ。操作できないチェックボックス）
	p.AllowAttrs("type").Matching(regexp.MustCompile(`^checkbox$`)).OnElements("input")
	p.AllowAttrs("checked", "disabled").Matching(regexp.MustCompile(`^(|checked|disabled)$`)).OnElements("input")

	// リンクと画像: http / https / mailto と相対 URL だけ（javascript: などは消える）
	p.AllowURLSchemes("http", "https", "mailto")
	p.RequireParseableURLs(true)
	p.AllowRelativeURLs(true)
	p.AllowAttrs("href", "title").OnElements("a")
	p.AllowAttrs("rel").Matching(linkRelValue).OnElements("a")
	p.AllowAttrs("src", "alt", "title").OnElements("img")

	return &policyWrapper{p: p}
}
