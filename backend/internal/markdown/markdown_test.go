package markdown

import (
	"strings"
	"testing"
)

func render(t *testing.T, src string) string {
	t.Helper()
	html, err := New(Options{SponsoredDomains: []string{"amazon.co.jp", "a8.net"}}).Render(src)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	return html
}

func assertContains(t *testing.T, html string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(html, w) {
			t.Errorf("want %q in:\n%s", w, html)
		}
	}
}

func assertNotContains(t *testing.T, html string, ngs ...string) {
	t.Helper()
	lower := strings.ToLower(html)
	for _, ng := range ngs {
		if strings.Contains(lower, strings.ToLower(ng)) {
			t.Errorf("must not contain %q in:\n%s", ng, html)
		}
	}
}

func TestRender_GFM(t *testing.T) {
	html := render(t, `# はじめに

**太字** と ~~取り消し~~ と `+"`code`"+`

| 名前 | 値 |
|:--|--:|
| a | 1 |

- [x] 済み
- [ ] まだ

https://example.com/page
`)
	assertContains(t, html,
		`<h1 id="h-はじめに">はじめに</h1>`,
		"<strong>太字</strong>", "<del>取り消し</del>", "<code>code</code>",
		"<table>", `<th style="text-align:left">名前</th>`, `<td style="text-align:right">1</td>`,
		`<input checked="" disabled="" type="checkbox"`, `<input disabled="" type="checkbox"`,
		`<a href="https://example.com/page" rel="noopener noreferrer">https://example.com/page</a>`,
	)
}

func TestRender_CodeHighlightWithClasses(t *testing.T) {
	html := render(t, "```go\nfunc main() { fmt.Println(\"hi\") }\n```\n\n```\nplain text\n```")
	assertContains(t, html, `<pre class="chroma">`, `<span class="kd">func</span>`, "plain text")
	assertNotContains(t, html, "style=\"color") // 色はインラインではなく class で出す
}

func TestRender_HeadingIDs(t *testing.T) {
	html := render(t, "## Go の使い方\n\n## Go の使い方\n\n## !!!\n\n## Hello, World")
	assertContains(t, html,
		`<h2 id="h-go-の使い方">`, `<h2 id="h-go-の使い方-1">`, `<h2 id="h-section">`, `<h2 id="h-hello-world">`)
}

func TestRender_LinkRel(t *testing.T) {
	html := render(t, `[外部](https://example.com) [アフィリエイト](https://www.amazon.co.jp/dp/xxx) [A8](https://px.a8.net/x) [内部](/posts/hello) [メール](mailto:a@example.com) [似たドメイン](https://notamazon.co.jp/)`)
	assertContains(t, html,
		`<a href="https://example.com" rel="noopener noreferrer">外部</a>`,
		`<a href="https://www.amazon.co.jp/dp/xxx" rel="sponsored noopener">アフィリエイト</a>`,
		`<a href="https://px.a8.net/x" rel="sponsored noopener">A8</a>`,
		`<a href="/posts/hello">内部</a>`,
		`<a href="mailto:a@example.com">メール</a>`,
		`<a href="https://notamazon.co.jp/" rel="noopener noreferrer">似たドメイン</a>`,
	)
}

func TestRender_Images(t *testing.T) {
	html := render(t, `![説明](https://media.example.com/a.webp "タイトル")`)
	assertContains(t, html, `<img src="https://media.example.com/a.webp" alt="説明" title="タイトル"`)
}

// XSS 対策: 生の HTML・危険な URL・イベント属性が残らないこと（非公開の「セキュリティ設計」§8）。
func TestRender_Sanitize(t *testing.T) {
	tests := []struct {
		name string
		src  string
		ngs  []string
	}{
		{"script タグ", "<script>alert(1)</script>", []string{"<script", "alert(1)</script"}},
		{"インラインの script", "本文 <script>alert(1)</script> 本文", []string{"<script"}},
		{"img の onerror", `<img src=x onerror="alert(1)">`, []string{"onerror", "<img src=x"}},
		{"iframe", `<iframe src="https://evil.example"></iframe>`, []string{"<iframe"}},
		{"style タグ", `<style>body{display:none}</style>`, []string{"<style"}},
		{"javascript: のリンク", `[click](javascript:alert(1))`, []string{"javascript:"}},
		{"大文字の JavaScript: のリンク", `[click](JavaScript:alert(1))`, []string{"javascript:"}},
		{"エンコードした javascript:", `[click](&#106;avascript:alert(1))`, []string{"javascript:", "alert(1)\""}},
		{"data: のリンク", `[x](data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==)`, []string{"data:"}},
		{"javascript: の画像", `![x](javascript:alert(1))`, []string{"javascript:"}},
		{"vbscript: のリンク", `[x](vbscript:msgbox(1))`, []string{"vbscript:"}},
		{"自動リンクの javascript:", `<javascript:alert(1)>`, []string{`href="javascript`}},
		{"a タグの onclick", `<a href="#" onclick="alert(1)">x</a>`, []string{"onclick"}},
		{"svg の onload", `<svg onload=alert(1)>`, []string{"<svg", "onload"}},
		{"form", `<form action="https://evil.example"><input name=x></form>`, []string{"<form", "name=\"x\""}},
		{"HTML コメント", `<!-- secret -->`, []string{"<!--", "secret"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertNotContains(t, render(t, tt.src), tt.ngs...)
		})
	}
}

func TestRender_TooLong(t *testing.T) {
	r := New(Options{})
	if _, err := r.Render(strings.Repeat("あ", MaxLength)); err != nil {
		t.Fatalf("exactly MaxLength must be accepted: %v", err)
	}
	if _, err := r.Render(strings.Repeat("あ", MaxLength+1)); err == nil {
		t.Fatal("expected error for too long markdown")
	}
}

func TestExcerpt(t *testing.T) {
	src := "# はじめに\n\nこれは **大事な** [リンク](https://example.com) です。\n\n```go\nfunc main() {}\n```\n\n![画像](a.png)\n\n- 項目1\n- 項目2"
	got := Excerpt(src, ExcerptLength)
	want := "はじめに これは 大事な リンク です。 項目1 項目2"
	if got != want {
		t.Errorf("Excerpt = %q, want %q", got, want)
	}

	long := Excerpt(strings.Repeat("あ", 200), ExcerptLength)
	if n := len([]rune(long)); n != ExcerptLength {
		t.Errorf("len = %d, want %d", n, ExcerptLength)
	}
	if Excerpt("<script>alert(1)</script>", ExcerptLength) != "" {
		t.Error("raw HTML must not appear in excerpt")
	}
}
