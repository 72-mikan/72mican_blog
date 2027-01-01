// Package repository は DB へのアクセス（SQL）だけを扱う（設計/07 §2）。
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound は対象の行がないことを表す。
var ErrNotFound = errors.New("not found")

// PoolConfig は接続プールの設定。
type PoolConfig struct {
	MaxConns        int32
	MaxConnIdleTime time.Duration
}

// NewPool は接続プールを作る。DB を不要に起こさないよう、最小接続数は 0 にし、
// 起動時に接続を確かめない（設計/08 §3.4、設計/02 §5）。最初のクエリで接続する。
func NewPool(ctx context.Context, url string, pc PoolConfig) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.MinConns = 0
	cfg.MaxConns = pc.MaxConns
	// 使われていない接続は早めに閉じる（開いたままだと DB が休止できない）
	cfg.MaxConnIdleTime = pc.MaxConnIdleTime
	cfg.HealthCheckPeriod = pc.MaxConnIdleTime
	return pgxpool.NewWithConfig(ctx, cfg)
}

// Querier は pgxpool.Pool と pgx.Tx の共通部分。
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Ping は DB に SELECT 1 を流す（/api/v1/healthz/db。手動の確認用）。
func Ping(ctx context.Context, q Querier) error {
	var one int
	return q.QueryRow(ctx, "SELECT 1").Scan(&one)
}

// visibleCondition は「公開側に表示してよい記事」の条件（設計/01 §3.3）。
// 予約中（scheduled）でも公開日時を過ぎていれば表示する（ジョブの実行前でも表示が遅れないように）。
const visibleCondition = `p.status IN ('published','scheduled') AND p.published_at <= now()`
