package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
)

// adminSession はログイン済みで管理 API を呼ぶための道具。
type adminSession struct {
	*authFixture
	token string
}

func newAdminSession(t *testing.T) *adminSession {
	t.Helper()
	f := newAuthFixture(t)
	return &adminSession{authFixture: f, token: f.loginOK()}
}

func (a *adminSession) call(method, uri string, body any, out any) int {
	a.t.Helper()
	w := a.do(method, uri, body, a.token, "")
	if out != nil && w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			a.t.Fatalf("%s %s: invalid JSON %q", method, uri, w.Body.String())
		}
	}
	return w.Code
}

func (a *adminSession) mustCall(method, uri string, body any, want int) map[string]any {
	a.t.Helper()
	w := a.do(method, uri, body, a.token, "")
	if w.Code != want {
		a.t.Fatalf("%s %s: status = %d, want %d: %s", method, uri, w.Code, want, w.Body.String())
	}
	var out struct {
		Data map[string]any `json:"data"`
	}
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}
	return out.Data
}

func (a *adminSession) createTag(name, slug string) string {
	a.t.Helper()
	return a.mustCall(http.MethodPost, "/api/v1/admin/tags", map[string]string{"name": name, "slug": slug}, http.StatusCreated)["id"].(string)
}

func postBody(slug, status string, extra map[string]any) map[string]any {
	b := map[string]any{"title": "タイトル " + slug, "slug": slug, "body_markdown": "# はじめに\n\n本文です。", "status": status}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func tomorrowJST() string {
	return time.Now().In(time.FixedZone("JST", 9*3600)).AddDate(0, 0, 1).Format("2006-01-02")
}

func TestAdmin_RequiresSession(t *testing.T) {
	a := newAdminSession(t)
	for _, tc := range []struct{ method, uri string }{
		{http.MethodGet, "/api/v1/admin/posts"},
		{http.MethodPost, "/api/v1/admin/posts"},
		{http.MethodGet, "/api/v1/admin/tags"},
		{http.MethodDelete, "/api/v1/admin/tags/00000000-0000-0000-0000-000000000000"},
	} {
		w := a.do(tc.method, tc.uri, map[string]any{}, "", "")
		if w.Code != http.StatusUnauthorized || errorOf(t, w).Error.Code != apierror.CodeUnauthenticated {
			t.Errorf("%s %s without session: %d", tc.method, tc.uri, w.Code)
		}
	}
}

func TestAdmin_CreatePost(t *testing.T) {
	a := newAdminSession(t)
	goTag := a.createTag("Go", "go")

	d := a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("hello-world", "published", map[string]any{
		"tag_ids":       []string{goTag, goTag}, // 重複は 1 つにまとめる
		"has_promotion": true,
		"body_html":     "<script>alert(1)</script>", // body_html は受け付けない（Go が作る）
		"body_markdown": "# はじめに\n\n[外部](https://example.com) と <script>alert(1)</script>",
	}), http.StatusCreated)

	if d["status"] != "published" || d["is_visible"] != true || d["published_at"] == nil || d["has_promotion"] != true {
		t.Errorf("created = %v", d)
	}
	html, _ := d["body_html"].(string)
	if !strings.Contains(html, `<h1 id="h-はじめに">`) || !strings.Contains(html, `rel="noopener noreferrer"`) || strings.Contains(html, "<script") {
		t.Errorf("body_html = %s", html)
	}
	// 生の HTML のタグは出力しない（中の文字はただのテキストとして残る）
	if d["excerpt"] != "はじめに 外部 と alert(1)" {
		t.Errorf("excerpt = %q", d["excerpt"])
	}
	if tags, _ := d["tags"].([]any); len(tags) != 1 {
		t.Errorf("tags = %v", d["tags"])
	}

	// 公開側にも出る
	var list listResp
	a.publicGet("/api/v1/posts", &list)
	if len(list.Data) != 1 || list.Data[0].Slug != "hello-world" {
		t.Errorf("public list = %v", slugsOf(list.Data))
	}
}

