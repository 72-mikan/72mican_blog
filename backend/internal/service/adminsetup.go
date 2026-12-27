package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
)

// TOTPIssuer は認証アプリに表示される発行者名。
const TOTPIssuer = "72mican_blog"

// MinPasswordLength はパスワードの最小の長さ（文字数）。
const MinPasswordLength = 12

// 管理者の作成・TOTP の再設定のエラー。
var (
	ErrAdminExists     = errors.New("管理者はすでに登録されています（アカウントは 1 つだけです）")
	ErrInvalidTOTPCode = errors.New("認証コードが正しくありません")
	ErrAdminNotFound   = errors.New("管理者が見つかりません")
)

// ValidationError は入力値のエラー。
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

type adminRepo interface {
	CountAdmins(ctx context.Context) (int, error)
	CreateAdmin(ctx context.Context, a repository.NewAdmin) (string, error)
	ResetTOTP(ctx context.Context, email, encryptedSecret string, lastStep int64) (int64, error)
}

// AdminSetup は管理者の作成と TOTP の再設定（cmd/createadmin から使う）。
// Web からは使わない（サインアップの API は作らない）。
type AdminSetup struct {
	repo   adminRepo
	box    *auth.SecretBox
	params auth.Argon2Params
	now    func() time.Time
}

// NewAdminSetup は AdminSetup を作る。
func NewAdminSetup(repo adminRepo, box *auth.SecretBox, params auth.Argon2Params, now func() time.Time) *AdminSetup {
	return &AdminSetup{repo: repo, box: box, params: params, now: now}
}

// NormalizeEmail はメールアドレスを小文字にして検証する。
func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(e)
	if err != nil || addr.Address != e || len(e) > 254 {
		return "", &ValidationError{Msg: "メールアドレスの形式が正しくありません"}
	}
	return e, nil
}

// NewTOTP は新しい TOTP の秘密の値を作る。
func (s *AdminSetup) NewTOTP(email string) (*auth.TOTPKey, error) {
	return auth.GenerateTOTP(TOTPIssuer, email)
}

// CreateAdminInput は管理者の作成の入力。
type CreateAdminInput struct {
	Email       string
	DisplayName string
	Password    string
	TOTP        *auth.TOTPKey
	Code        string // 認証アプリに表示されたコード（読み取れたことの確認）
}

// CheckCanCreate は管理者をまだ作れるか（1 人もいないか）を確かめる。
func (s *AdminSetup) CheckCanCreate(ctx context.Context) error {
	n, err := s.repo.CountAdmins(ctx)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrAdminExists
	}
	return nil
}

// ValidatePassword はパスワードの長さを確かめる。
func ValidatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLength {
		return &ValidationError{Msg: fmt.Sprintf("パスワードは %d 文字以上にしてください（長いほど安全です）", MinPasswordLength)}
	}
	if len(pw) > 1024 {
		return &ValidationError{Msg: "パスワードが長すぎます"}
	}
	return nil
}

// Create は TOTP のコードを確かめてから管理者を登録する。
func (s *AdminSetup) Create(ctx context.Context, in CreateAdminInput) (string, error) {
	email, err := NormalizeEmail(in.Email)
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(in.DisplayName)
	if n := utf8.RuneCountInString(name); n < 1 || n > 50 {
		return "", &ValidationError{Msg: "表示名は 1〜50 文字にしてください"}
	}
	if err := ValidatePassword(in.Password); err != nil {
		return "", err
	}
	step, ok := auth.ValidateTOTP(in.TOTP.Secret, strings.TrimSpace(in.Code), s.now())
	if !ok {
		return "", ErrInvalidTOTPCode
	}
	if err := s.CheckCanCreate(ctx); err != nil {
		return "", err
	}

	hash, err := auth.HashPassword(in.Password, s.params)
	if err != nil {
		return "", err
	}
	enc, err := s.box.Encrypt(in.TOTP.Secret)
	if err != nil {
		return "", err
	}
	id, err := s.repo.CreateAdmin(ctx, repository.NewAdmin{
		Email: email, PasswordHash: hash, DisplayName: name, TOTPSecret: enc, TOTPLastStep: step,
	})
	if errors.Is(err, repository.ErrConflict) {
		return "", ErrAdminExists
	}
	return id, err
}

// ResetTOTP は TOTP を作り直し、全セッションを削除する（スマートフォンをなくしたとき）。
func (s *AdminSetup) ResetTOTP(ctx context.Context, email string, key *auth.TOTPKey, code string) (int64, error) {
	e, err := NormalizeEmail(email)
	if err != nil {
		return 0, err
	}
	step, ok := auth.ValidateTOTP(key.Secret, strings.TrimSpace(code), s.now())
	if !ok {
		return 0, ErrInvalidTOTPCode
	}
	enc, err := s.box.Encrypt(key.Secret)
	if err != nil {
		return 0, err
	}
	n, err := s.repo.ResetTOTP(ctx, e, enc, step)
	if errors.Is(err, repository.ErrNotFound) {
		return 0, ErrAdminNotFound
	}
	return n, err
}
