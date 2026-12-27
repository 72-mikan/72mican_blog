package config

import (
	"strings"
	"testing"
	"time"
)

const (
	secretA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	secretB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":              "postgres://user:pass@localhost:5432/blog?sslmode=disable",
		"API_HMAC_SECRETS":          secretA,
		"TOTP_ENCRYPTION_KEY":       secretB,
		"TURNSTILE_SECRET_KEY":      "1x0000000000000000000000000000000AA",
		"LOGIN_FAIL_WINDOW":         "10m",
		"LOGIN_MAX_FAILS_PER_EMAIL": "3",
		"LOGIN_MAX_FAILS_PER_IP":    "10",
	}
}

func TestLoadFrom_Defaults(t *testing.T) {
	c, err := LoadFrom(validEnv())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Port != "8080" {
		t.Errorf("Port = %q, want 8080", c.Port)
	}
	if c.AppEnv != EnvDevelopment || c.IsProduction() {
		t.Errorf("AppEnv = %q, want development", c.AppEnv)
	}
	if c.SessionAbsoluteTTL != 168*time.Hour || c.SessionIdleTTL != 24*time.Hour {
		t.Errorf("session TTL = %v / %v", c.SessionAbsoluteTTL, c.SessionIdleTTL)
	}
	if c.ScheduledPublishTime != "07:00" {
		t.Errorf("ScheduledPublishTime = %q", c.ScheduledPublishTime)
	}
	if len(c.HMACSecrets) != 1 || c.HMACSecrets[0] != secretA {
		t.Errorf("HMACSecrets = %v", c.HMACSecrets)
	}
}

func TestLoadFrom_TwoSecretsForRotation(t *testing.T) {
	e := validEnv()
	e["API_HMAC_SECRETS"] = secretA + ", " + secretB
	e["APP_ENV"] = "production"
	e["TURNSTILE_SECRET_KEY"] = "real-secret-from-cloudflare"
	c, err := LoadFrom(e)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(c.HMACSecrets) != 2 || c.HMACSecrets[1] != secretB {
		t.Errorf("HMACSecrets = %v", c.HMACSecrets)
	}
	if !c.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}
}

func TestLoadFrom_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(map[string]string)
		wantMsg string
	}{
		{"DATABASE_URL がない", func(e map[string]string) { delete(e, "DATABASE_URL") }, "DATABASE_URL"},
		{"API_HMAC_SECRETS がない", func(e map[string]string) { delete(e, "API_HMAC_SECRETS") }, "API_HMAC_SECRETS"},
		{"シークレットが短い", func(e map[string]string) { e["API_HMAC_SECRETS"] = "abcd" }, "64 hex"},
		{"シークレットが hex でない", func(e map[string]string) { e["API_HMAC_SECRETS"] = strings.Repeat("z", 64) }, "64 hex"},
		{"シークレットが 3 つ", func(e map[string]string) {
			e["API_HMAC_SECRETS"] = secretA + "," + secretB + "," + secretA
		}, "at most 2"},
		{"APP_ENV が不正", func(e map[string]string) { e["APP_ENV"] = "staging" }, "APP_ENV"},
		{"無操作期限が絶対期限より長い", func(e map[string]string) {
			e["SESSION_IDLE_TTL"] = "200h"
		}, "SESSION_IDLE_TTL"},
		{"TOTP の鍵がない", func(e map[string]string) { delete(e, "TOTP_ENCRYPTION_KEY") }, "TOTP_ENCRYPTION_KEY"},
		{"TOTP の鍵が短い", func(e map[string]string) { e["TOTP_ENCRYPTION_KEY"] = "abcd" }, "TOTP_ENCRYPTION_KEY"},
		{"ログイン制限の値がない", func(e map[string]string) { delete(e, "LOGIN_MAX_FAILS_PER_IP") }, "LOGIN_MAX_FAILS_PER_IP"},
		{"ログイン制限の値が 0", func(e map[string]string) { e["LOGIN_MAX_FAILS_PER_EMAIL"] = "0" }, "LOGIN_MAX_FAILS_PER_EMAIL"},
		{"本番で Turnstile のテスト用キー", func(e map[string]string) { e["APP_ENV"] = "production" }, "TURNSTILE_SECRET_KEY"},
		{"公開時刻の形式が不正", func(e map[string]string) { e["SCHEDULED_PUBLISH_TIME"] = "7時" }, "SCHEDULED_PUBLISH_TIME"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := validEnv()
			tt.modify(e)
			_, err := LoadFrom(e)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error = %q, want to contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestLoadFrom_ErrorDoesNotLeakSecret(t *testing.T) {
	e := validEnv()
	e["API_HMAC_SECRETS"] = secretA + "zz" // 不正な値
	_, err := LoadFrom(e)
	if err == nil {
		t.Fatal("expected error")
	}
	if strings.Contains(err.Error(), secretA) {
		t.Error("error message must not contain the secret value")
	}
}