func TestAdmin_CreatePostValidation(t *testing.T) {
	a := newAdminSession(t)
	a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("taken", "draft", nil), http.StatusCreated)

	cases := []struct {
		name   string
		body   map[string]any
		status int
		field  string
	}{
		{"タイトルが空", postBody("a", "draft", map[string]any{"title": " "}), 400, "title"},
		{"slug の形式", postBody("Bad_Slug", "draft", nil), 400, "slug"},
		{"slug の重複", postBody("taken", "draft", nil), 409, "slug"},
		{"作成時に非公開", postBody("p1", "private", nil), 400, "status"},
		{"不正なステータス", postBody("p2", "deleted", nil), 400, "status"},
		{"予約日なしの予約", postBody("p3", "scheduled", nil), 400, "scheduled_date"},
		{"過去の予約日", postBody("p4", "scheduled", map[string]any{"scheduled_date": "2020-01-01"}), 400, "scheduled_date"},
		{"存在しないタグ", postBody("p5", "draft", map[string]any{"tag_ids": []string{"00000000-0000-0000-0000-000000000000"}}), 400, "tag_ids"},
		{"タグの ID の形式", postBody("p6", "draft", map[string]any{"tag_ids": []string{"x"}}), 400, "tag_ids"},
		{"概要が長い", postBody("p7", "draft", map[string]any{"excerpt": strings.Repeat("あ", 301)}), 400, "excerpt"},
		{"本文が長い", postBody("p8", "draft", map[string]any{"body_markdown": strings.Repeat("a", 100001)}), 400, "body_markdown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := a.do(http.MethodPost, "/api/v1/admin/posts", tc.body, a.token, "")
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d: %s", w.Code, tc.status, w.Body.String())
			}
			e := errorOf(t, w)
			found := false
			for _, d := range e.Error.Details {
				found = found || d.Field == tc.field
			}
			if !found {
				t.Errorf("details = %+v, want field %q", e.Error.Details, tc.field)
			}
		})
	}
}

func TestAdmin_ScheduledPost(t *testing.T) {
	a := newAdminSession(t)
	date := tomorrowJST()
	d := a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("new-year", "scheduled", map[string]any{"scheduled_date": date}), http.StatusCreated)
	want := date + "T07:00:00+09:00"
	wantT, _ := time.Parse(time.RFC3339, want)
	gotT, _ := time.Parse(time.RFC3339Nano, d["published_at"].(string))
	if !gotT.Equal(wantT) || d["scheduled_date"] != date || d["is_visible"] != false {
		t.Errorf("scheduled = %v (want published_at %s)", d, want)
	}
	// 公開日時前なので公開側には出ない
	var e apierror.ErrorResponse
	if code := a.publicGet("/api/v1/posts/new-year", &e); code != http.StatusNotFound {
		t.Errorf("public detail before the date: %d", code)
	}
}

func TestAdmin_UpdatePost(t *testing.T) {
	a := newAdminSession(t)
	created := a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("old-slug", "published", nil), http.StatusCreated)
	id, updatedAt := created["id"].(string), created["updated_at"].(string)

	body := postBody("new-slug", "published", map[string]any{"body_markdown": "## 変更後", "updated_at": updatedAt})
	d := a.mustCall(http.MethodPut, "/api/v1/admin/posts/"+id, body, http.StatusOK)
	post := d["post"].(map[string]any)
	if d["previous_slug"] != "old-slug" || post["slug"] != "new-slug" || d["was_visible"] != true || d["is_visible"] != true {
		t.Errorf("update = %v", d)
	}
	if !strings.Contains(post["body_html"].(string), "変更後") {
		t.Errorf("body_html was not regenerated: %v", post["body_html"])
	}
	if post["published_at"] != created["published_at"] {
		t.Errorf("published_at must be kept: %v -> %v", created["published_at"], post["published_at"])
	}

	// 古い updated_at では 409（別の画面で更新済み）
	w := a.do(http.MethodPut, "/api/v1/admin/posts/"+id, body, a.token, "")
	if w.Code != http.StatusConflict || errorOf(t, w).Error.Code != apierror.CodeConflict {
		t.Errorf("stale update: %d %s", w.Code, w.Body.String())
	}
	// updated_at なしは 400
	delete(body, "updated_at")
	if code := a.call(http.MethodPut, "/api/v1/admin/posts/"+id, body, nil); code != http.StatusBadRequest {
		t.Errorf("without updated_at: %d", code)
	}
	// 許されない遷移（published → scheduled は PUT でもできない）
	body = postBody("new-slug", "scheduled", map[string]any{"scheduled_date": tomorrowJST(), "updated_at": post["updated_at"]})
	if code := a.call(http.MethodPut, "/api/v1/admin/posts/"+id, body, nil); code != http.StatusBadRequest {
		t.Errorf("published -> scheduled: %d", code)
	}
	// 存在しない記事・ID の形式
	body["status"] = "published"
	if code := a.call(http.MethodPut, "/api/v1/admin/posts/00000000-0000-0000-0000-000000000000", body, nil); code != http.StatusNotFound {
		t.Errorf("unknown id: %d", code)
	}
	if code := a.call(http.MethodGet, "/api/v1/admin/posts/not-a-uuid", nil, nil); code != http.StatusNotFound {
		t.Errorf("invalid id: %d", code)
	}
}

