// Package config は環境変数から設定を読み込む（設計/07 §4）。
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Env は実行環境。
type Env string

const (
	EnvDevelopment Env = "development"
	EnvProduction  Env = "production"
)

// Config はアプリケーションの設定。
type Config struct {
	Port   string `env:"PORT" envDefault:"8080"`
	AppEnv Env    `env:"APP_ENV" envDefault:"development"`

	DatabaseURL string `env:"DATABASE_URL,required"`
	// 接続プール: 最大数を小さく、使われていない接続は早めに閉じる（DB が休止できるように。設計/02 §5）
	DBMaxConns        int32         `env:"DB_MAX_CONNS" envDefault:"4"`
	DBMaxConnIdleTime time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"1m"`

	// MediaPublicBaseURL は画像の公開 URL の先頭（例: https://media.example.com）。Phase 2 で使う。空なら画像の URL を返さない
	MediaPublicBaseURL string `env:"MEDIA_PUBLIC_BASE_URL"`

	// HMACSecrets は「現行,旧」の順に並んだ HMAC のシークレット（ローテーション用に最大 2 つ）。
	HMACSecrets []string `env:"API_HMAC_SECRETS,required" envSeparator:","`

	SessionAbsoluteTTL time.Duration `env:"SESSION_ABSOLUTE_TTL" envDefault:"168h"`
	SessionIdleTTL     time.Duration `env:"SESSION_IDLE_TTL" envDefault:"24h"`

	// SponsoredDomains はアフィリエイト用のドメイン（カンマ区切り）。リンクに rel="sponsored" を付ける
	SponsoredDomains []string `env:"SPONSORED_DOMAINS" envSeparator:","`

	// TOTPEncryptionKey は TOTP の秘密の値を暗号化する鍵（64 桁 hex）。
	TOTPEncryptionKey string `env:"TOTP_ENCRYPTION_KEY,required"`

	// TurnstileSecretKey は Turnstile の検証用の秘密の値。
	TurnstileSecretKey string `env:"TURNSTILE_SECRET_KEY,required"`

	// ログイン試行の制限。攻撃の手がかりになる値なので、コードに書かず環境変数で渡す（既定値なし）。
	LoginFailWindow       time.Duration `env:"LOGIN_FAIL_WINDOW,required"`
	LoginMaxFailsPerEmail int           `env:"LOGIN_MAX_FAILS_PER_EMAIL,required"`
	LoginMaxFailsPerIP    int           `env:"LOGIN_MAX_FAILS_PER_IP,required"`

	// argon2id のパラメータ（ログイン時に「存在しない管理者」のダミーの検証に使う。createadmin と同じ値にする）
	Argon2MemoryKiB uint32 `env:"ARGON2_MEMORY_KIB" envDefault:"19456"`
	Argon2Time      uint32 `env:"ARGON2_TIME" envDefault:"2"`
	Argon2Threads   uint8  `env:"ARGON2_THREADS" envDefault:"1"`

	// ScheduledPublishTime は予約の公開時刻（JST、HH:MM）。
	ScheduledPublishTime string `env:"SCHEDULED_PUBLISH_TIME" envDefault:"07:00"`
}

// Load は環境変数から設定を読み込み、検証する。
func Load() (*Config, error) {
	return parse(env.Options{})
}

// LoadFrom は与えられた環境変数から設定を読み込む（テスト用）。
func LoadFrom(environ map[string]string) (*Config, error) {
	return parse(env.Options{Environment: environ})
}

func parse(opts env.Options) (*Config, error) {
	var c Config
	if err := env.ParseWithOptions(&c, opts); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &c, nil
}

// IsProduction は本番環境かどうかを返す。
func (c *Config) IsProduction() bool { return c.AppEnv == EnvProduction }

func (c *Config) validate() error {
	var errs []error

	switch c.AppEnv {
	case EnvDevelopment, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV must be %q or %q", EnvDevelopment, EnvProduction))
	}

	secrets := make([]string, 0, len(c.HMACSecrets))
	for _, s := range c.HMACSecrets {
		if s = strings.TrimSpace(s); s != "" {
			secrets = append(secrets, s)
		}
	}
	c.HMACSecrets = secrets
	switch {
	case len(secrets) == 0:
		errs = append(errs, errors.New("API_HMAC_SECRETS must not be empty"))
	case len(secrets) > 2:
		errs = append(errs, errors.New("API_HMAC_SECRETS accepts at most 2 secrets (current,previous)"))
	}
	for i, s := range secrets {
		if b, err := hex.DecodeString(s); err != nil || len(b) != 32 {
			errs = append(errs, fmt.Errorf("API_HMAC_SECRETS[%d] must be 64 hex characters", i))
		}
	}

	if c.SessionAbsoluteTTL <= 0 || c.SessionIdleTTL <= 0 {
		errs = append(errs, errors.New("SESSION_ABSOLUTE_TTL and SESSION_IDLE_TTL must be positive"))
	} else if c.SessionIdleTTL > c.SessionAbsoluteTTL {
		errs = append(errs, errors.New("SESSION_IDLE_TTL must not exceed SESSION_ABSOLUTE_TTL"))
	}

	if b, err := hex.DecodeString(c.TOTPEncryptionKey); err != nil || len(b) != 32 {
		errs = append(errs, errors.New("TOTP_ENCRYPTION_KEY must be 64 hex characters"))
	}
	if c.IsProduction() && isTurnstileTestSecret(c.TurnstileSecretKey) {
		errs = append(errs, errors.New("TURNSTILE_SECRET_KEY must not be a Cloudflare test key in production"))
	}
	if c.LoginFailWindow <= 0 || c.LoginMaxFailsPerEmail < 1 || c.LoginMaxFailsPerIP < 1 {
		errs = append(errs, errors.New("LOGIN_FAIL_WINDOW, LOGIN_MAX_FAILS_PER_EMAIL and LOGIN_MAX_FAILS_PER_IP must be positive"))
	}
	if c.Argon2MemoryKiB == 0 || c.Argon2Time == 0 || c.Argon2Threads == 0 {
		errs = append(errs, errors.New("ARGON2_* must be positive"))
	}

	if c.DBMaxConns < 1 || c.DBMaxConnIdleTime <= 0 {
		errs = append(errs, errors.New("DB_MAX_CONNS and DB_MAX_CONN_IDLE_TIME must be positive"))
	}

	if _, err := time.Parse("15:04", c.ScheduledPublishTime); err != nil {
		errs = append(errs, errors.New("SCHEDULED_PUBLISH_TIME must be HH:MM"))
	}

	return errors.Join(errs...)
}

// isTurnstileTestSecret は Cloudflare のテスト用の秘密の値かを返す（本番で使ってはいけない）。
// テスト用の値は 1x / 2x / 3x で始まり、0 が並ぶ形をしている。
func isTurnstileTestSecret(s string) bool {
	return len(s) == 35 && (strings.HasPrefix(s, "1x0000") || strings.HasPrefix(s, "2x0000") || strings.HasPrefix(s, "3x0000"))
}
