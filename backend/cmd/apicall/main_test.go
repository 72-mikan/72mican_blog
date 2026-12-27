package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
)

const testSecret = "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd"

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestCheckBaseURL(t *testing.T) {
	for _, ok := range []string{"http://localhost:8080", "http://127.0.0.1:8081", "http://[::1]:8080", "https://localhost", "http://localhost:8080/"} {
		if _, err := checkBaseURL(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, ng := range []string{
		"https://api.example.com",
		"http://localhost.example.com:8080",
		"http://127.0.0.2:8080",
		"http://192.168.0.10:8080",
		"http://api:8080",
		"http://evil@localhost:8080",
		"http://localhost:8080/api",
		"ftp://localhost",
		"localhost:8080",
	} {
		if _, err := checkBaseURL(ng); err == nil {
			t.Errorf("%s must be rejected", ng)
		}
	}
}

// localhost 以外が指定されたら、何も送らずにエラーで止まる。
func TestRun_RefusesNonLocalhost(t *testing.T) {
	sent := false
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		sent = true
		return nil, io.EOF
	})}
	err := run([]string{"GET", "/api/v1/posts"}, envOf(map[string]string{
		"APICALL_BASE_URL": "https://blog-api.example.com", "API_HMAC_SECRETS": testSecret,
	}), io.Discard, io.Discard, client)
	if err == nil || sent {
		t.Fatalf("err = %v, sent = %v", err, sent)
	}
}

func TestRun_RefusesProduction(t *testing.T) {
	err := run([]string{"GET", "/api/v1/posts"}, envOf(map[string]string{"APP_ENV": "production", "API_HMAC_SECRETS": testSecret}),
		io.Discard, io.Discard, http.DefaultClient)
	if err == nil {
		t.Fatal("must not run in production")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// サーバーと同じ署名を付け、本文を変えずに送る。ログインでトークンを保存し、次から付ける。
func TestRun_SignsAndKeepsSession(t *testing.T) {
	t.Chdir(t.TempDir())
	body := []byte("{\n  \"email\": \"a@example.com\" }\n")
	if err := os.WriteFile(filepath.Join(".", "login.json"), body, 0o600); err != nil {
		t.Fatal(err)
	}

	var got []*http.Request
	var gotBodies [][]byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		msg := hmacsig.Message(r.Header.Get(hmacsig.HeaderTimestamp), r.Method, r.RequestURI, b)
		if !hmacsig.Verify([][]byte{hmacsig.Key(testSecret)}, msg, r.Header.Get(hmacsig.HeaderSignature)) ||
			!hmacsig.ValidTimestamp(r.Header.Get(hmacsig.HeaderTimestamp), time.Now()) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		got = append(got, r)
		gotBodies = append(gotBodies, b)
		switch r.URL.Path {
		case loginPath:
			_, _ = w.Write([]byte(`{"data":{"session_token":"tok123"}}`))
		case logoutPath:
			w.WriteHeader(http.StatusNoContent)
		default:
			_, _ = w.Write([]byte(`{"data":[]}`))
		}
	}))
	defer srv.Close()
	base := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	env := envOf(map[string]string{"APICALL_BASE_URL": base, "API_HMAC_SECRETS": testSecret + ",old"})

	var out, errOut bytes.Buffer
	if err := run([]string{"POST", loginPath, "-d", "@login.json", "-ip", "203.0.113.10"}, env, &out, &errOut, srv.Client()); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !bytes.Equal(gotBodies[0], body) || got[0].Header.Get("X-Forwarded-Client-IP") != "203.0.113.10" {
		t.Fatalf("login request: %d %q", len(got), gotBodies)
	}
	if got[0].Header.Get("Authorization") != "" {
		t.Error("login must not send a token")
	}
	if readSession() != "tok123" {
		t.Fatalf("session = %q", readSession())
	}
	if fi, _ := os.Stat(sessionFile); fi.Mode().Perm() != 0o600 {
		t.Errorf("session file mode = %v", fi.Mode().Perm())
	}

	// クエリも署名の対象にそのまま入る。オプションは後ろに書いてもよい
	if err := run([]string{"GET", "/api/v1/admin/posts?status=draft&page=1", "-v"}, env, &out, &errOut, srv.Client()); err != nil {
		t.Fatal(err)
	}
	if got[1].Header.Get("Authorization") != "Bearer tok123" || got[1].RequestURI != "/api/v1/admin/posts?status=draft&page=1" {
		t.Errorf("request = %s %v", got[1].RequestURI, got[1].Header)
	}
	if strings.Contains(errOut.String(), "tok123") {
		t.Error("verbose output must not show the token")
	}

	if err := run([]string{"POST", logoutPath}, env, &out, &errOut, srv.Client()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sessionFile); !os.IsNotExist(err) {
		t.Error("logout must remove the session file")
	}
}

func TestParseArgs(t *testing.T) {
	for _, bad := range [][]string{{}, {"GET"}, {"GET", "api/v1/posts"}, {"GET", "/a", "/b"}, {"GET", "/a", "-x"}} {
		if _, err := parseArgs(bad); err == nil {
			t.Errorf("%v must be rejected", bad)
		}
	}
	o, err := parseArgs([]string{"-v", "post", "/api/v1/contact", "-d", `{"a":1}`})
	if err != nil || o.method != "POST" || string(o.body) != `{"a":1}` || !o.verbose {
		t.Errorf("parse = %+v, %v", o, err)
	}
}

func TestLoadSecret(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := loadSecret(envOf(nil)); err == nil {
		t.Error("missing secret must be an error")
	}
	_ = os.WriteFile(".env", []byte("# comment\nAPI_HMAC_SECRETS="+testSecret+",prev\n"), 0o600)
	if s, err := loadSecret(envOf(nil)); err != nil || s != testSecret {
		t.Errorf("from .env = %q, %v", s, err)
	}
}