func TestAdmin_ChangeStatus(t *testing.T) {
	a := newAdminSession(t)
	published := "2025-06-01T00:00:00Z"
	created := a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("toggle", "published", map[string]any{"published_at": published}), http.StatusCreated)
	id := created["id"].(string)
	change := func(status string, updatedAt any, extra map[string]any, want int) map[string]any {
		body := map[string]any{"status": status, "updated_at": updatedAt}
		for k, v := range extra {
			body[k] = v
		}
		return a.mustCall(http.MethodPatch, "/api/v1/admin/posts/"+id+"/status", body, want)
	}

	d := change("private", created["updated_at"], nil, http.StatusOK)
	if d["was_visible"] != true || d["is_visible"] != false || d["published_at"] != published {
		t.Errorf("-> private: %v", d)
	}
	d = change("published", d["updated_at"], nil, http.StatusOK)
	if d["was_visible"] != false || d["is_visible"] != true || d["published_at"] != published {
		t.Errorf("private -> published must keep the original date: %v", d)
	}
	d = change("draft", d["updated_at"], nil, http.StatusOK)
	if d["is_visible"] != false {
		t.Errorf("-> draft: %v", d)
	}
	// draft → private は状態遷移図にない
	w := a.do(http.MethodPatch, "/api/v1/admin/posts/"+id+"/status", map[string]any{"status": "private", "updated_at": d["updated_at"]}, a.token, "")
	if w.Code != http.StatusBadRequest {
		t.Errorf("draft -> private: %d", w.Code)
	}
	d = change("scheduled", d["updated_at"], map[string]any{"scheduled_date": tomorrowJST()}, http.StatusOK)
	if d["was_visible"] != false || d["is_visible"] != false || d["scheduled_date"] != tomorrowJST() {
		t.Errorf("draft -> scheduled: %v", d)
	}
	// 古い updated_at
	w = a.do(http.MethodPatch, "/api/v1/admin/posts/"+id+"/status", map[string]any{"status": "draft", "updated_at": created["updated_at"]}, a.token, "")
	if w.Code != http.StatusConflict {
		t.Errorf("stale: %d", w.Code)
	}
}

func TestAdmin_DeleteAndList(t *testing.T) {
	a := newAdminSession(t)
	var ids []string
	for i, st := range []string{"draft", "published", "draft"} {
		ids = append(ids, a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody(fmt.Sprintf("p-%d", i), st, nil), http.StatusCreated)["id"].(string))
	}

	var list struct {
		Data []map[string]any `json:"data"`
		Meta map[string]any   `json:"meta"`
	}
	a.call(http.MethodGet, "/api/v1/admin/posts?status=draft", nil, &list)
	if len(list.Data) != 2 || list.Meta["total"] != float64(2) {
		t.Errorf("draft list = %v", list)
	}
	if _, ok := list.Data[0]["body_markdown"]; ok {
		t.Error("list must not include the body")
	}
	a.call(http.MethodGet, "/api/v1/admin/posts?per_page=2&page=2", nil, &list)
	if len(list.Data) != 1 || list.Meta["total"] != float64(3) {
		t.Errorf("page 2 = %v", list)
	}
	if code := a.call(http.MethodGet, "/api/v1/admin/posts?status=deleted", nil, nil); code != http.StatusBadRequest {
		t.Errorf("invalid status filter: %d", code)
	}

	d := a.mustCall(http.MethodDelete, "/api/v1/admin/posts/"+ids[1], nil, http.StatusOK)
	if d["slug"] != "p-1" || d["was_visible"] != true {
		t.Errorf("delete = %v", d)
	}
	if code := a.call(http.MethodGet, "/api/v1/admin/posts/"+ids[1], nil, nil); code != http.StatusNotFound {
		t.Errorf("get deleted: %d", code)
	}
	if code := a.call(http.MethodDelete, "/api/v1/admin/posts/"+ids[1], nil, nil); code != http.StatusNotFound {
		t.Errorf("delete twice: %d", code)
	}
}

