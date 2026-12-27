package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// AdminTagService はタグの管理 API が使うサービス。
type AdminTagService interface {
	List(ctx context.Context) ([]model.AdminTagWithCount, error)
	Create(ctx context.Context, name, slug string) (*model.AdminTag, error)
	Update(ctx context.Context, id, name, slug string) (*model.AdminTag, error)
	Delete(ctx context.Context, id string) error
}

// AdminTagHandler はタグの管理 API（API-M06〜M09）。
type AdminTagHandler struct{ svc AdminTagService }

// NewAdminTagHandler は AdminTagHandler を作る。
func NewAdminTagHandler(svc AdminTagService) *AdminTagHandler { return &AdminTagHandler{svc: svc} }

type adminTagJSON struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	PostCount int       `json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type tagRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// List は API-M06 タグ一覧（記事数つき）。
func (h *AdminTagHandler) List(c *gin.Context) {
	tags, err := h.svc.List(c.Request.Context())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	data := make([]adminTagJSON, 0, len(tags))
	for _, t := range tags {
		data = append(data, adminTagJSON{ID: t.ID, Name: t.Name, Slug: t.Slug, PostCount: t.PostCount,
			CreatedAt: t.CreatedAt.UTC(), UpdatedAt: t.UpdatedAt.UTC()})
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Create は API-M07 タグ作成。
func (h *AdminTagHandler) Create(c *gin.Context) {
	var req tagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c)
		return
	}
	t, err := h.svc.Create(c.Request.Context(), req.Name, req.Slug)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": t})
}

// Update は API-M08 タグ更新。
func (h *AdminTagHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req tagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c)
		return
	}
	t, err := h.svc.Update(c.Request.Context(), id, req.Name, req.Slug)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": t})
}

// Delete は API-M09 タグ削除。
func (h *AdminTagHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeServiceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
