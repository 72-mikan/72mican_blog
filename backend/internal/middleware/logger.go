package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// HeaderClientIP は Next.js が付ける閲覧者 / 管理者の IP（設計/06 §1.1）。
const HeaderClientIP = "X-Forwarded-Client-IP"

// Logger はリクエストごとに 1 行の JSON ログを出す。
// クエリ文字列・ヘッダー・本文はログに書かない（トークンなどが混ざらないように）。
func Logger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}
		attrs := []slog.Attr{
			slog.String("request_id", GetRequestID(c)),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("client_ip", c.GetHeader(HeaderClientIP)),
		}
		// ハンドラが記録したエラー（レスポンスには含めず、ログにだけ残す）
		if len(c.Errors) > 0 {
			attrs = append(attrs, slog.String("error", c.Errors.String()))
		}
		logger.LogAttrs(c.Request.Context(), level, "request", attrs...)
	}
}