func TestAdmin_Tags(t *testing.T) {
	a := newAdminSession(t)
	goID := a.createTag("Go", "go")
	a.createTag("Web", "web")
	a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("p", "draft", map[string]any{"tag_ids": []string{goID}}), http.StatusCreated)

	if code := a.call(http.MethodPost, "/api/v1/admin/tags", map[string]string{"name": "Go", "slug": "golang"}, nil); code != http.StatusConflict {
		t.Errorf("duplicate name: %d", code)
	}
	if code := a.call(http.MethodPost, "/api/v1/admin/tags", map[string]string{"name": "", "slug": "Bad"}, nil); code != http.StatusBadRequest {
		t.Errorf("invalid: %d", code)
	}

	var list struct {
		Data []map[string]any `json:"data"`
	}
	a.call(http.MethodGet, "/api/v1/admin/tags", nil, &list)
	if len(list.Data) != 2 || list.Data[0]["slug"] != "go" || list.Data[0]["post_count"] != float64(1) || list.Data[1]["post_count"] != float64(0) {
		t.Errorf("tags = %v", list.Data)
	}

	d := a.mustCall(http.MethodPut, "/api/v1/admin/tags/"+goID, map[string]string{"name": "Golang", "slug": "golang"}, http.StatusOK)
	if d["name"] != "Golang" {
		t.Errorf("update = %v", d)
	}
	if code := a.call(http.MethodPut, "/api/v1/admin/tags/"+goID, map[string]string{"name": "Web", "slug": "x"}, nil); code != http.StatusConflict {
		t.Errorf("update to a duplicate name: %d", code)
	}

	a.mustCall(http.MethodDelete, "/api/v1/admin/tags/"+goID, nil, http.StatusNoContent)
	if code := a.call(http.MethodDelete, "/api/v1/admin/tags/"+goID, nil, nil); code != http.StatusNotFound {
		t.Errorf("delete twice: %d", code)
	}
	a.call(http.MethodGet, "/api/v1/admin/tags", nil, &list)
	if len(list.Data) != 1 {
		t.Errorf("after delete = %v", list.Data)
	}
}

func (a *adminSession) publicGet(uri string, out any) int {
	a.t.Helper()
	w := a.do(http.MethodGet, uri, nil, "", "")
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			a.t.Fatalf("GET %s: invalid JSON %q", uri, w.Body.String())
		}
	}
	return w.Code
}

var _ = httptest.NewRecorder

// 予約中で絞り込んだときは公開予定日時の早い順に並ぶ。
func TestAdmin_ListScheduledOrder(t *testing.T) {
	a := newAdminSession(t)
	jst := time.FixedZone("JST", 9*3600)
	later := time.Now().In(jst).AddDate(0, 0, 5).Format("2006-01-02")
	sooner := time.Now().In(jst).AddDate(0, 0, 2).Format("2006-01-02")
	a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("later", "scheduled", map[string]any{"scheduled_date": later}), http.StatusCreated)
	a.mustCall(http.MethodPost, "/api/v1/admin/posts", postBody("sooner", "scheduled", map[string]any{"scheduled_date": sooner}), http.StatusCreated)

	var list struct {
		Data []map[string]any `json:"data"`
	}
	a.call(http.MethodGet, "/api/v1/admin/posts?status=scheduled", nil, &list)
	if len(list.Data) != 2 || list.Data[0]["slug"] != "sooner" {
		t.Errorf("scheduled order = %v", list.Data)
	}
	a.call(http.MethodGet, "/api/v1/admin/posts", nil, &list)
	if len(list.Data) != 2 || list.Data[0]["slug"] != "sooner" { // 全件は更新日時の新しい順（後から作った sooner が先）
		t.Errorf("default order = %v", list.Data)
	}
}
