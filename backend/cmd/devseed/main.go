// devseed はローカル専用のコマンド。決まった管理者（E2E・画面の確認用）とサンプルの記事を作る。
// 管理者のパスワードと TOTP の秘密の値は環境変数で渡し、E2E はその秘密の値から認証コードを計算する（設計/09 §7）。
// 本番の設定（APP_ENV=production）や、ローカル以外の DB では動かない。本番のイメージには入れない。
//
//	docker compose exec api go run ./cmd/devseed [-posts]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/markdown"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

type seedConfig struct {
	AppEnv            string `env:"APP_ENV" envDefault:"development"`
	DatabaseURL       string `env:"DATABASE_URL,required"`
	TOTPEncryptionKey string `env:"TOTP_ENCRYPTION_KEY,required"`
	AdminEmail        string `env:"SEED_ADMIN_EMAIL" envDefault:"admin@example.com"`
	AdminPassword     string `env:"SEED_ADMIN_PASSWORD,required"`
	AdminTOTPSecret   string `env:"SEED_ADMIN_TOTP_SECRET,required"`
	Argon2MemoryKiB   uint32 `env:"ARGON2_MEMORY_KIB" envDefault:"19456"`
	Argon2Time        uint32 `env:"ARGON2_TIME" envDefault:"2"`
	Argon2Threads     uint8  `env:"ARGON2_THREADS" envDefault:"1"`
}

var base32Pattern = regexp.MustCompile(`^[A-Z2-7]{16,}$`)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "devseed:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, out io.Writer) error {
	fs := flag.NewFlagSet("devseed", flag.ContinueOnError)
	withPosts := fs.Bool("posts", false, "記事が 1 件もなければ、サンプルのタグと記事を作る")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := env.ParseAsWithOptions[seedConfig](env.Options{Environment: environ(getenv)})
	if err != nil {
		return err
	}
	if err := checkLocal(cfg); err != nil {
		return err
	}
	box, err := auth.NewSecretBox(cfg.TOTPEncryptionKey)
	if err != nil {
		return err
	}
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL, repository.PoolConfig{MaxConns: 2, MaxConnIdleTime: time.Minute})
	if err != nil {
		return err
	}
	defer pool.Close()

	adminID, err := upsertAdmin(ctx, pool, box, cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "管理者を用意しました: %s\n", cfg.AdminEmail)
	if *withPosts {
		n, err := seedPosts(ctx, pool, adminID)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "サンプルの記事を %d 件作りました\n", n)
	}
	return nil
}

// checkLocal は本番の設定・ローカル以外の DB を拒む。
func checkLocal(cfg seedConfig) error {
	if cfg.AppEnv == "production" {
		return errors.New("APP_ENV=production では使えません")
	}
	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil {
		return errors.New("DATABASE_URL が正しくありません")
	}
	switch u.Hostname() {
	case "db", "localhost", "127.0.0.1", "::1":
	default:
		return fmt.Errorf("ローカルの DB（db / localhost）にだけ使えます（指定: %s）", u.Hostname())
	}
	if _, err := service.NormalizeEmail(cfg.AdminEmail); err != nil {
		return err
	}
	if err := service.ValidatePassword(cfg.AdminPassword); err != nil {
		return err
	}
	if !base32Pattern.MatchString(cfg.AdminTOTPSecret) {
		return errors.New("SEED_ADMIN_TOTP_SECRET は Base32（A-Z と 2-7、16 文字以上）で指定してください")
	}
	return nil
}

// upsertAdmin は管理者を作るか、パスワードと TOTP の秘密の値を設定し直す（何度実行しても同じ状態になる）。
func upsertAdmin(ctx context.Context, pool *pgxpool.Pool, box *auth.SecretBox, cfg seedConfig) (string, error) {
	email, _ := service.NormalizeEmail(cfg.AdminEmail)
	hash, err := auth.HashPassword(cfg.AdminPassword, auth.Argon2Params{
		MemoryKiB: cfg.Argon2MemoryKiB, Time: cfg.Argon2Time, Threads: cfg.Argon2Threads,
	})
	if err != nil {
		return "", err
	}
	secret, err := box.Encrypt(cfg.AdminTOTPSecret)
	if err != nil {
		return "", err
	}
	var id string
	err = pool.QueryRow(ctx, `
		INSERT INTO app.admin_users (email, password_hash, display_name, totp_secret)
		VALUES ($1, $2, 'mican', $3)
		ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash,
		  totp_secret = EXCLUDED.totp_secret, totp_last_step = NULL
		RETURNING id`, email, hash, secret).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("upsert admin: %w", err)
	}
	// 試行の記録を消しておく（E2E を続けて動かしても、試行回数の制限にかからないように）
	if _, err := pool.Exec(ctx, `DELETE FROM app.login_attempts`); err != nil {
		return "", fmt.Errorf("clear login attempts: %w", err)
	}
	return id, nil
}

