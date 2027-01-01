package handler

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

// slugPattern は記事・タグの slug の形式（設計/05 §4・§5）。
var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const maxSlugLength = 200

// PublicService は公開 API が使うサービス。
type PublicService interface {
	ListPosts(ctx context.Context, p service.Page, tagSlug string) ([]service.PublicPost, service.PageMeta, error)
	GetPost(ctx context.Context, slug string) (*model.PublicPostDetail, *string, error)
	Feed(ctx context.Context) ([]model.FeedItem, error)
	Tags(ctx context.Context) ([]model.TagWithCount, error)
}

// PublicHandler は公開 API（設計/06 §2.2）。
type PublicHandler struct{ svc PublicService }

// NewPublicHandler は PublicHandler を作る。
func NewPublicHandler(svc PublicService) *PublicHandler { return &PublicHandler{svc: svc} }

type publicPostJSON struct {
	ID            string         `json:"id"`
	Slug          string         `json:"slug"`
	Title         string         `json:"title"`
	Excerpt       string         `json:"excerpt"`
	CoverImageURL *string        `json:"cover_image_url"`
	PublishedAt   time.Time      `json:"published_at"`
	HasPromotion  bool           `json:"has_promotion"`
	Tags          []model.TagRef `json:"tags"`
}

type publicPostDetailJSON struct {
	publicPostJSON
	BodyHTML  string     `json:"body_html"`
	UpdatedAt time.Time  `json:"updated_at"`
	Author    authorJSON `json:"author"`
}

type authorJSON struct {
	DisplayName string `json:"display_name"`
}

func toPublicPostJSON(s model.PublicPostSummary, coverURL *string) publicPostJSON {
	tags := s.Tags
	if tags == nil {
		tags = []model.TagRef{}
	}
	return publicPostJSON{
		ID: s.ID, Slug: s.Slug, Title: s.Title, Excerpt: s.Excerpt, CoverImageURL: coverURL,
		PublishedAt: s.PublishedAt.UTC(), HasPromotion: s.HasPromotion, Tags: tags,
	}
}

// ListPosts は API-P01 公開記事一覧。
func (h *PublicHandler) ListPosts(c *gin.Context) {
	page, details := parsePage(c)
	tag := c.Query("tag")
	if tag != "" && !validSlug(tag) {
		details = append(details, apierror.FieldError{Field: "tag", Message: "形式が正しくありません"})
	}
	if len(details) > 0 {
		apierror.Abort(c, http.StatusBadRequest, apierror.CodeValidation, "入力内容に誤りがあります", details...)
		return
	}

	posts, meta, err := h.svc.ListPosts(c.Request.Context(), page, tag)
	if err != nil {
		internalError(c, err)
		return
	}
	data := make([]publicPostJSON, 0, len(posts))
	for _, p := range posts {
		data = append(data, toPublicPostJSON(p.PublicPostSummary, p.CoverImageURL))
	}
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

// GetPost は API-P02 公開記事詳細。公開中でない記事は、存在しない記事と同じ 404 にする。
func (h *PublicHandler) GetPost(c *gin.Context) {
	slug := c.Param("slug")
	if !validSlug(slug) {
		notFound(c)
		return
	}
	d, coverURL, err := h.svc.GetPost(c.Request.Context(), slug)
	if errors.Is(err, service.ErrNotFound) {
		notFound(c)
		return
	}
	if err != nil {
		internalError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": publicPostDetailJSON{
		publicPostJSON: toPublicPostJSON(d.PublicPostSummary, coverURL),
		BodyHTML:       d.BodyHTML,
		UpdatedAt:      d.UpdatedAt.UTC(),
		Author:         authorJSON{DisplayName: d.AuthorDisplayName},
	}})
}

type feedItemJSON struct {
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	PublishedAt time.Time `json:"published_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Feed は API-P05 公開中の記事の slug 一覧。
func (h *PublicHandler) Feed(c *gin.Context) {
	items, err := h.svc.Feed(c.Request.Context())
	if err != nil {
		internalError(c, err)
		return
	}
	data := make([]feedItemJSON, 0, len(items))
	for _, f := range items {
		data = append(data, feedItemJSON{Slug: f.Slug, Title: f.Title, PublishedAt: f.PublishedAt.UTC(), UpdatedAt: f.UpdatedAt.UTC()})
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

type tagJSON struct {
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	PostCount int    `json:"post_count"`
}

// Tags は API-P03 タグ一覧（公開記事数つき）。
func (h *PublicHandler) Tags(c *gin.Context) {
	tags, err := h.svc.Tags(c.Request.Context())
	if err != nil {
		internalError(c, err)
		return
	}
	data := make([]tagJSON, 0, len(tags))
	for _, t := range tags {
		data = append(data, tagJSON{Name: t.Name, Slug: t.Slug, PostCount: t.PostCount})
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// parsePage は page / per_page を読む（設計/06 §1.3）。
func parsePage(c *gin.Context) (service.Page, []apierror.FieldError) {
	var details []apierror.FieldError
	p := service.Page{Page: 1, PerPage: service.DefaultPerPage}
	if v, ok := c.GetQuery("page"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100000 {
			details = append(details, apierror.FieldError{Field: "page", Message: "1 以上の整数を指定してください"})
		} else {
			p.Page = n
		}
	}
	if v, ok := c.GetQuery("per_page"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > service.MaxPerPage {
			details = append(details, apierror.FieldError{Field: "per_page", Message: "1〜50 の整数を指定してください"})
		} else {
			p.PerPage = n
		}
	}
	return p, details
}

func validSlug(s string) bool { return len(s) <= maxSlugLength && slugPattern.MatchString(s) }

func notFound(c *gin.Context) {
	apierror.Abort(c, http.StatusNotFound, apierror.CodeNotFound, "見つかりません")
}

// internalError は 500 を返す。内部の情報はレスポンスに含めず、ログにだけ残す。
func internalError(c *gin.Context, err error) {
	_ = c.Error(err)
	apierror.Abort(c, http.StatusInternalServerError, apierror.CodeInternal, "サーバーでエラーが発生しました")
}
