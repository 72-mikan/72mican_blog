package main

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/testutil"
)

const (
	testKey    = "cdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcdcd"
	testSecret = "JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP"
)

func baseEnv(dbURL string) map[string]string {
	return map[string]string{
		"DATABASE_URL": dbURL, "TOTP_ENCRYPTION_KEY": testKey,
		"SEED_ADMIN_PASSWORD": "seed password 123", "SEED_ADMIN_TOTP_SECRET": testSecret,
		"ARGON2_MEMORY_KIB": "8192", "ARGON2_TIME": "1",
	}
}

func getenvOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestRun_RefusesNonLocal(t *testing.T) {
	cases := map[string]func(map[string]string){
		"本番の設定":      func(m map[string]string) { m["APP_ENV"] = "production" },
		"ローカル以外の DB": func(m map[string]string) { m["DATABASE_URL"] = "postgres://u:p@ep-xxx.neon.tech/blog" },
		"短いパスワード":    func(m map[string]string) { m["SEED_ADMIN_PASSWORD"] = "short" },
		"秘密の値の形式":    func(m map[string]string) { m["SEED_ADMIN_TOTP_SECRET"] = "not base32!" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := baseEnv("postgres://blog_api:x@db:5432/blog")
			mutate(m)
			if err := run(context.Background(), nil, getenvOf(m), io.Discard); err == nil {
				t.Fatal("must be refused")
			}
		})
	}
}

func TestRun_SeedsAdminAndPosts(t *testing.T) {
	db := testutil.NewDB(t)
	ctx := context.Background()
	env := getenvOf(baseEnv(db.AppURL))

	for range 2 { // 何度実行しても同じ状態になる
		if err := run(ctx, []string{"-posts"}, env, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	var admins, posts, published int
	_ = db.App.QueryRow(ctx, `SELECT count(*) FROM app.admin_users`).Scan(&admins)
	_ = db.App.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE status = 'published') FROM app.posts`).Scan(&posts, &published)
	if admins != 1 || posts != len(samplePosts) || published != 3 {
		t.Fatalf("admins=%d posts=%d published=%d", admins, posts, published)
	}

	// 保存したパスワードと秘密の値でログインできる
	var hash, enc string
	_ = db.App.QueryRow(ctx, `SELECT password_hash, totp_secret FROM app.admin_users`).Scan(&hash, &enc)
	if ok, _ := auth.VerifyPassword("seed password 123", hash); !ok {
		t.Error("password does not match")
	}
	box, _ := auth.NewSecretBox(testKey)
	if s, err := box.Decrypt(enc); err != nil || s != testSecret {
		t.Errorf("totp secret = %q, %v", s, err)
	}
	code, _ := auth.GenerateTOTPCode(testSecret, time.Now())
	if _, ok := auth.ValidateTOTP(testSecret, code, time.Now()); !ok {
		t.Error("code from the seeded secret must be valid")
	}
}
