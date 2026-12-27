package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrConflict は一意制約に違反したことを表す。
var ErrConflict = errors.New("conflict")

// AdminRepository は管理者の SQL。
type AdminRepository struct{ pool *pgxpool.Pool }

// NewAdminRepository は AdminRepository を作る。
func NewAdminRepository(pool *pgxpool.Pool) *AdminRepository { return &AdminRepository{pool: pool} }

// NewAdmin は登録する管理者。
type NewAdmin struct {
	Email        string
	PasswordHash string
	DisplayName  string
	TOTPSecret   string // 暗号化済み
	TOTPLastStep int64  // 初期設定で確認に使ったコードの時間枠（同じコードでログインさせない）
}

// CountAdmins は管理者の数を返す。
func (r *AdminRepository) CountAdmins(ctx context.Context) (int, error) {
	var n int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM app.admin_users`).Scan(&n); err != nil {
		return 0, fmt.Errorf("count admins: %w", err)
	}
	return n, nil
}

// CreateAdmin は管理者を登録する。メールアドレスが重複していれば ErrConflict。
func (r *AdminRepository) CreateAdmin(ctx context.Context, a NewAdmin) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.admin_users (email, password_hash, display_name, totp_secret, totp_last_step)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		a.Email, a.PasswordHash, a.DisplayName, a.TOTPSecret, a.TOTPLastStep,
	).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return "", ErrConflict
	}
	if err != nil {
		return "", fmt.Errorf("create admin: %w", err)
	}
	return id, nil
}

// ResetTOTP は TOTP の秘密の値を置き換え、その管理者の全セッションを削除する（1 トランザクション）。
// 削除したセッションの数を返す。管理者がいなければ ErrNotFound。
func (r *AdminRepository) ResetTOTP(ctx context.Context, email, encryptedSecret string, lastStep int64) (int64, error) {
	var deleted int64
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var id string
		err := tx.QueryRow(ctx, `
			UPDATE app.admin_users SET totp_secret = $2, totp_last_step = $3
			WHERE email = $1 RETURNING id`, email, encryptedSecret, lastStep).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM app.admin_sessions WHERE admin_user_id = $1`, id)
		if err != nil {
			return err
		}
		deleted = tag.RowsAffected()
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("reset totp: %w", err)
	}
	return deleted, nil
}
