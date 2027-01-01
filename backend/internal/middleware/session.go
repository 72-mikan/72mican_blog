package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// ErrUnauthenticated はセッションがない・期限切れを表す（Authenticator が返す）。
var ErrUnauthenticated = errors.New("unauthenticated")

// Authenticator はセッショントークンからログイン中の管理者を返す。
// セッションが無効なら、errors.Is(err, ErrUnauthenticated) が true になるエラーを返す。
type Authenticator func(ctx context.Context, token string) (*model.SessionUser, error)

const ctxKeySessionUser = "session_user"

// RequireSession は Authorization: Bearer のセッショントークンを確かめる（管理 API）。
func RequireSession(authenticate Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			abortUnauthenticated(c)
			return
		}
		u, err := authenticate(c.Request.Context(), token)
		if errors.Is(err, ErrUnauthenticated) {
			abortUnauthenticated(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			apierror.Abort(c, http.StatusInternalServerError, apierror.CodeInternal, "サーバーでエラーが発生しました")
			return
		}
		c.Set(ctxKeySessionUser, u)
		c.Next()
	}
}

// SessionUser はログイン中の管理者を返す（RequireSession の後でだけ使う）。
func SessionUser(c *gin.Context) *model.SessionUser {
	u, _ := c.Get(ctxKeySessionUser)
	su, _ := u.(*model.SessionUser)
	return su
}

func abortUnauthenticated(c *gin.Context) {
	apierror.Abort(c, http.StatusUnauthorized, apierror.CodeUnauthenticated, "ログインしてください")
}
