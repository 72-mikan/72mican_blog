package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
	"github.com/72-mikan/72mican_blog/backend/internal/testutil"
)

const testSecret = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"

// publicFixture は実際の DB とルーター（署名の検証つき）で公開 API を試すための準備。
type publicFixture struct {
	t       *testing.T
	db      *testutil.TestDB
	router  *gin.Engine
	adminID string
}

func newPublicFixture(t *testing.T) *publicFixture {
	t.Helper()
	db := testutil.NewDB(t)
	cfg := &config.Config{AppEnv: config.EnvDevelopment, HMACSecrets: []string{testSecret}}
	svc := service.NewPublicService(repository.NewPostRepository(db.App), repository.NewTagRepository(db.App), "https://media.example.com/")
	r := NewRouter(cfg, slog.New(slog.DiscardHandler), Deps{
		Public: NewPublicHandler(svc),
		PingDB: func(ctx context.Context) error { return repository.Ping(ctx, db.App) },
	})
	f := &publicFixture{t: t, db: db, router: r}
	f.exec(`INSERT INTO app.admin_users (email, password_hash, display_name, totp_secret)
		VALUES ('admin@example.com', 'x', 'mican', 'x') RETURNING id`, &f.adminID)
	return f
}

func (f *publicFixture) exec(sql string, dest ...any) {
	f.t.Helper()
	ctx := context.Background()
	var err error
	if len(dest) > 0 {
		err = f.db.App.QueryRow(ctx, sql).Scan(dest...)
	} else {
		_, err = f.db.App.Exec(ctx, sql)
	}
	if err != nil {
		f.t.Fatalf("exec %q: %v", sql, err)
	}
}

// post は記事を作る。published は現在からの相対時間（nil なら公開日時なし）。
func (f *publicFixture) post(slug, status string, published *time.Duration, tags ...string) string {
	f.t.Helper()
	pub := "NULL"
	if published != nil {
		pub = fmt.Sprintf("now() + interval '%d seconds'", int(published.Seconds()))
	}
	var id string
	f.exec(fmt.Sprintf(`INSERT INTO app.posts (author_id, slug, title, excerpt, body_markdown, body_html, status, published_at)
		VALUES ('%s', '%s', 'タイトル %s', '概要', '# 本文', '<h1>本文</h1>', '%s', %s) RETURNING id`,
		f.adminID, slug, slug, status, pub), &id)
	for _, tag := range tags {
		f.exec(fmt.Sprintf(`INSERT INTO app.tags (name, slug) VALUES ('%s', '%s') ON CONFLICT (slug) DO NOTHING`, strings.ToUpper(tag), tag))
		f.exec(fmt.Sprintf(`INSERT INTO app.post_tags (post_id, tag_id) SELECT '%s', id FROM app.tags WHERE slug = '%s'`, id, tag))
	}
	return id
}

func (f *publicFixture) get(uri string, out any) int {
	f.t.Helper()
	ts := hmacsig.Timestamp(time.Now())
	req := httptest.NewRequest(http.MethodGet, uri, nil)
	req.Header.Set(hmacsig.HeaderTimestamp, ts)
	req.Header.Set(hmacsig.HeaderSignature, hmacsig.Sign(hmacsig.Key(testSecret), hmacsig.Message(ts, http.MethodGet, uri, nil)))
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			f.t.Fatalf("GET %s: invalid JSON %q: %v", uri, w.Body.String(), err)
		}
	}
	return w.Code
}

func ago(d time.Duration) *time.Duration   { d = -d; return &d }
func later(d time.Duration) *time.Duration { return &d }

type listResp struct {
	Data []publicPostJSON `json:"data"`
	Meta service.PageMeta `json:"meta"`
}

func slugsOf(posts []publicPostJSON) []string {
	out := make([]string, 0, len(posts))
	for _, p := range posts {
		out = append(out, p.Slug)
	}
	return out
}

// 公開中の記事だけが一覧・詳細・slug 一覧・タグ数に出る（下書き・非公開・公開日時前の予約は出ない）。
func TestPublic_OnlyVisiblePosts(t *testing.T) {
	f := newPublicFixture(t)
	f.post("published-old", "published", ago(48*time.Hour), "go")
	f.post("published-new", "published", ago(time.Hour), "go", "web")
	f.post("scheduled-due", "scheduled", ago(time.Minute), "go") // 公開日時を過ぎた予約は表示する
	f.post("scheduled-future", "scheduled", later(time.Hour), "go", "secret")
	f.post("draft", "draft", nil, "secret")
	f.post("draft-with-date", "draft", ago(time.Hour), "go")
	f.post("private", "private", ago(time.Hour), "go")

	var list listResp
	if code := f.get("/api/v1/posts", &list); code != http.StatusOK {
		t.Fatalf("list status = %d", code)
	}
	want := []string{"scheduled-due", "published-new", "published-old"}
	if got := slugsOf(list.Data); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("list = %v, want %v", got, want)
	}
	if list.Meta.Total != 3 || list.Meta.TotalPages != 1 {
		t.Errorf("meta = %+v", list.Meta)
	}

	for _, slug := range []string{"scheduled-future", "draft", "draft-with-date", "private", "no-such-post"} {
		var e apierror.ErrorResponse
		if code := f.get("/api/v1/posts/"+slug, &e); code != http.StatusNotFound || e.Error.Code != apierror.CodeNotFound {
			t.Errorf("GET %s: status = %d, code = %q, want 404", slug, code, e.Error.Code)
		}
	}

	var feed struct {
		Data []feedItemJSON `json:"data"`
	}
	f.get("/api/v1/feed", &feed)
	if len(feed.Data) != 3 {
		t.Errorf("feed = %+v, want 3 items", feed.Data)
	}

	var tags struct {
		Data []tagJSON `json:"data"`
	}
	f.get("/api/v1/tags", &tags)
	got := map[string]int{}
	for _, tg := range tags.Data {
		got[tg.Slug] = tg.PostCount
	}
	if got["go"] != 3 || got["web"] != 1 {
		t.Errorf("tag counts = %v", got)
	}
	if _, ok := got["secret"]; ok {
		t.Error("tags only on non-public posts must not appear")
	}
}

