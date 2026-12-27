// Package middleware は Gin のミドルウェア（設計/06 §4）。
package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"

	"github.com/gin-gonic/gin"
)

// HeaderRequestID はリクエスト追跡用のヘッダー（設計/06 §1.1）。
const HeaderRequestID = "X-Request-Id"

const ctxKeyRequestID = "request_id"

// 受け取る X-Request-Id の形式（ログに書くので、記号や長すぎる値は受け取らない）。
var validRequestID = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

// RequestID は X-Request-Id を受け取る（なければ作る）。レスポンスにも同じ値を付ける。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(HeaderRequestID)
		if !validRequestID.MatchString(id) {
			id = newRequestID()
		}
		c.Set(ctxKeyRequestID, id)
		c.Header(HeaderRequestID, id)
		c.Next()
	}
}

// GetRequestID はリクエスト ID を返す。
func GetRequestID(c *gin.Context) string {
	return c.GetString(ctxKeyRequestID)
}

func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
