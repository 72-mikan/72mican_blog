package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/middleware"
)

// NewRouter はルーティングを組み立てる（設計/06 §4）。
// /api/v1 のルートは、HMAC 署名の検証（T03）以降のタスクで追加する。
func NewRouter(cfg *config.Config, logger *slog.Logger) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Logger(logger), gin.Recovery())
	// 405 ではなく 404 を返す（存在するパスを推測させない）
	r.HandleMethodNotAllowed = false

	r.GET("/healthz", Healthz)

	r.NoRoute(func(c *gin.Context) {
		AbortWithError(c, http.StatusNotFound, CodeNotFound, "見つかりません")
	})
	return r
}
