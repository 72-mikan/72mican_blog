package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/middleware"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

// AdminPostService は記事の管理 API が使うサービス。
type AdminPostService interface {
	List(ctx context.Context, status string, p service.Page) ([]model.AdminPost, service.PageMeta, error)
	Get(ctx context.Context, id string) (*model.AdminPost, error)
	Create(ctx context.Context, authorID string, in service.PostInput) (*model.AdminPost, error)
	Update(ctx context.Context, id string, in service.PostInput, expected time.Time) (*model.AdminPost, *model.PostState, error)
	ChangeStatus(ctx context.Context, id string, in service.StatusInput) (*model.PostState, *model.PostState, error)
	Delete(ctx context.Context, id string) (*model.PostState, error)
}

// AdminPostHandler は記事の管理 API（設計/06 §2.4）。
type AdminPostHandler struct {
	svc      AdminPostService
	mediaURL func(path *string) *string
}

// NewAdminPostHandler は AdminPostHandler を作る。mediaURL は画像の保存先を公開 URL にする。
func NewAdminPostHandler(svc AdminPostService, mediaURL func(*string) *string) *AdminPostHandler {
	return &AdminPostHandler{svc: svc, mediaURL: mediaURL}
}

type adminPostJSON struct {
	ID            string           `json:"id"`
	Slug          string           `json:"slug"`
	Title         string           `json:"title"`
	Excerpt       string           `json:"excerpt"`
	BodyMarkdown  string           `json:"body_markdown,omitempty"`
	BodyHTML      string           `json:"body_html,omitempty"`
	CoverMediaID  *string          `json:"cover_media_id"`
	CoverImageURL *string          `json:"cover_image_url"`
	Status        string           `json:"status"`
	PublishedAt   *time.Time       `json:"published_at"`
	ScheduledDate *string          `json:"scheduled_date"`
	HasPromotion  bool             `json:"has_promotion"`
	Tags          []model.AdminTag `json:"tags"`
	IsVisible     bool             `json:"is_visible"`
	CreatedAt     time.Time        `json:"created_at"`
	// updated_at は楽観ロックに使うので、DB の精度（マイクロ秒）のまま返す
	UpdatedAt time.Time `json:"updated_at"`
}

func (h *AdminPostHandler) toJSON(p *model.AdminPost, withBody bool) adminPostJSON {
	tags := p.Tags
	if tags == nil {
		tags = []model.AdminTag{}
	}
	j := adminPostJSON{
		ID: p.ID, Slug: p.Slug, Title: p.Title, Excerpt: p.Excerpt, CoverMediaID: p.CoverMediaID,
		CoverImageURL: h.mediaURL(p.CoverPath), Status: p.Status, PublishedAt: utcPtr(p.PublishedAt),
		ScheduledDate: service.ScheduledDateOf(p.Status, p.PublishedAt), HasPromotion: p.HasPromotion,
		Tags: tags, IsVisible: p.IsVisible, CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC(),
	}
	if withBody {
		j.BodyMarkdown, j.BodyHTML = p.BodyMarkdown, p.BodyHTML
	}
	return j
}

