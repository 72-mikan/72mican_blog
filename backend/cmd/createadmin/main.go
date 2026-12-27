// Command createadmin は管理者を作る（パスワード + TOTP）。サインアップの API の代わり。
//
//	管理者を作る:        go run ./cmd/createadmin -email admin@example.com -name mican
//	TOTP を作り直す:     go run ./cmd/createadmin -reset-totp -email admin@example.com
//
// ローカルでは api コンテナの中で実行する: docker compose run --rm api go run ./cmd/createadmin ...
// パスワードは画面に表示せずに入力する。TOTP は QR コードを認証アプリで読み取り、
// 表示されたコードを入力して正しいことを確かめてから保存する。
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/mdp/qrterminal/v3"
	"golang.org/x/term"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

// cliConfig は createadmin が使う環境変数。
type cliConfig struct {
	DatabaseURL       string `env:"DATABASE_URL,required"`
	TOTPEncryptionKey string `env:"TOTP_ENCRYPTION_KEY,required"`
	// argon2id のパラメータ。本番の値は環境変数で渡す（既定は OWASP の推奨の最小値）
	Argon2MemoryKiB uint32 `env:"ARGON2_MEMORY_KIB" envDefault:"19456"`
	Argon2Time      uint32 `env:"ARGON2_TIME" envDefault:"2"`
	Argon2Threads   uint8  `env:"ARGON2_THREADS" envDefault:"1"`
}

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}

// prompter は入力を受け取る（テストでは差し替える）。
type prompter interface {
	Line(label string) (string, error)
	Secret(label string) (string, error)
}

func run(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("createadmin", flag.ContinueOnError)
	fs.SetOutput(out)
	email := fs.String("email", "", "管理者のメールアドレス（必須）")
	name := fs.String("name", "", "表示名（作成時に必須）")
	reset := fs.Bool("reset-totp", false, "TOTP を作り直す（全セッションを削除する）")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *email == "" || (!*reset && *name == "") {
		fs.Usage()
		return errors.New("-email と -name を指定してください（-reset-totp のときは -email だけ）")
	}

	var cfg cliConfig
	if err := env.Parse(&cfg); err != nil {
		return err
	}
	box, err := auth.NewSecretBox(cfg.TOTPEncryptionKey)
	if err != nil {
		return err
	}
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL, repository.PoolConfig{MaxConns: 1, MaxConnIdleTime: time.Minute})
	if err != nil {
		return err
	}
	defer pool.Close()

	setup := service.NewAdminSetup(repository.NewAdminRepository(pool), box,
		auth.Argon2Params{MemoryKiB: cfg.Argon2MemoryKiB, Time: cfg.Argon2Time, Threads: cfg.Argon2Threads}, time.Now)
	p := newTermPrompter(in, out)
	if *reset {
		return resetTOTP(ctx, setup, p, out, *email)
	}
	return createAdmin(ctx, setup, p, out, *email, *name)
}

func createAdmin(ctx context.Context, setup *service.AdminSetup, p prompter, out io.Writer, email, name string) error {
	e, err := service.NormalizeEmail(email)
	if err != nil {
		return err
	}
	if err := setup.CheckCanCreate(ctx); err != nil {
		return err
	}

	password, err := p.Secret("パスワード: ")
	if err != nil {
		return err
	}
	if err := service.ValidatePassword(password); err != nil {
		return err
	}
	confirm, err := p.Secret("パスワード（確認）: ")
	if err != nil {
		return err
	}
	if password != confirm {
		return errors.New("パスワードが一致しません")
	}

	key, err := setup.NewTOTP(e)
	if err != nil {
		return err
	}
	code, err := askTOTPCode(p, out, key)
	if err != nil {
		return err
	}
	if _, err := setup.Create(ctx, service.CreateAdminInput{
		Email: e, DisplayName: name, Password: password, TOTP: key, Code: code,
	}); err != nil {
		return err
	}
	fmt.Fprintf(out, "管理者 %s を作成しました。\n", e)
	return nil
}

func resetTOTP(ctx context.Context, setup *service.AdminSetup, p prompter, out io.Writer, email string) error {
	e, err := service.NormalizeEmail(email)
	if err != nil {
		return err
	}
	key, err := setup.NewTOTP(e)
	if err != nil {
		return err
	}
	code, err := askTOTPCode(p, out, key)
	if err != nil {
		return err
	}
	n, err := setup.ResetTOTP(ctx, e, key, code)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "TOTP を作り直しました。ログイン中のセッション %d 件を削除しました。\n", n)
	return nil
}

func askTOTPCode(p prompter, out io.Writer, key *auth.TOTPKey) (string, error) {
	fmt.Fprintln(out, "\n認証アプリ（Google Authenticator など）で次の QR コードを読み取ってください。")
	qrterminal.GenerateWithConfig(key.URL, qrterminal.Config{
		Level: qrterminal.L, Writer: out, HalfBlocks: true,
		BlackChar: qrterminal.BLACK_BLACK, WhiteChar: qrterminal.WHITE_WHITE,
		BlackWhiteChar: qrterminal.BLACK_WHITE, WhiteBlackChar: qrterminal.WHITE_BLACK, QuietZone: 1,
	})
	fmt.Fprintf(out, "読み取れない場合は、次の文字列を手入力してください: %s\n", key.Secret)
	fmt.Fprintln(out, "（認証アプリのバックアップを有効にするか、2 台で読み取っておくと、なくしたときに困りません）")
	return p.Line("認証アプリに表示された 6 桁のコード: ")
}

// termPrompter はターミナルから入力を受け取る。パスワードは画面に表示しない。
type termPrompter struct {
	in  io.Reader
	r   *bufio.Reader
	out io.Writer
}

func newTermPrompter(in io.Reader, out io.Writer) *termPrompter {
	return &termPrompter{in: in, r: bufio.NewReader(in), out: out}
}

func (p *termPrompter) Line(label string) (string, error) {
	fmt.Fprint(p.out, label)
	s, err := p.r.ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || s == "") {
		return "", err
	}
	return strings.TrimRight(s, "\r\n"), nil
}

func (p *termPrompter) Secret(label string) (string, error) {
	if f, ok := p.in.(*os.File); ok && term.IsTerminal(int(f.Fd())) { //nolint:gosec // ファイル記述子は小さな値
		fmt.Fprint(p.out, label)
		b, err := term.ReadPassword(int(f.Fd())) //nolint:gosec // 同上
		fmt.Fprintln(p.out)
		return string(b), err
	}
	return p.Line(label)
}
