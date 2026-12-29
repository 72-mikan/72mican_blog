// Package testutil はテスト用の道具。
package testutil

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	migratepgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/72-mikan/72mican_blog/backend/migrations"
)

// テスト用 DB の接続先（docker/compose.yaml の api で設定。設計/02 §6.1）。
//   - TEST_DATABASE_URL:     テスト用の DB を作る・消す・マイグレーションするためのロール（所有者）
//   - TEST_APP_DATABASE_URL: アプリと同じ blog_api ロール（DML のみ）
const (
	envAdminURL = "TEST_DATABASE_URL"
	envAppURL   = "TEST_APP_DATABASE_URL"
)

// TestDB はテストごとに作る使い捨てのデータベース。
type TestDB struct {
	Name     string
	OwnerURL string
	AppURL   string
	// App は blog_api ロールで接続したプール（アプリの実行時と同じ権限）。
	App *pgxpool.Pool
}

// NewDB は空のデータベースを作り、マイグレーションを最新まで適用して返す。
// テストが終わるとデータベースを消す。TEST_DATABASE_URL がなければテストを飛ばす。
func NewDB(t *testing.T) *TestDB {
	t.Helper()
	db := NewEmptyDB(t)
	if err := MigrateUp(db.OwnerURL); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	return db
}

// NewEmptyDB はマイグレーションを適用していない空のデータベースを作る。
func NewEmptyDB(t *testing.T) *TestDB {
	t.Helper()
	adminURL, appURL := os.Getenv(envAdminURL), os.Getenv(envAppURL)
	if adminURL == "" || appURL == "" {
		t.Skipf("%s / %s が設定されていないので DB のテストを飛ばします（scripts/check.sh で実行してください）", envAdminURL, envAppURL)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	name := "test_" + randomHex(8)
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect admin: %v", err)
	}
	defer func() { _ = admin.Close(context.Background()) }()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("create database: %v", err)
	}

	db := &TestDB{Name: name, OwnerURL: withDatabase(t, adminURL, name), AppURL: withDatabase(t, appURL, name)}
	t.Cleanup(func() {
		if db.App != nil {
			db.App.Close()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		conn, err := pgx.Connect(ctx, adminURL)
		if err != nil {
			t.Errorf("cleanup connect: %v", err)
			return
		}
		defer func() { _ = conn.Close(context.Background()) }()
		if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
			t.Errorf("drop database: %v", err)
		}
	})

	pool, err := pgxpool.New(ctx, db.AppURL)
	if err != nil {
		t.Fatalf("connect app: %v", err)
	}
	db.App = pool
	return db
}

// MigrateUp はマイグレーションを最新まで適用する。
func MigrateUp(ownerURL string) error {
	return withMigrate(ownerURL, func(m *migrate.Migrate) error {
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return nil
	})
}

// MigrateDown はマイグレーションをすべて取り消す。
func MigrateDown(ownerURL string) error {
	return withMigrate(ownerURL, func(m *migrate.Migrate) error {
		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			return err
		}
		return nil
	})
}

func withMigrate(ownerURL string, fn func(*migrate.Migrate) error) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("source: %w", err)
	}
	cfg, err := pgx.ParseConfig(ownerURL)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	sqlDB := stdlib.OpenDB(*cfg)
	defer func() { _ = sqlDB.Close() }()
	driver, err := migratepgx.WithInstance(sqlDB, &migratepgx.Config{})
	if err != nil {
		return fmt.Errorf("driver: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "pgx5", driver)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return fn(m)
}

func withDatabase(t *testing.T, raw, name string) string {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse database url: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