// List は API-M01 記事一覧（全ステータス）。
func (h *AdminPostHandler) List(c *gin.Context) {
	page, details := parsePage(c)
	if len(details) > 0 {
		badRequest(c, details...)
		return
	}
	posts, meta, err := h.svc.List(c.Request.Context(), c.Query("status"), page)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	data := make([]adminPostJSON, 0, len(posts))
	for i := range posts {
		data = append(data, h.toJSON(&posts[i], false))
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

// Get は API-M02 記事取得。
func (h *AdminPostHandler) Get(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	p, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	noStore(c)
	c.JSON(http.StatusOK, gin.H{"data": h.toJSON(p, true)})
}

type postRequest struct {
	Title         string     `json:"title"`
	Slug          string     `json:"slug"`
	Excerpt       string     `json:"excerpt"`
	BodyMarkdown  string     `json:"body_markdown"`
	CoverMediaID  *string    `json:"cover_media_id"`
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"published_at"`
	ScheduledDate *string    `json:"scheduled_date"`
	HasPromotion  bool       `json:"has_promotion"`
	TagIDs        []string   `json:"tag_ids"`
	UpdatedAt     *time.Time `json:"updated_at"` // 更新のときだけ
}

func (r postRequest) input() service.PostInput {
	return service.PostInput{
		Title: r.Title, Slug: r.Slug, Excerpt: r.Excerpt, BodyMarkdown: r.BodyMarkdown, CoverMediaID: r.CoverMediaID,
		Status: r.Status, PublishedAt: r.PublishedAt, ScheduledDate: r.ScheduledDate, HasPromotion: r.HasPromotion, TagIDs: r.TagIDs,
	}
}

func bindPost(c *gin.Context) (*postRequest, bool) {
	var req postRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c)
		return nil, false
	}
	var details []apierror.FieldError
	if req.CoverMediaID != nil && !uuidPattern.MatchString(*req.CoverMediaID) {
		details = append(details, apierror.FieldError{Field: "cover_media_id", Message: "形式が正しくありません"})
	}
	for _, id := range req.TagIDs {
		if !uuidPattern.MatchString(id) {
			details = append(details, apierror.FieldError{Field: "tag_ids", Message: "形式が正しくありません"})
			break
		}
	}
	if len(details) > 0 {
		badRequest(c, details...)
		return nil, false
	}
	return &req, true
}

// Create は API-M03 記事作成。
func (h *AdminPostHandler) Create(c *gin.Context) {
	req, ok := bindPost(c)
	if !ok {
		return
	}
	p, err := h.svc.Create(c.Request.Context(), middleware.SessionUser(c).AdminID, req.input())
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": h.toJSON(p, true)})
}

// Update は API-M04 記事更新（楽観ロック）。
func (h *AdminPostHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	req, ok := bindPost(c)
	if !ok {
		return
	}
	if req.UpdatedAt == nil {
		badRequest(c, apierror.FieldError{Field: "updated_at", Message: "編集を始めたときの更新日時を指定してください"})
		return
	}
	p, before, err := h.svc.Update(c.Request.Context(), id, req.input(), *req.UpdatedAt)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	j := h.toJSON(p, true)
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"post": j, "previous_slug": before.Slug, "was_visible": before.IsVisible, "is_visible": j.IsVisible,
	}})
}

type statusRequest struct {
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"published_at"`
	ScheduledDate *string    `json:"scheduled_date"`
	UpdatedAt     *time.Time `json:"updated_at"`
}

// ChangeStatus は API-M14 ステータス変更。
func (h *AdminPostHandler) ChangeStatus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c)
		return
	}
	if req.UpdatedAt == nil {
		badRequest(c, apierror.FieldError{Field: "updated_at", Message: "更新日時を指定してください"})
		return
	}
	before, after, err := h.svc.ChangeStatus(c.Request.Context(), id, service.StatusInput{
		Status: req.Status, PublishedAt: req.PublishedAt, ScheduledDate: req.ScheduledDate, UpdatedAt: *req.UpdatedAt,
	})
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": after.ID, "slug": after.Slug, "status": after.Status, "published_at": utcPtr(after.PublishedAt),
		"scheduled_date": service.ScheduledDateOf(after.Status, after.PublishedAt),
		"is_visible":     after.IsVisible, "was_visible": before.IsVisible, "updated_at": after.UpdatedAt.UTC(),
	}})
}

// Delete は API-M05 記事削除。キャッシュの再検証のため slug と表示されていたかを返す。
func (h *AdminPostHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	st, err := h.svc.Delete(c.Request.Context(), id)
	if err != nil {
		writeServiceError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": st.ID, "slug": st.Slug, "was_visible": st.IsVisible}})
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
