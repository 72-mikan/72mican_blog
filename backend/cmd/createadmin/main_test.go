package main

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
	"github.com/72-mikan/72mican_blog/backend/internal/testutil"
)

var secretInOutput = regexp.MustCompile(`手入力してください: ([A-Z2-7]+)`)

// fakePrompter は決まったパスワードを返し、認証コードは画面に表示された秘密の値から作る（認証アプリの代わり）。
type fakePrompter struct {
	out       *bytes.Buffer
	passwords []string
	wrongCode bool
}

func (p *fakePrompter) Secret(string) (string, error) {
	if len(p.passwords) == 0 {
		return "", errors.New("no more passwords")
	}
	pw := p.passwords[0]
	p.passwords = p.passwords[1:]
	return pw, nil
}

func (p *fakePrompter) Line(string) (string, error) {
	if !secretInOutput.MatchString(p.out.String()) {
		return "", errors.New("secret not shown")
	}
	code, err := auth.GenerateTOTPCode(lastShownSecret(p.out), time.Now())
	if p.wrongCode {
		if code[0] == '0' {
			code = "1" + code[1:]
		} else {
			code = "0" + code[1:]
		}
	}
	return code, err
}

func lastShownSecret(out *bytes.Buffer) string {
	all := secretInOutput.FindAllStringSubmatch(out.String(), -1)
	return all[len(all)-1][1]
}

const testKey = "abababababababababababababababababababababababababababababababab"

func newSetup(t *testing.T) (*service.AdminSetup, *testutil.TestDB, *auth.SecretBox) {
	t.Helper()
	db := testutil.NewDB(t)
	box, err := auth.NewSecretBox(testKey)
	if err != nil {
		t.Fatal(err)
	}
	return service.NewAdminSetup(repository.NewAdminRepository(db.App), box,
		auth.Argon2Params{MemoryKiB: 8 * 1024, Time: 1, Threads: 1}, time.Now), db, box
}

func TestCreateAdmin(t *testing.T) {
	ctx := context.Background()
	setup, db, box := newSetup(t)
	out := &bytes.Buffer{}
	p := &fakePrompter{out: out, passwords: []string{"a long enough password", "a long enough password"}}

	if err := createAdmin(ctx, setup, p, out, "Admin@Example.com", "mican"); err != nil {
		t.Fatalf("createAdmin: %v\n%s", err, out)
	}
	shown := lastShownSecret(out)

	var email, hash, stored string
	var lastStep *int64
	if err := db.App.QueryRow(ctx, `SELECT email, password_hash, totp_secret, totp_last_step FROM app.admin_users`).
		Scan(&email, &hash, &stored, &lastStep); err != nil {
		t.Fatal(err)
	}
	if email != "admin@example.com" {
		t.Errorf("email = %q, want lower case", email)
	}
	if ok, _ := auth.VerifyPassword("a long enough password", hash); !ok || strings.Contains(hash, "long enough") {
		t.Errorf("password hash is wrong: %s", hash)
	}
	if stored == shown || strings.Contains(stored, shown) {
		t.Fatal("totp_secret must not be stored in plain text")
	}
	if plain, err := box.Decrypt(stored); err != nil || plain != shown {
		t.Errorf("decrypt totp_secret = %q, %v", plain, err)
	}
	if lastStep == nil {
		t.Error("totp_last_step must be set so the setup code cannot be reused")
	}

	// 2 人目は作れない
	p2 := &fakePrompter{out: out, passwords: []string{"another long password", "another long password"}}
	if err := createAdmin(ctx, setup, p2, out, "other@example.com", "x"); !errors.Is(err, service.ErrAdminExists) {
		t.Errorf("second admin: err = %v, want ErrAdminExists", err)
	}
}

func TestCreateAdmin_Rejects(t *testing.T) {
	ctx := context.Background()
	setup, db, _ := newSetup(t)
	tests := []struct {
		name  string
		email string
		p     *fakePrompter
	}{
		{"短いパスワード", "admin@example.com", &fakePrompter{passwords: []string{"short", "short"}}},
		{"確認が一致しない", "admin@example.com", &fakePrompter{passwords: []string{"a long enough password", "a long enough passw0rd"}}},
		{"誤った認証コード", "admin@example.com", &fakePrompter{passwords: []string{"a long enough password", "a long enough password"}, wrongCode: true}},
		{"メールアドレスの形式", "not-an-email", &fakePrompter{passwords: []string{"a long enough password", "a long enough password"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &bytes.Buffer{}
			tt.p.out = out
			if err := createAdmin(ctx, setup, tt.p, out, tt.email, "mican"); err == nil {
				t.Fatal("expected error")
			}
		})
	}
	var n int
	if err := db.App.QueryRow(ctx, `SELECT count(*) FROM app.admin_users`).Scan(&n); err != nil || n != 0 {
		t.Errorf("no admin must be created: n=%d err=%v", n, err)
	}
}

func TestResetTOTP(t *testing.T) {
	ctx := context.Background()
	setup, db, box := newSetup(t)
	out := &bytes.Buffer{}
	if err := createAdmin(ctx, setup, &fakePrompter{out: out, passwords: []string{"a long enough password", "a long enough password"}},
		out, "admin@example.com", "mican"); err != nil {
		t.Fatal(err)
	}
	oldSecret := lastShownSecret(out)
	// ログイン中のセッションを 2 つ作っておく
	for i := range 2 {
		if _, err := db.App.Exec(ctx, `INSERT INTO app.admin_sessions (admin_user_id, token_hash, expires_at)
			SELECT id, repeat($1, 64), now() + interval '1 day' FROM app.admin_users`, string(rune('a'+i))); err != nil {
			t.Fatal(err)
		}
	}

	// 誤ったコードでは何も変わらない
	if err := resetTOTP(ctx, setup, &fakePrompter{out: out, wrongCode: true}, out, "admin@example.com"); !errors.Is(err, service.ErrInvalidTOTPCode) {
		t.Fatalf("wrong code: err = %v", err)
	}

	if err := resetTOTP(ctx, setup, &fakePrompter{out: out}, out, "admin@example.com"); err != nil {
		t.Fatalf("reset: %v", err)
	}
	newSecret := lastShownSecret(out)
	if newSecret == oldSecret {
		t.Fatal("a new secret must be generated")
	}
	var stored string
	var sessions int
	if err := db.App.QueryRow(ctx, `SELECT totp_secret, (SELECT count(*) FROM app.admin_sessions) FROM app.admin_users`).
		Scan(&stored, &sessions); err != nil {
		t.Fatal(err)
	}
	if plain, _ := box.Decrypt(stored); plain != newSecret {
		t.Error("totp_secret was not replaced")
	}
	if sessions != 0 {
		t.Errorf("all sessions must be deleted, %d left", sessions)
	}
	if !strings.Contains(out.String(), "セッション 2 件を削除") {
		t.Errorf("output = %s", out)
	}

	if err := resetTOTP(ctx, setup, &fakePrompter{out: out}, out, "nobody@example.com"); !errors.Is(err, service.ErrAdminNotFound) {
		t.Errorf("unknown admin: err = %v", err)
	}
}