func TestPublic_GetPostDetail(t *testing.T) {
	f := newPublicFixture(t)
	f.post("hello-world", "published", ago(time.Hour), "web", "go")

	var resp struct {
		Data map[string]any `json:"data"`
	}
	if code := f.get("/api/v1/posts/hello-world", &resp); code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	d := resp.Data
	if d["slug"] != "hello-world" || d["body_html"] != "<h1>本文</h1>" || d["cover_image_url"] != nil {
		t.Errorf("unexpected detail: %v", d)
	}
	if _, ok := d["body_markdown"]; ok {
		t.Error("public API must not return body_markdown")
	}
	if author, _ := d["author"].(map[string]any); author["display_name"] != "mican" {
		t.Errorf("author = %v", d["author"])
	}
	tags, _ := d["tags"].([]any)
	if len(tags) != 2 || tags[0].(map[string]any)["slug"] != "go" {
		t.Errorf("tags must be sorted by name: %v", tags)
	}
	if s, _ := d["published_at"].(string); !strings.HasSuffix(s, "Z") {
		t.Errorf("published_at must be UTC: %v", d["published_at"])
	}
}

func TestPublic_CoverImageURL(t *testing.T) {
	f := newPublicFixture(t)
	id := f.post("with-cover", "published", ago(time.Hour))
	var mediaID string
	f.exec(fmt.Sprintf(`INSERT INTO app.media (uploaded_by, storage_path, original_filename, mime_type, size_bytes)
		VALUES ('%s', 'posts/2026/12/abc.webp', 'a.webp', 'image/webp', 100) RETURNING id`, f.adminID), &mediaID)
	f.exec(fmt.Sprintf(`UPDATE app.posts SET cover_media_id = '%s' WHERE id = '%s'`, mediaID, id))

	var list listResp
	f.get("/api/v1/posts", &list)
	if len(list.Data) != 1 || list.Data[0].CoverImageURL == nil ||
		*list.Data[0].CoverImageURL != "https://media.example.com/posts/2026/12/abc.webp" {
		t.Errorf("cover_image_url = %v", list.Data)
	}
}

func TestPublic_PaginationAndTagFilter(t *testing.T) {
	f := newPublicFixture(t)
	for i := range 12 {
		tag := "odd"
		if i%2 == 0 {
			tag = "even"
		}
		f.post(fmt.Sprintf("post-%02d", i), "published", ago(time.Duration(i+1)*time.Hour), tag)
	}

	var p1, p2, p3 listResp
	f.get("/api/v1/posts?page=1&per_page=5", &p1)
	f.get("/api/v1/posts?page=3&per_page=5", &p3)
	f.get("/api/v1/posts?page=9", &p2)
	if len(p1.Data) != 5 || p1.Data[0].Slug != "post-00" || p1.Meta.TotalPages != 3 || p1.Meta.Total != 12 {
		t.Errorf("page1 = %v %+v", slugsOf(p1.Data), p1.Meta)
	}
	if len(p3.Data) != 2 || p3.Data[1].Slug != "post-11" {
		t.Errorf("page3 = %v", slugsOf(p3.Data))
	}
	if len(p2.Data) != 0 || p2.Meta.Total != 12 {
		t.Errorf("page beyond the end = %v %+v", slugsOf(p2.Data), p2.Meta)
	}

	var even, none listResp
	f.get("/api/v1/posts?tag=even", &even)
	if even.Meta.Total != 6 || len(even.Data) != 6 || even.Data[0].Slug != "post-00" {
		t.Errorf("tag=even = %v %+v", slugsOf(even.Data), even.Meta)
	}
	f.get("/api/v1/posts?tag=no-such-tag", &none)
	if none.Meta.Total != 0 || len(none.Data) != 0 || none.Data == nil {
		t.Errorf("unknown tag = %+v", none)
	}
}

func TestPublic_InvalidQuery(t *testing.T) {
	f := newPublicFixture(t)
	for _, uri := range []string{
		"/api/v1/posts?page=0", "/api/v1/posts?page=abc", "/api/v1/posts?per_page=51",
		"/api/v1/posts?per_page=0", "/api/v1/posts?tag=Bad_Tag",
	} {
		var e apierror.ErrorResponse
		if code := f.get(uri, &e); code != http.StatusBadRequest || e.Error.Code != apierror.CodeValidation {
			t.Errorf("GET %s: status = %d code = %q, want 400", uri, code, e.Error.Code)
		}
	}
	var e apierror.ErrorResponse
	if code := f.get("/api/v1/posts/Bad_Slug", &e); code != http.StatusNotFound {
		t.Errorf("invalid slug: status = %d, want 404", code)
	}
}

func TestPublic_RequiresSignature(t *testing.T) {
	f := newPublicFixture(t)
	f.post("hello", "published", ago(time.Hour))
	for _, uri := range []string{"/api/v1/posts", "/api/v1/posts/hello", "/api/v1/tags", "/api/v1/feed", "/api/v1/healthz/db"} {
		w := httptest.NewRecorder()
		f.router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, uri, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("GET %s without signature: status = %d, want 401", uri, w.Code)
		}
	}
	var ok map[string]string
	if code := f.get("/api/v1/healthz/db", &ok); code != http.StatusOK || ok["status"] != "ok" {
		t.Errorf("healthz/db = %d %v", code, ok)
	}
}
