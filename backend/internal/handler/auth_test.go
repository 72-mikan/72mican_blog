package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
	"github.com/72-mikan/72mican_blog/backend/internal/markdown"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
	"github.com/72-mikan/72mican_blog/backend/internal/testutil"
)

const (
	adminEmail    = "admin@example.com"
	adminPassword = "a long enough password"
	testTOTPKey   = "abababababababababababababababababababababababababababababababab"
)

var fastArgon2 = auth.Argon2Params{MemoryKiB: 8 * 1024, Time: 1, Threads: 1}

type fakeTurnstile struct{}

func (fakeTurnstile) Verify(_ context.Context, token, _ string) (bool, error) {
	return token == "ok", nil
}

// testClock はテストで進められる時計（TOTP の時間枠を進めるため）。
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time          { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *testClock) Advance(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

type authFixture struct {
	t      *testing.T
	db     *testutil.TestDB
	router *gin.Engine
	clock  *testClock
	secret string // TOTP の秘密の値（認証アプリの代わりにコードを作る）
}

func newAuthFixture(t *testing.T) *authFixture {
	t.Helper()
	ctx := context.Background()
	db := testutil.NewDB(t)
	box, _ := auth.NewSecretBox(testTOTPKey)
	clock := &testClock{t: time.Now()}

	// createadmin と同じ方法で管理者を作る
	key, err := auth.GenerateTOTP(service.TOTPIssuer, adminEmail)
	if err != nil {
		t.Fatal(err)
	}
	code, _ := auth.GenerateTOTPCode(key.Secret, clock.Now())
	setup := service.NewAdminSetup(repository.NewAdminRepository(db.App), box, fastArgon2, clock.Now)
	if _, err := setup.Create(ctx, service.CreateAdminInput{
		Email: adminEmail, DisplayName: "mican", Password: adminPassword, TOTP: key, Code: code,
	}); err != nil {
		t.Fatal(err)
	}

	svc, err := service.NewAuthService(repository.NewAuthRepository(db.App), fakeTurnstile{}, box, fastArgon2,
		service.LoginLimits{Window: 10 * time.Minute, MaxFailsByEmail: 3, MaxFailsByIP: 5},
		service.SessionTTL{Absolute: 168 * time.Hour, Idle: 24 * time.Hour}, clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{AppEnv: config.EnvDevelopment, HMACSecrets: []string{testSecret}}
	publicSvc := service.NewPublicService(repository.NewPostRepository(db.App), repository.NewTagRepository(db.App), "https://media.example.com")
	postSvc, err := service.NewAdminPostService(repository.NewAdminPostRepository(db.App),
		markdown.New(markdown.Options{SponsoredDomains: []string{"amazon.co.jp"}}), "07:00", time.Now) // 公開の判定は DB の now() と比べるので実際の時刻
	if err != nil {
		t.Fatal(err)
	}
	r := NewRouter(cfg, slog.New(slog.DiscardHandler), Deps{
		Public: NewPublicHandler(publicSvc),
		Auth:   NewAuthHandler(svc), Authenticate: AuthenticatorFrom(svc),
		Posts: NewAdminPostHandler(postSvc, publicSvc.MediaURL),
		Tags:  NewAdminTagHandler(service.NewAdminTagService(repository.NewTagRepository(db.App))),
	})
	// 初期設定で使ったコードの時間枠を過ぎておく
	clock.Advance(30 * time.Second)
	return &authFixture{t: t, db: db, router: r, clock: clock, secret: key.Secret}
}

func (f *authFixture) code() string {
	c, err := auth.GenerateTOTPCode(f.secret, f.clock.Now())
	if err != nil {
		f.t.Fatal(err)
	}
	return c
}

func (f *authFixture) do(method, uri string, body any, token, ip string) *httptest.ResponseRecorder {
	f.t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	ts := hmacsig.Timestamp(time.Now())
	req := httptest.NewRequest(method, uri, bytes.NewReader(b))
	req.Header.Set(hmacsig.HeaderTimestamp, ts)
	req.Header.Set(hmacsig.HeaderSignature, hmacsig.Sign(hmacsig.Key(testSecret), hmacsig.Message(ts, method, uri, b)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if ip != "" {
		req.Header.Set("X-Forwarded-Client-IP", ip)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)
	return w
}

func (f *authFixture) login(email, password, code, ip string) *httptest.ResponseRecorder {
	return f.do(http.MethodPost, "/api/v1/admin/auth/login", map[string]string{
		"email": email, "password": password, "totp_code": code, "turnstile_token": "ok",
	}, "", ip)
}

func (f *authFixture) loginOK() string {
	f.t.Helper()
	w := f.login(adminEmail, adminPassword, f.code(), "203.0.113.1")
	if w.Code != http.StatusOK {
		f.t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			SessionToken string `json:"session_token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	f.clock.Advance(30 * time.Second) // 次のログインでは次の時間枠のコードを使う
	return resp.Data.SessionToken
}

func errorOf(t *testing.T, w *httptest.ResponseRecorder) apierror.ErrorResponse {
	t.Helper()
	var e apierror.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
		t.Fatalf("invalid JSON %q", w.Body.String())
	}
	return e
}

func TestAuth_LoginMeLogout(t *testing.T) {
	f := newAuthFixture(t)
	w := f.login("Admin@Example.com", adminPassword, f.code(), "203.0.113.1")
	if w.Code != http.StatusOK {
		t.Fatalf("login: %d %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			SessionToken string `json:"session_token"`
			ExpiresAt    string `json:"expires_at"`
			User         struct {
				DisplayName string `json:"display_name"`
			} `json:"user"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	token := resp.Data.SessionToken
	if !auth.ValidSessionTokenFormat(token) || resp.Data.User.DisplayName != "mican" || resp.Data.ExpiresAt == "" {
		t.Fatalf("login response = %s", w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("login response must not be cached")
	}

	// DB にはトークンそのものではなくハッシュだけが保存される
	var stored string
	_ = f.db.App.QueryRow(context.Background(), `SELECT token_hash FROM app.admin_sessions`).Scan(&stored)
	if stored == token || stored != auth.HashSessionToken(token) {
		t.Error("only the SHA-256 of the token must be stored")
	}

	if w := f.do(http.MethodGet, "/api/v1/admin/auth/me", nil, token, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), adminEmail) {
		t.Fatalf("me: %d %s", w.Code, w.Body.String())
	}
	if w := f.do(http.MethodPost, "/api/v1/admin/auth/logout", nil, token, ""); w.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", w.Code)
	}
	if w := f.do(http.MethodGet, "/api/v1/admin/auth/me", nil, token, ""); w.Code != http.StatusUnauthorized ||
		errorOf(t, w).Error.Code != apierror.CodeUnauthenticated {
		t.Fatalf("me after logout: %d", w.Code)
	}
}

// パスワード・認証コード・メールアドレスのどれが違っても、同じ応答（401・同じメッセージ）になる。
func TestAuth_InvalidCredentialsAreIndistinguishable(t *testing.T) {
	f := newAuthFixture(t)
	wrongCode := "000000"
	if f.code() == wrongCode {
		wrongCode = "111111"
	}
	cases := map[string]*httptest.ResponseRecorder{
		"パスワードの誤り": f.login(adminEmail, "wrong password!!", f.code(), ""),
		"認証コードの誤り": f.login(adminEmail, adminPassword, wrongCode, ""),
		"存在しないメール": f.login("nobody@example.com", adminPassword, f.code(), ""),
	}
	var first string
	for name, w := range cases {
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d", name, w.Code)
		}
		e := errorOf(t, w)
		if e.Error.Code != apierror.CodeInvalidCredentials {
			t.Errorf("%s: code = %s", name, e.Error.Code)
		}
		if first == "" {
			first = w.Body.String()
		} else if w.Body.String() != first {
			t.Errorf("%s: response differs: %s vs %s", name, w.Body.String(), first)
		}
	}
}

func TestAuth_TOTPCodeCannotBeReused(t *testing.T) {
	f := newAuthFixture(t)
	code := f.code()
	if w := f.login(adminEmail, adminPassword, code, ""); w.Code != http.StatusOK {
		t.Fatalf("first login: %d %s", w.Code, w.Body.String())
	}
	if w := f.login(adminEmail, adminPassword, code, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("reused code: status = %d, want 401", w.Code)
	}
	// 前の時間枠のコード（許容範囲内でも、使った枠より前）も使えない
	prev, _ := auth.GenerateTOTPCode(f.secret, f.clock.Now().Add(-30*time.Second))
	if w := f.login(adminEmail, adminPassword, prev, ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("older code: status = %d, want 401", w.Code)
	}
	f.clock.Advance(30 * time.Second)
	if w := f.login(adminEmail, adminPassword, f.code(), ""); w.Code != http.StatusOK {
		t.Fatalf("next window: %d", w.Code)
	}
}

func TestAuth_TooManyAttemptsByEmail(t *testing.T) {
	f := newAuthFixture(t)
	for i := range 3 {
		if w := f.login(adminEmail, "wrong password!!", f.code(), ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	// 上限に達したら、正しい入力でも 429
	w := f.login(adminEmail, adminPassword, f.code(), "")
	if w.Code != http.StatusTooManyRequests || errorOf(t, w).Error.Code != apierror.CodeTooManyRequests {
		t.Fatalf("after limit: %d %s", w.Code, w.Body.String())
	}
	// 期間を過ぎれば再びログインできる
	if _, err := f.db.App.Exec(context.Background(), `UPDATE app.login_attempts SET attempted_at = now() - interval '11 minutes'`); err != nil {
		t.Fatal(err)
	}
	if w := f.login(adminEmail, adminPassword, f.code(), ""); w.Code != http.StatusOK {
		t.Fatalf("after window: %d %s", w.Code, w.Body.String())
	}
}

// 認証コードだけを間違えた場合も、失敗として数える（パスワードは正しい）
func TestAuth_TooManyAttemptsWithWrongCodeOnly(t *testing.T) {
	f := newAuthFixture(t)
	for i := range 3 {
		if w := f.login(adminEmail, adminPassword, f.wrongCode(t), ""); w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: %d", i, w.Code)
		}
	}
	if w := f.login(adminEmail, adminPassword, f.code(), ""); w.Code != http.StatusTooManyRequests {
		t.Fatalf("after limit: %d %s", w.Code, w.Body.String())
	}
}

// wrongCode は、今の時間枠の前後どれとも一致しない 6 桁のコードを返す
func (f *authFixture) wrongCode(t *testing.T) string {
	t.Helper()
	valid := map[string]bool{}
	for _, d := range []time.Duration{-30 * time.Second, 0, 30 * time.Second} {
		c, err := auth.GenerateTOTPCode(f.secret, f.clock.Now().Add(d))
		if err != nil {
			t.Fatal(err)
		}
		valid[c] = true
	}
	for _, c := range []string{"000000", "111111", "222222", "333333"} {
		if !valid[c] {
			return c
		}
	}
	t.Fatal("no wrong code")
	return ""
}

func TestAuth_TooManyAttemptsByIP(t *testing.T) {
	f := newAuthFixture(t)
	for i := range 5 {
		email := strings.Replace(adminEmail, "admin", "user"+string(rune('a'+i)), 1)
		f.login(email, "wrong password!!", f.code(), "198.51.100.7")
	}
	if w := f.login(adminEmail, adminPassword, f.code(), "198.51.100.7"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("same IP after limit: %d", w.Code)
	}
	if w := f.login(adminEmail, adminPassword, f.code(), "198.51.100.8"); w.Code != http.StatusOK {
		t.Fatalf("other IP: %d %s", w.Code, w.Body.String())
	}
}

func TestAuth_Turnstile(t *testing.T) {
	f := newAuthFixture(t)
	w := f.do(http.MethodPost, "/api/v1/admin/auth/login", map[string]string{
		"email": adminEmail, "password": adminPassword, "totp_code": f.code(), "turnstile_token": "bad",
	}, "", "")
	if w.Code != http.StatusBadRequest || errorOf(t, w).Error.Code != apierror.CodeValidation {
		t.Fatalf("turnstile failure: %d %s", w.Code, w.Body.String())
	}
}

func TestAuth_LoginValidation(t *testing.T) {
	f := newAuthFixture(t)
	for _, body := range []map[string]string{
		{"email": adminEmail, "password": adminPassword, "totp_code": "12345", "turnstile_token": "ok"},
		{"email": "", "password": adminPassword, "totp_code": "123456", "turnstile_token": "ok"},
		{"email": adminEmail, "password": "", "totp_code": "123456", "turnstile_token": "ok"},
		{"email": adminEmail, "password": adminPassword, "totp_code": "123456"},
	} {
		if w := f.do(http.MethodPost, "/api/v1/admin/auth/login", body, "", ""); w.Code != http.StatusBadRequest {
			t.Errorf("%v: status = %d", body, w.Code)
		}
	}
}

func TestAuth_SessionExpiry(t *testing.T) {
	f := newAuthFixture(t)
	ctx := context.Background()
	me := func(token string) int { return f.do(http.MethodGet, "/api/v1/admin/auth/me", nil, token, "").Code }

	// 無操作の期限切れ
	idle := f.loginOK()
	if _, err := f.db.App.Exec(ctx, `UPDATE app.admin_sessions SET last_used_at = now() - interval '25 hours' WHERE token_hash = $1`,
		auth.HashSessionToken(idle)); err != nil {
		t.Fatal(err)
	}
	if code := me(idle); code != http.StatusUnauthorized {
		t.Errorf("idle expired: %d", code)
	}

	// 絶対期限切れ（使い続けていても）
	abs := f.loginOK()
	if _, err := f.db.App.Exec(ctx, `UPDATE app.admin_sessions SET expires_at = now() - interval '1 second' WHERE token_hash = $1`,
		auth.HashSessionToken(abs)); err != nil {
		t.Fatal(err)
	}
	if code := me(abs); code != http.StatusUnauthorized {
		t.Errorf("absolute expired: %d", code)
	}

	// 形式が違う・存在しないトークン・Bearer なし
	for _, token := range []string{"x", strings.Repeat("A", 43), "Basic abc"} {
		if code := me(token); code != http.StatusUnauthorized {
			t.Errorf("token %q: %d", token, code)
		}
	}
	if w := f.do(http.MethodGet, "/api/v1/admin/auth/me", nil, "", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("no token: %d", w.Code)
	}
}

// 使うたびに無操作の期限が延びる（最終利用日時が更新される）。
func TestAuth_SessionTouch(t *testing.T) {
	f := newAuthFixture(t)
	ctx := context.Background()
	token := f.loginOK()
	if _, err := f.db.App.Exec(ctx, `UPDATE app.admin_sessions SET last_used_at = now() - interval '23 hours'`); err != nil {
		t.Fatal(err)
	}
	if w := f.do(http.MethodGet, "/api/v1/admin/auth/me", nil, token, ""); w.Code != http.StatusOK {
		t.Fatalf("me: %d", w.Code)
	}
	var age time.Duration
	if err := f.db.App.QueryRow(ctx, `SELECT now() - last_used_at FROM app.admin_sessions`).Scan(&age); err != nil {
		t.Fatal(err)
	}
	if age > time.Minute {
		t.Errorf("last_used_at was not updated (age %v)", age)
	}
}
