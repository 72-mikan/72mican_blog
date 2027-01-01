package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/config"
	"github.com/72-mikan/72mican_blog/backend/internal/hmacsig"
	"github.com/72-mikan/72mican_blog/backend/internal/middleware"
)

// Deps はハンドラが使う依存。
type Deps struct {
	Public *PublicHandler
	Auth   *AuthHandler
	Posts  *AdminPostHandler
	Tags   *AdminTagHandler
	// Authenticate はセッショントークンを確かめる（管理 API の入口）。
	Authenticate middleware.Authenticator
	// PingDB は /api/v1/healthz/db で使う。
	PingDB func(ctx context.Context) error
}

// NewRouter はルーティングを組み立てる（設計/06 §4）。
func NewRouter(cfg *config.Config, logger *slog.Logger, deps Deps) *gin.Engine {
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
	registerV1(v1, deps)

	r.NoRoute(func(c *gin.Context) {
		apierror.Abort(c, http.StatusNotFound, apierror.CodeNotFound, "見つかりません")
	})
	return r
}

// maxBodyBytes はリクエストの本文の上限（設計/06 §1.2: 1MB）。
const maxBodyBytes = 1 << 20

// registerV1 は /api/v1 のルートを登録する（すべて署名の検証を通った後）。
func registerV1(v1 *gin.RouterGroup, d Deps) {
	if d.PingDB != nil {
		v1.GET("/healthz/db", HealthzDB(d.PingDB))
	}
	if d.Public != nil {
		v1.GET("/posts", d.Public.ListPosts)
		v1.GET("/posts/:slug", d.Public.GetPost)
		v1.GET("/tags", d.Public.Tags)
		v1.GET("/feed", d.Public.Feed)
	}
	if d.Auth != nil && d.Authenticate != nil {
		v1.POST("/admin/auth/login", d.Auth.Login)

		admin := v1.Group("/admin", middleware.RequireSession(d.Authenticate))
		admin.POST("/auth/logout", d.Auth.Logout)
		admin.GET("/auth/me", d.Auth.Me)

		if d.Posts != nil {
			admin.GET("/posts", d.Posts.List)
			admin.GET("/posts/:id", d.Posts.Get)
			admin.POST("/posts", d.Posts.Create)
			admin.PUT("/posts/:id", d.Posts.Update)
			admin.DELETE("/posts/:id", d.Posts.Delete)
			admin.PATCH("/posts/:id/status", d.Posts.ChangeStatus)
		}
		if d.Tags != nil {
			admin.GET("/tags", d.Tags.List)
			admin.POST("/tags", d.Tags.Create)
			admin.PUT("/tags/:id", d.Tags.Update)
			admin.DELETE("/tags/:id", d.Tags.Delete)
		}
	}
}

func hmacKeys(secrets []string) [][]byte {
	keys := make([][]byte, 0, len(secrets))
	for _, s := range secrets {
		keys = append(keys, hmacsig.Key(s))
	}
	return keys
}
