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

	if c.DBMaxConns < 1 || c.DBMaxConnIdleTime <= 0 {
		errs = append(errs, errors.New("DB_MAX_CONNS and DB_MAX_CONN_IDLE_TIME must be positive"))
	}

	if _, err := time.Parse("15:04", c.ScheduledPublishTime); err != nil {
		errs = append(errs, errors.New("SCHEDULED_PUBLISH_TIME must be HH:MM"))
	}

	return errors.Join(errs...)
}
