package handler

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
	"github.com/72-mikan/72mican_blog/backend/internal/middleware"
)

// NewRouter はルーティングを組み立てる（設計/06 §4）。
func NewRouter(cfg *config.Config, logger *slog.Logger) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Logger(logger), gin.Recovery(), middleware.BodyLimit(maxBodyBytes))
	// 405 ではなく 404 を返す（存在するパスを推測させない）
	r.HandleMethodNotAllowed = false

	r.GET("/healthz", Healthz)

	// /api/v1 はすべて署名必須
	v1 := r.Group("/api/v1", middleware.VerifyHMAC(hmacKeys(cfg.HMACSecrets), time.Now))
	registerV1(v1)

	r.NoRoute(func(c *gin.Context) {
		apierror.Abort(c, http.StatusNotFound, apierror.CodeNotFound, "見つかりません")
	})
	return r
}

// maxBodyBytes はリクエストの本文の上限（設計/06 §1.2: 1MB）。
const maxBodyBytes = 1 << 20

// registerV1 は /api/v1 のルートを登録する。各 API は T05 以降のタスクで追加する。
func registerV1(_ *gin.RouterGroup) {}

func hmacKeys(secrets []string) [][]byte {
	keys := make([][]byte, 0, len(secrets))
	for _, s := range secrets {
		keys = append(keys, hmacsig.Key(s))
	}
	return keys
}