type samplePost struct {
	slug, title, body, status string
	daysAgo                   int
	promotion                 bool
	tags                      []string
}

var sampleTags = [][2]string{{"Go", "go"}, {"Next.js", "nextjs"}, {"日記", "diary"}}

var samplePosts = []samplePost{
	{"hello-world", "ブログを始めました", "# はじめに\n\nブログを始めました。開発で学んだことを書いていきます。\n\n## このブログの作り\n\n- Next.js（Cloudflare Workers）\n- Go（Cloud Run）\n- PostgreSQL（Neon）\n", "published", 30, false, []string{"diary"}},
	{"go-http-server", "Go で HTTP サーバーを書く", "## Gin の基本\n\n```go\nr := gin.New()\nr.GET(\"/healthz\", func(c *gin.Context) {\n\tc.JSON(200, gin.H{\"status\": \"ok\"})\n})\n```\n\n`gin.New()` は既定のミドルウェアを入れません。\n", "published", 20, false, []string{"go"}},
	{"nextjs-cache-tags", "Next.js のキャッシュタグ", "## updateTag と revalidateTag\n\nServer Action では `updateTag`、Route Handler では `revalidateTag` を使います。\n\n| 場所 | 関数 |\n|---|---|\n| Server Action | updateTag |\n| Route Handler | revalidateTag |\n", "published", 10, true, []string{"nextjs", "go"}},
	{"draft-post", "書きかけの記事", "まだ公開していません。", "draft", 0, false, nil},
}

// seedPosts は記事が 1 件もないときだけ、サンプルのタグと記事を作る。
func seedPosts(ctx context.Context, pool *pgxpool.Pool, adminID string) (int, error) {
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM app.posts`).Scan(&count); err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, nil
	}
	tagSvc := service.NewAdminTagService(repository.NewTagRepository(pool))
	tagIDs := map[string]string{}
	for _, t := range sampleTags {
		tag, err := tagSvc.Create(ctx, t[0], t[1])
		if errors.Is(err, service.ErrConflict) {
			var id string
			if err := pool.QueryRow(ctx, `SELECT id FROM app.tags WHERE slug = $1`, t[1]).Scan(&id); err != nil {
				return 0, err
			}
			tagIDs[t[1]] = id
			continue
		}
		if err != nil {
			return 0, err
		}
		tagIDs[t[1]] = tag.ID
	}
	postSvc, err := service.NewAdminPostService(repository.NewAdminPostRepository(pool), markdown.New(markdown.Options{}), "07:00", time.Now)
	if err != nil {
		return 0, err
	}
	for _, p := range samplePosts {
		var ids []string
		for _, slug := range p.tags {
			ids = append(ids, tagIDs[slug])
		}
		in := service.PostInput{Title: p.title, Slug: p.slug, BodyMarkdown: p.body, Status: p.status, HasPromotion: p.promotion, TagIDs: ids}
		if p.status == "published" {
			t := time.Now().AddDate(0, 0, -p.daysAgo)
			in.PublishedAt = &t
		}
		if _, err := postSvc.Create(ctx, adminID, in); err != nil {
			return 0, fmt.Errorf("create %s: %w", p.slug, err)
		}
	}
	return len(samplePosts), nil
}

func environ(getenv func(string) string) map[string]string {
	m := map[string]string{}
	for _, k := range []string{"APP_ENV", "DATABASE_URL", "TOTP_ENCRYPTION_KEY", "SEED_ADMIN_EMAIL", "SEED_ADMIN_PASSWORD",
		"SEED_ADMIN_TOTP_SECRET", "ARGON2_MEMORY_KIB", "ARGON2_TIME", "ARGON2_THREADS"} {
		if v := getenv(k); v != "" {
			m[k] = strings.TrimSpace(v)
		}
	}
	return m
}
