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

func main() {
	// 設定の読み込みの失敗もログに出すので、config.Load より先に作る
	logger := slog.New(newLogHandler(os.Getenv("LOG_FORMAT"), os.Getenv("APP_ENV")))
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

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	pool, err := repository.NewPool(context.Background(), cfg.DatabaseURL, repository.PoolConfig{
		MaxConns: cfg.DBMaxConns, MaxConnIdleTime: cfg.DBMaxConnIdleTime,
	})
	if err != nil {
		return err
	}
	defer pool.Close()

	publicSvc := service.NewPublicService(
		repository.NewPostRepository(pool), repository.NewTagRepository(pool), cfg.MediaPublicBaseURL)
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

	postSvc, err := service.NewAdminPostService(repository.NewAdminPostRepository(pool),
		markdown.New(markdown.Options{SponsoredDomains: cfg.SponsoredDomains}), cfg.ScheduledPublishTime, time.Now)
	if err != nil {
		return err
	}

	deps := handler.Deps{
		Posts:        handler.NewAdminPostHandler(postSvc, publicSvc.MediaURL),
		Tags:         handler.NewAdminTagHandler(service.NewAdminTagService(repository.NewTagRepository(pool))),
		Public:       handler.NewPublicHandler(publicSvc),
		Auth:         handler.NewAuthHandler(authSvc),
		Authenticate: handler.AuthenticatorFrom(authSvc),
		PingDB:       func(ctx context.Context) error { return repository.Ping(ctx, pool) },
	}

	srv := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           handler.NewRouter(cfg, logger, deps),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server started", slog.String("port", cfg.Port), slog.String("env", string(cfg.AppEnv)))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	// Cloud Run は SIGTERM の後 10 秒で止めるので、それより短く待つ
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	logger.Info("shutting down")
	return srv.Shutdown(shutdownCtx)
}
