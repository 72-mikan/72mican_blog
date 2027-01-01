package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Healthz は Cloud Run のヘルスチェック用（設計/06 §2.1）。DB には触らない。
func Healthz(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
