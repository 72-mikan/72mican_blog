package handler

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/middleware"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

// AuthService は認証 API が使うサービス。
type AuthService interface {
	Login(ctx context.Context, in service.LoginInput) (*service.LoginResult, error)
	Logout(ctx context.Context, sessionID string) error
}

// AuthHandler は認証 API（設計/06 §2.3）。
type AuthHandler struct{ svc AuthService }

// NewAuthHandler は AuthHandler を作る。
func NewAuthHandler(svc AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

type loginRequest struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	TOTPCode       string `json:"totp_code"`
	TurnstileToken string `json:"turnstile_token"`
}

var totpCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

// ログイン失敗の応答（メール・パスワード・認証コードのどれが違うかは返さない）
const invalidCredentialsMessage = "ログインできませんでした。入力内容を確認してください" //nolint:gosec // 画面に出すメッセージで、秘密の値ではない

// Login は API-A01 ログイン。
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.Abort(c, http.StatusBadRequest, apierror.CodeValidation, "入力内容に誤りがあります")
		return
	}
	var details []apierror.FieldError
	if req.Email == "" || len(req.Email) > 254 {
		details = append(details, apierror.FieldError{Field: "email", Message: "メールアドレスを入力してください"})
	}
	if req.Password == "" || len(req.Password) > 1024 {
		details = append(details, apierror.FieldError{Field: "password", Message: "パスワードを入力してください"})
	}
	if !totpCodePattern.MatchString(req.TOTPCode) {
		details = append(details, apierror.FieldError{Field: "totp_code", Message: "6 桁の認証コードを入力してください"})
	}
	if req.TurnstileToken == "" || len(req.TurnstileToken) > 2048 {
		details = append(details, apierror.FieldError{Field: "turnstile_token", Message: "Bot 対策の確認をしてください"})
	}
	if len(details) > 0 {
		apierror.Abort(c, http.StatusBadRequest, apierror.CodeValidation, "入力内容に誤りがあります", details...)
		return
	}

	res, err := h.svc.Login(c.Request.Context(), service.LoginInput{
		Email: req.Email, Password: req.Password, TOTPCode: req.TOTPCode, TurnstileToken: req.TurnstileToken,
		IP: c.GetHeader(middleware.HeaderClientIP), UserAgent: c.GetHeader("User-Agent"),
	})
	switch {
	case errors.Is(err, service.ErrTurnstileFailed):
		apierror.Abort(c, http.StatusBadRequest, apierror.CodeValidation, "Bot 対策の確認に失敗しました。もう一度お試しください",
			apierror.FieldError{Field: "turnstile_token", Message: "確認に失敗しました"})
		return
	case errors.Is(err, service.ErrTooManyAttempts):
		apierror.Abort(c, http.StatusTooManyRequests, apierror.CodeTooManyRequests, "しばらく時間をおいてからお試しください")
		return
	case errors.Is(err, service.ErrInvalidCredentials):
		_ = c.Error(err) // 理由はログにだけ残す
		apierror.Abort(c, http.StatusUnauthorized, apierror.CodeInvalidCredentials, invalidCredentialsMessage)
		return
	case err != nil:
		internalError(c, err)
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"session_token": res.Token,
		"expires_at":    res.ExpiresAt.UTC().Format(time.RFC3339),
		"user":          gin.H{"id": res.AdminID, "display_name": res.Name},
	}})
}

// Logout は API-A02 ログアウト。
func (h *AuthHandler) Logout(c *gin.Context) {
	u := middleware.SessionUser(c)
	if err := h.svc.Logout(c.Request.Context(), u.SessionID); err != nil {
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// Me は API-A03 ログイン中の管理者情報。
func (h *AuthHandler) Me(c *gin.Context) {
	u := middleware.SessionUser(c)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": u.AdminID, "email": u.Email, "display_name": u.DisplayName,
		"session_expires_at": u.ExpiresAt.UTC().Format(time.RFC3339),
	}})
}

// AuthenticatorFrom は AuthService.Authenticate を middleware.Authenticator にする
// （service のエラーを middleware のエラーに読み替える）。
func AuthenticatorFrom(svc interface {
	Authenticate(ctx context.Context, token string) (*model.SessionUser, error)
}) middleware.Authenticator {
	return func(ctx context.Context, token string) (*model.SessionUser, error) {
		u, err := svc.Authenticate(ctx, token)
		if errors.Is(err, service.ErrUnauthenticated) {
			return nil, middleware.ErrUnauthenticated
		}
		return u, err
	}
}
