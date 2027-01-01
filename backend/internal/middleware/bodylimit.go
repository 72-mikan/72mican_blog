package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
)

// BodyLimit はリクエストの本文の大きさを制限する（設計/06 §1.2: 超えたら 413）。
// Content-Length で先に判定し、送られてきた量が多い場合も読み取りの途中で止める。
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			abortTooLarge(c)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func abortTooLarge(c *gin.Context) {
	apierror.Abort(c, http.StatusRequestEntityTooLarge, apierror.CodePayloadTooLarge, "リクエストが大きすぎます")
}
