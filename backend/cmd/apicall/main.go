// apicall はローカル確認用のコマンド。サーバーと同じ署名コード（internal/hmacsig）で署名して
// localhost の API を呼ぶ（設計/09 §2）。本番のイメージには入れない（Dockerfile は cmd/api だけをビルドする）。
//
//	docker compose exec api go run ./cmd/apicall GET '/api/v1/posts?page=1'
//	docker compose exec api go run ./cmd/apicall POST /api/v1/admin/auth/login -d @login.json
//	docker compose exec api go run ./cmd/apicall POST /api/v1/admin/posts -d @testdata/post.json
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
)

const (
	defaultBaseURL = "http://localhost:8080"
	sessionFile    = ".apicall_session"
	loginPath      = "/api/v1/admin/auth/login"
	logoutPath     = "/api/v1/admin/auth/logout"
)

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout, os.Stderr, http.DefaultClient); err != nil {
		fmt.Fprintln(os.Stderr, "apicall:", err)
		os.Exit(1)
	}
}

type options struct {
	method  string
	uri     string
	body    []byte
	ip      string
	token   string
	verbose bool
}

func parseArgs(args []string) (*options, error) {
	fs := flag.NewFlagSet("apicall", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	data := fs.String("d", "", "本文（JSON）。@ファイル でファイルの中身をそのまま送る")
	ip := fs.String("ip", "", "X-Forwarded-Client-IP に入れる値")
	token := fs.String("token", "", "セッショントークン（省略時は "+sessionFile+"）")
	verbose := fs.Bool("v", false, "送ったヘッダー・署名の対象・レスポンスのヘッダーを表示する")

	// METHOD PATH の後ろにオプションを書けるように、位置引数とオプションを分けて読む
	var positional []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, usageError(err.Error())
		}
		args = fs.Args()
		if len(args) > 0 {
			positional = append(positional, args[0])
			args = args[1:]
		}
	}
	if len(positional) != 2 {
		return nil, usageError("METHOD と PATH を指定してください")
	}
	o := &options{method: strings.ToUpper(positional[0]), uri: positional[1], ip: *ip, token: *token, verbose: *verbose}
	if !strings.HasPrefix(o.uri, "/") {
		return nil, usageError("PATH は / から始めてください（例: /api/v1/posts）")
	}
	if *data != "" {
		if path, ok := strings.CutPrefix(*data, "@"); ok {
			b, err := os.ReadFile(path) //nolint:gosec // ローカル確認用。指定したファイルをそのまま送る
			if err != nil {
				return nil, err
			}
			o.body = b // 1 バイトも変えずに送る（署名と一致させるため）
		} else {
			o.body = []byte(*data)
		}
	}
	return o, nil
}

func usageError(msg string) error {
	return fmt.Errorf("%s\n使い方: apicall METHOD PATH [-d JSON|@ファイル] [-ip IP] [-token トークン] [-v]", msg)
}

// checkBaseURL は送り先が localhost かを確かめる（本番を呼ばないため）。
func checkBaseURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("APICALL_BASE_URL が正しくありません: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("APICALL_BASE_URL は http:// か https:// で指定してください")
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
	default:
		return nil, fmt.Errorf("送り先は localhost / 127.0.0.1 だけです（指定: %s）", u.Host)
	}
	if u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" {
		return nil, errors.New("APICALL_BASE_URL には http://localhost:8080 のようにホストとポートだけを書いてください")
	}
	return u, nil
}

func run(args []string, getenv func(string) string, stdout, stderr io.Writer, client *http.Client) error {
	if getenv("APP_ENV") == "production" {
		return errors.New("APP_ENV=production では使えません")
	}
	o, err := parseArgs(args)
	if err != nil {
		return err
	}
	baseRaw := getenv("APICALL_BASE_URL")
	if baseRaw == "" {
		baseRaw = defaultBaseURL
	}
	base, err := checkBaseURL(baseRaw)
	if err != nil {
		return err
	}
	secret, err := loadSecret(getenv)
	if err != nil {
		return err
	}
	token := o.token
	if token == "" {
		token = readSession()
	}

	ts := hmacsig.Timestamp(time.Now())
	msg := hmacsig.Message(ts, o.method, o.uri, o.body)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, o.method, base.Scheme+"://"+base.Host+o.uri, bytes.NewReader(o.body))
	if err != nil {
		return err
	}
	req.Header.Set(hmacsig.HeaderTimestamp, ts)
	req.Header.Set(hmacsig.HeaderSignature, hmacsig.Sign(hmacsig.Key(secret), msg))
	if len(o.body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" && o.uri != loginPath {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if o.ip != "" {
		req.Header.Set("X-Forwarded-Client-IP", o.ip)
	}
	if o.verbose {
		fmt.Fprintf(stderr, "> %s %s\n", o.method, req.URL)
		printHeaders(stderr, "> ", req.Header)
		fmt.Fprintf(stderr, "> 署名の対象:\n%s\n\n", indent(msg))
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("送信できませんでした（API は起動していますか？ docker compose exec api で実行していますか？）: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if o.verbose {
		fmt.Fprintf(stderr, "< %s\n", resp.Status)
		printHeaders(stderr, "< ", resp.Header)
		fmt.Fprintln(stderr)
	} else {
		fmt.Fprintln(stderr, resp.Status)
	}
	writeBody(stdout, respBody)

	return afterResponse(o, resp.StatusCode, respBody, stderr)
}

// afterResponse はログイン・ログアウトの結果に合わせて保存したトークンを更新する。
func afterResponse(o *options, status int, body []byte, stderr io.Writer) error {
	switch {
	case o.uri == loginPath && status == http.StatusOK:
		var r struct {
			Data struct {
				SessionToken string `json:"session_token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &r); err != nil || r.Data.SessionToken == "" {
			return errors.New("ログインのレスポンスからトークンを読めませんでした")
		}
		if err := os.WriteFile(sessionFile, []byte(r.Data.SessionToken+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "トークンを %s に保存しました\n", sessionFile)
	case o.uri == logoutPath && status == http.StatusNoContent && o.token == "":
		if err := os.Remove(sessionFile); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// loadSecret は API_HMAC_SECRETS の先頭の値を、環境変数か .env から読む（引数では受け取らない）。
func loadSecret(getenv func(string) string) (string, error) {
	v := getenv("API_HMAC_SECRETS")
	if v == "" {
		v = readDotEnv(".env", "API_HMAC_SECRETS")
	}
	first := strings.TrimSpace(strings.Split(v, ",")[0])
	if first == "" {
		return "", errors.New("API_HMAC_SECRETS がありません（backend/.env に設定してください）")
	}
	return first, nil
}

func readDotEnv(path, key string) string {
	f, err := os.Open(path) //nolint:gosec // 決まったファイル名
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if v, ok := strings.CutPrefix(line, key+"="); ok {
			return strings.Trim(v, `"'`)
		}
	}
	return ""
}

func readSession() string {
	b, err := os.ReadFile(sessionFile)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func writeBody(w io.Writer, body []byte) {
	if len(body) == 0 {
		return
	}
	var out bytes.Buffer
	if json.Indent(&out, body, "", "  ") == nil {
		fmt.Fprintln(w, out.String())
		return
	}
	fmt.Fprintln(w, string(body))
}

func printHeaders(w io.Writer, prefix string, h http.Header) {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := strings.Join(h[k], ", ")
		if k == "Authorization" {
			v = "Bearer ***" // トークンは表示しない
		}
		fmt.Fprintf(w, "%s%s: %s\n", prefix, k, v)
	}
}

func indent(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }
