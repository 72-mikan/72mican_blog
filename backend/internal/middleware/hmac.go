package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
)

// VerifyHMAC は Next.js からの署名を検証する（設計/06 §1.1）。
// keys は [現行, 旧（ローテーション中のみ）]。失敗の理由は返さず、すべて 401 INVALID_SIGNATURE にする。
// 署名を省略する開発用のモードは作らない（設計/09）。
func VerifyHMAC(keys [][]byte, now func() time.Time) gin.HandlerFunc {
	return func(c *gin.Context) {
		ts := c.GetHeader(hmacsig.HeaderTimestamp)
		sig := c.GetHeader(hmacsig.HeaderSignature)
		if !hmacsig.ValidTimestamp(ts, now()) || sig == "" {
			abortInvalidSignature(c)
			return
		}

		// 本文を読み、後のハンドラのために戻す（大きさは BodyLimit で制限済み）
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				abortTooLarge(c)
				return
			}
			abortInvalidSignature(c)
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))

		msg := hmacsig.Message(ts, c.Request.Method, c.Request.URL.RequestURI(), body)
		if !hmacsig.Verify(keys, msg, sig) {
			abortInvalidSignature(c)
			return
		}
		c.Next()
	}
}

func abortInvalidSignature(c *gin.Context) {
	apierror.Abort(c, http.StatusUnauthorized, apierror.CodeInvalidSignature, "認証に失敗しました")
}
