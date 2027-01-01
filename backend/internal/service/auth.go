package service

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/72-mikan/72mican_blog/backend/internal/auth"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
)

// ログインとセッションのエラー。
var (
	// ErrInvalidCredentials はメール・パスワード・認証コードのどれかが違う（どれかは返さない）。
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts")
	ErrTurnstileFailed    = errors.New("turnstile verification failed")
	ErrUnauthenticated    = errors.New("unauthenticated")
)

// LoginLimits はログイン試行の制限（値は環境変数で渡す）。
type LoginLimits struct {
	Window          time.Duration
	MaxFailsByEmail int
	MaxFailsByIP    int
}

// SessionTTL はセッションの期限。
type SessionTTL struct {
	Absolute time.Duration
	Idle     time.Duration
}

type authRepo interface {
	CountRecentFailures(ctx context.Context, email, ip string, window time.Duration) (int, int, error)
	RecordAttempt(ctx context.Context, email, ip string, succeeded bool) error
	FindAdminByEmail(ctx context.Context, email string) (*model.AdminCredential, error)
	UseTOTPStep(ctx context.Context, adminID string, step int64) (bool, error)
	CreateSession(ctx context.Context, adminID, tokenHash, userAgent, ip string, ttl time.Duration) (time.Time, error)
	FindSession(ctx context.Context, tokenHash string, idleTTL time.Duration) (*model.SessionUser, error)
	TouchSession(ctx context.Context, sessionID string) error
	DeleteSession(ctx context.Context, sessionID string) error
}

// TurnstileVerifier は Turnstile のトークンを検証する。
type TurnstileVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) (bool, error)
}

// AuthService はログイン・ログアウト・セッションの確認。
type AuthService struct {
	repo      authRepo
	turnstile TurnstileVerifier
	box       *auth.SecretBox
	limits    LoginLimits
	ttl       SessionTTL
	dummyHash string
	now       func() time.Time
}

// touchInterval は最終利用日時を更新する間隔（リクエストのたびに書き込まないように）。
const touchInterval = time.Minute

// NewAuthService は AuthService を作る。params はダミーのハッシュを作るのに使う（存在しない管理者でも処理時間をそろえる）。
func NewAuthService(repo authRepo, ts TurnstileVerifier, box *auth.SecretBox, params auth.Argon2Params,
	limits LoginLimits, ttl SessionTTL, now func() time.Time) (*AuthService, error) {
	dummy, err := auth.HashPassword("dummy password for timing equalization", params)
	if err != nil {
		return nil, err
	}
	return &AuthService{repo: repo, turnstile: ts, box: box, limits: limits, ttl: ttl, dummyHash: dummy, now: now}, nil
}

// LoginInput はログインの入力。
type LoginInput struct {
	Email          string
	Password       string
	TOTPCode       string
	TurnstileToken string
	IP             string // Next.js が付けた閲覧者の IP（不正な値なら使わない）
	UserAgent      string
}

// LoginResult はログインの結果。
type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	AdminID   string
	Name      string
}

// Login はログインする（設計/06 API-A01）。
func (s *AuthService) Login(ctx context.Context, in LoginInput) (*LoginResult, error) {
	ip := normalizeIP(in.IP)

	ok, err := s.turnstile.Verify(ctx, in.TurnstileToken, ip)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, ErrTurnstileFailed
	}

	email := strings.ToLower(strings.TrimSpace(in.Email))
	if len(email) > 254 {
		email = email[:254]
	}
	byEmail, byIP, err := s.repo.CountRecentFailures(ctx, email, ip, s.limits.Window)
	if err != nil {
		return nil, err
	}
	if byEmail >= s.limits.MaxFailsByEmail || (ip != "" && byIP >= s.limits.MaxFailsByIP) {
		return nil, ErrTooManyAttempts
	}

	admin, reason, err := s.checkCredentials(ctx, email, in.Password, in.TOTPCode)
	if err != nil {
		return nil, err
	}
	if err := s.repo.RecordAttempt(ctx, email, ip, admin != nil); err != nil {
		return nil, err
	}
	if admin == nil {
		// どれが違ったかはサーバーのログにだけ残す（handler がログに書く）
		return nil, fmt.Errorf("%w: %s", ErrInvalidCredentials, reason)
	}

	token, hash, err := auth.NewSessionToken()
	if err != nil {
		return nil, err
	}
	expiresAt, err := s.repo.CreateSession(ctx, admin.ID, hash, truncate(in.UserAgent, 512), ip, s.ttl.Absolute)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token, ExpiresAt: expiresAt, AdminID: admin.ID, Name: admin.DisplayName}, nil
}

// checkCredentials はパスワードと認証コードを確かめる。失敗なら admin は nil で、reason に理由を返す。
func (s *AuthService) checkCredentials(ctx context.Context, email, password, code string) (*model.AdminCredential, string, error) {
	admin, err := s.repo.FindAdminByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		// 存在しなくても同じ計算をして、処理時間で存在を推測させない
		_, _ = auth.VerifyPassword(password, s.dummyHash)
		return nil, "unknown email", nil
	}
	if err != nil {
		return nil, "", err
	}
	ok, err := auth.VerifyPassword(password, admin.PasswordHash)
	if err != nil {
		return nil, "", err
	}
	if !ok {
		return nil, "wrong password", nil
	}

	secret, err := s.box.Decrypt(admin.TOTPSecret)
	if err != nil {
		return nil, "", fmt.Errorf("decrypt totp secret: %w", err)
	}
	step, ok := auth.ValidateTOTP(secret, strings.TrimSpace(code), s.now())
	if !ok {
		return nil, "wrong totp code", nil
	}
	used, err := s.repo.UseTOTPStep(ctx, admin.ID, step)
	if err != nil {
		return nil, "", err
	}
	if !used {
		return nil, "reused totp code", nil
	}
	return admin, "", nil
}

// Authenticate はセッショントークンからログイン中の管理者を返す。
func (s *AuthService) Authenticate(ctx context.Context, token string) (*model.SessionUser, error) {
	if !auth.ValidSessionTokenFormat(token) {
		return nil, ErrUnauthenticated
	}
	u, err := s.repo.FindSession(ctx, auth.HashSessionToken(token), s.ttl.Idle)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrUnauthenticated
	}
	if err != nil {
		return nil, err
	}
	if s.now().Sub(u.LastUsedAt) >= touchInterval {
		if err := s.repo.TouchSession(ctx, u.SessionID); err != nil {
			return nil, err
		}
	}
	return u, nil
}

// Logout はセッションを削除する。
func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	return s.repo.DeleteSession(ctx, sessionID)
}

func normalizeIP(s string) string {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return ""
	}
	return a.Unmap().String()
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
