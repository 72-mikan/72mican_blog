package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
)

var (
	testNow     = time.Unix(1_800_000_000, 0)
	currentKey  = hmacsig.Key("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	previousKey = hmacsig.Key("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")
)

// 署名の検証を通ったら、受け取った本文をそのまま返すエンジン。
func newSignedEngine(keys [][]byte) *gin.Engine {
	r := gin.New()
	r.Use(BodyLimit(1<<20), VerifyHMAC(keys, func() time.Time { return testNow }))
	echo := func(c *gin.Context) {
		b, _ := io.ReadAll(c.Request.Body)
		c.String(http.StatusOK, string(b))
	}
	r.GET("/api/v1/posts", echo)
	r.POST("/api/v1/admin/posts", echo)
	return r
}

type signOpt struct {
	key    []byte
	ts     time.Time
	method string
	uri    string // 署名に使う URI（送る URI と変えて改ざんを再現する）
}

func signedRequest(method, uri, body string, o signOpt) *http.Request {
	if o.key == nil {
		o.key = currentKey
	}
	if o.ts.IsZero() {
		o.ts = testNow
	}
	if o.method == "" {
		o.method = method
	}
	if o.uri == "" {
		o.uri = uri
	}
	ts := strconv.FormatInt(o.ts.Unix(), 10)
	req := httptest.NewRequest(method, uri, strings.NewReader(body))
	req.Header.Set(hmacsig.HeaderTimestamp, ts)
	req.Header.Set(hmacsig.HeaderSignature, hmacsig.Sign(o.key, hmacsig.Message(ts, o.method, o.uri, []byte(body))))
	return req
}

func assertError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status = %d, want %d (body=%s)", w.Code, status, w.Body.String())
	}
	var body apierror.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.Error.Code != code {
		t.Errorf("code = %q, want %q", body.Error.Code, code)
	}
}

func TestVerifyHMAC_Valid(t *testing.T) {
	r := newSignedEngine([][]byte{currentKey})
	body := `{"title":"こんにちは"}`
	w := httptest.NewRecorder()
	r.ServeHTTP(w, signedRequest(http.MethodPost, "/api/v1/admin/posts", body, signOpt{}))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if w.Body.String() != body {
		t.Errorf("handler received body %q, want %q", w.Body.String(), body)
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, signedRequest(http.MethodGet, "/api/v1/posts?page=2&tag=go", "", signOpt{}))
	if w.Code != http.StatusOK {
		t.Fatalf("GET with query: status = %d", w.Code)
	}
}

func TestVerifyHMAC_PreviousSecretDuringRotation(t *testing.T) {
	req := func() *http.Request {
		return signedRequest(http.MethodGet, "/api/v1/posts", "", signOpt{key: previousKey})
	}
	w := httptest.NewRecorder()
	newSignedEngine([][]byte{currentKey, previousKey}).ServeHTTP(w, req())
	if w.Code != http.StatusOK {
		t.Fatalf("rotation: status = %d", w.Code)
	}

	w = httptest.NewRecorder()
	newSignedEngine([][]byte{currentKey}).ServeHTTP(w, req())
	assertError(t, w, http.StatusUnauthorized, apierror.CodeInvalidSignature)
}

func TestVerifyHMAC_Rejects(t *testing.T) {
	r := newSignedEngine([][]byte{currentKey})
	unsigned := func() *http.Request { return httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil) }

	tests := []struct {
		name string
		req  func() *http.Request
	}{
		{"署名なし", unsigned},
		{"タイムスタンプだけ", func() *http.Request {
			req := unsigned()
			req.Header.Set(hmacsig.HeaderTimestamp, strconv.FormatInt(testNow.Unix(), 10))
			return req
		}},
		{"誤った鍵", func() *http.Request {
			return signedRequest(http.MethodGet, "/api/v1/posts", "", signOpt{key: hmacsig.Key("wrong")})
		}},
		{"期限切れ（301 秒前）", func() *http.Request {
			return signedRequest(http.MethodGet, "/api/v1/posts", "", signOpt{ts: testNow.Add(-301 * time.Second)})
		}},
		{"未来すぎる（301 秒後）", func() *http.Request {
			return signedRequest(http.MethodGet, "/api/v1/posts", "", signOpt{ts: testNow.Add(301 * time.Second)})
		}},
		{"クエリの改ざん", func() *http.Request {
			return signedRequest(http.MethodGet, "/api/v1/posts?page=2", "", signOpt{uri: "/api/v1/posts?page=1"})
		}},
		{"メソッドの書き換え", func() *http.Request {
			return signedRequest(http.MethodPost, "/api/v1/admin/posts", "", signOpt{method: http.MethodGet})
		}},
		{"本文の改ざん", func() *http.Request {
			req := signedRequest(http.MethodPost, "/api/v1/admin/posts", `{"a":1}`, signOpt{})
			req.Body = io.NopCloser(strings.NewReader(`{"a":2}`))
			return req
		}},
		{"署名が hex でない", func() *http.Request {
			req := signedRequest(http.MethodGet, "/api/v1/posts", "", signOpt{})
			req.Header.Set(hmacsig.HeaderSignature, "not-hex")
			return req
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, tt.req())
			assertError(t, w, http.StatusUnauthorized, apierror.CodeInvalidSignature)
			if strings.Contains(w.Body.String(), "expired") || strings.Contains(w.Body.String(), "timestamp") {
				t.Error("response must not reveal the reason")
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	r := newSignedEngine([][]byte{currentKey})
	big := strings.Repeat("a", 1<<20+1)

	// Content-Length で判定
	w := httptest.NewRecorder()
	r.ServeHTTP(w, signedRequest(http.MethodPost, "/api/v1/admin/posts", big, signOpt{}))
	assertError(t, w, http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)

	// Content-Length がない（chunked）場合も読み取りの途中で止める
	req := signedRequest(http.MethodPost, "/api/v1/admin/posts", big, signOpt{})
	req.ContentLength = -1
	req.Body = io.NopCloser(bytes.NewReader([]byte(big)))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	assertError(t, w, http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge)
}
