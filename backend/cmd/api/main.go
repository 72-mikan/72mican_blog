// Command api はブログの API サーバー（Cloud Run で動かす）。
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/handler"
	"github.com/72-mikan/72mican_blog/backend/internal/markdown"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
	"github.com/72-mikan/72mican_blog/backend/internal/turnstile"
)

// main はログを用意して run を呼ぶ。os.Exit を呼ぶと defer が動かないので、
// 処理は run に分け、run の後片付けが終わってから終了する。
func main() {
	// 設定の読み込みの失敗もログに出すので、config.Load より先に作る
	logger := slog.New(newLogHandler(os.Getenv("LOG_FORMAT"), os.Getenv("APP_ENV")))
	// logger を渡していない所（slog.Info やライブラリの log）のログも、同じ形で出るようにする
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("server stopped with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

// newLogHandler はログの形を決める。本番は Cloud Logging で項目ごとに検索できるように JSON、
// それ以外は読みやすいように slog の初期状態の形（日時 レベル メッセージ 項目=値）で出す。
// format（LOG_FORMAT）が json なら、本番以外でも JSON にする。
func newLogHandler(format, appEnv string) slog.Handler {
	if appEnv == string(config.EnvProduction) || format == "json" {
		return slog.NewJSONHandler(os.Stdout, nil)
	}
	return slog.Default().Handler()
}

// run は部品を組み立ててサーバーを起動し、終了の合図（SIGTERM など）が来るまで待つ。
// 部品は repository（DB）→ service（業務の処理）→ handler（HTTP）の順に作って渡す。
func run(logger *slog.Logger) error {
	// 環境変数から設定を読む。足りない・おかしい値があれば起動しない
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// DB の接続プール。ここではまだ接続せず、最初のクエリで接続する
	pool, err := repository.NewPool(context.Background(), cfg.DatabaseURL, repository.PoolConfig{
		MaxConns: cfg.DBMaxConns, MaxConnIdleTime: cfg.DBMaxConnIdleTime,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	// 公開側（記事・タグの表示）
	publicSvc := service.NewPublicService(
		repository.NewPostRepository(pool), repository.NewTagRepository(pool), cfg.MediaPublicBaseURL)

	// 管理者のログイン。box は DB に保存する TOTP の秘密の値を暗号化・復号する
	box, err := auth.NewSecretBox(cfg.TOTPEncryptionKey)
	if err != nil {
		return err
	}
	authSvc, err := service.NewAuthService(repository.NewAuthRepository(pool), turnstile.New(cfg.TurnstileSecretKey), box,
		auth.Argon2Params{MemoryKiB: cfg.Argon2MemoryKiB, Time: cfg.Argon2Time, Threads: cfg.Argon2Threads},
		service.LoginLimits{Window: cfg.LoginFailWindow, MaxFailsByEmail: cfg.LoginMaxFailsPerEmail, MaxFailsByIP: cfg.LoginMaxFailsPerIP},
		service.SessionTTL{Absolute: cfg.SessionAbsoluteTTL, Idle: cfg.SessionIdleTTL}, time.Now)
	if err != nil {
		return err
	}

	// 管理側の記事（作成・更新・公開）。本文の Markdown は HTML に変換する
	postSvc, err := service.NewAdminPostService(repository.NewAdminPostRepository(pool),
		markdown.New(markdown.Options{SponsoredDomains: cfg.SponsoredDomains}), cfg.ScheduledPublishTime, time.Now)
	if err != nil {
		return err
	}

	// ルーターに渡す部品をまとめる。URL との対応は handler.NewRouter にある
	deps := handler.Deps{
		Posts:        handler.NewAdminPostHandler(postSvc, publicSvc.MediaURL),
		Tags:         handler.NewAdminTagHandler(service.NewAdminTagService(repository.NewTagRepository(pool))),
		Public:       handler.NewPublicHandler(publicSvc),
		Auth:         handler.NewAuthHandler(authSvc),
		Authenticate: handler.AuthenticatorFrom(authSvc),
		PingDB:       func(ctx context.Context) error { return repository.Ping(ctx, pool) },
	}

	// 時間の上限を決め、遅い通信や止まった通信に接続を使われ続けないようにする
	srv := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           handler.NewRouter(cfg, logger, deps),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 終了の合図（Ctrl+C の Interrupt、Cloud Run や Docker の SIGTERM）が来ると、ctx が終わる
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe は終わるまで戻らないので、別の goroutine で動かし、結果を errCh で受け取る。
	// 容量を 1 にして、受け取る側がいなくても goroutine が止まったままにならないようにする
	errCh := make(chan error, 1)
	go func() {
		logger.Info("server started", slog.String("port", cfg.Port), slog.String("env", string(cfg.AppEnv)))
		errCh <- srv.ListenAndServe()
	}()

	// サーバーが止まる（ポートが使用中など）か、終了の合図が来るか、先に起きたほうへ進む
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	// Cloud Run は SIGTERM の後 10 秒で止めるので、それより短く待つ。
	// Shutdown は新しいリクエストの受付をやめ、処理中のものが終わるのを待つ
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	logger.Info("shutting down")
	return srv.Shutdown(shutdownCtx)
}
