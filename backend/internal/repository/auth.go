package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// AuthRepository はログインとセッションの SQL。
type AuthRepository struct{ pool *pgxpool.Pool }

// NewAuthRepository は AuthRepository を作る。
func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository { return &AuthRepository{pool: pool} }

// CountRecentFailures は window 以内のログイン失敗の回数を、メールアドレスと IP のそれぞれで返す。
// ip が空なら IP の回数は 0。
func (r *AuthRepository) CountRecentFailures(ctx context.Context, email, ip string, window time.Duration) (byEmail, byIP int, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT
		  count(*) FILTER (WHERE email = $1),
		  count(*) FILTER (WHERE $2 <> '' AND ip_address = NULLIF($2, '')::inet)
		FROM app.login_attempts
		WHERE succeeded = false AND attempted_at > now() - $3::interval
		  AND (email = $1 OR ($2 <> '' AND ip_address = NULLIF($2, '')::inet))`,
		email, ip, window).Scan(&byEmail, &byIP)
	if err != nil {
		return 0, 0, fmt.Errorf("count login failures: %w", err)
	}
	return byEmail, byIP, nil
}

// RecordAttempt はログインの試行を記録する。
func (r *AuthRepository) RecordAttempt(ctx context.Context, email, ip string, succeeded bool) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO app.login_attempts (email, ip_address, succeeded) VALUES ($1, NULLIF($2, '')::inet, $3)`,
		email, ip, succeeded)
	if err != nil {
		return fmt.Errorf("record login attempt: %w", err)
	}
	return nil
}

// FindAdminByEmail はメールアドレスで管理者を探す。いなければ ErrNotFound。
func (r *AuthRepository) FindAdminByEmail(ctx context.Context, email string) (*model.AdminCredential, error) {
	var a model.AdminCredential
	err := r.pool.QueryRow(ctx, `
		SELECT id, display_name, password_hash, totp_secret FROM app.admin_users WHERE email = $1`, email,
	).Scan(&a.ID, &a.DisplayName, &a.PasswordHash, &a.TOTPSecret)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find admin: %w", err)
	}
	return &a, nil
}

// UseTOTPStep は使った TOTP の時間枠を記録する。それ以前（同じ枠を含む）の枠が使われていれば false。
// 1 回の UPDATE の更新件数で判定するので、同じコードが同時に送られても 1 回しか通らない。
func (r *AuthRepository) UseTOTPStep(ctx context.Context, adminID string, step int64) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE app.admin_users SET totp_last_step = $2
		WHERE id = $1 AND (totp_last_step IS NULL OR totp_last_step < $2)`, adminID, step)
	if err != nil {
		return false, fmt.Errorf("use totp step: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

// CreateSession はセッションを作り、期限切れのセッションを掃除し、最終ログイン日時を更新する。
func (r *AuthRepository) CreateSession(ctx context.Context, adminID, tokenHash, userAgent, ip string, ttl time.Duration) (time.Time, error) {
	var expiresAt time.Time
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM app.admin_sessions WHERE admin_user_id = $1 AND expires_at <= now()`, adminID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.admin_sessions (admin_user_id, token_hash, user_agent, ip_address, expires_at)
			VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, '')::inet, now() + $5::interval)
			RETURNING expires_at`, adminID, tokenHash, userAgent, ip, ttl).Scan(&expiresAt); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE app.admin_users SET last_login_at = now() WHERE id = $1`, adminID)
		return err
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("create session: %w", err)
	}
	return expiresAt, nil
}

// FindSession は有効なセッション（絶対期限内、かつ無操作の期限内）を返す。なければ ErrNotFound。
func (r *AuthRepository) FindSession(ctx context.Context, tokenHash string, idleTTL time.Duration) (*model.SessionUser, error) {
	var s model.SessionUser
	err := r.pool.QueryRow(ctx, `
		SELECT s.id, a.id, a.email, a.display_name, s.expires_at, s.last_used_at
		FROM app.admin_sessions s JOIN app.admin_users a ON a.id = s.admin_user_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND s.last_used_at > now() - $2::interval`,
		tokenHash, idleTTL,
	).Scan(&s.SessionID, &s.AdminID, &s.Email, &s.DisplayName, &s.ExpiresAt, &s.LastUsedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}
	return &s, nil
}

// TouchSession は最終利用日時を更新する（無操作の期限を延ばす）。
func (r *AuthRepository) TouchSession(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx, `UPDATE app.admin_sessions SET last_used_at = now() WHERE id = $1`, sessionID); err != nil {
		return fmt.Errorf("touch session: %w", err)
	}
	return nil
}

// DeleteSession はセッションを削除する（ログアウト）。
func (r *AuthRepository) DeleteSession(ctx context.Context, sessionID string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM app.admin_sessions WHERE id = $1`, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
