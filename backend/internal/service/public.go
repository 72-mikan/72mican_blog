// Package service はビジネスロジック（設計/07 §2）。
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
)

// ErrNotFound は対象がない（または公開中でない）ことを表す。
var ErrNotFound = errors.New("not found")

// ページネーションの既定値と上限（設計/06 §1.3）。
const (
	DefaultPerPage = 10
	MaxPerPage     = 50
)

// Page はページの指定。
type Page struct {
	Page    int
	PerPage int
}

// PageMeta はページネーションの情報。
type PageMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// PublicPost は公開記事（一覧・詳細で共通の項目）。
type PublicPost struct {
	model.PublicPostSummary
	CoverImageURL *string
}

type publicPostRepo interface {
	ListPublic(ctx context.Context, tagSlug string, limit, offset int) ([]model.PublicPostSummary, int, error)
	GetPublicBySlug(ctx context.Context, slug string) (*model.PublicPostDetail, error)
	ListPublicFeed(ctx context.Context) ([]model.FeedItem, error)
}

type publicTagRepo interface {
	ListPublicWithCounts(ctx context.Context) ([]model.TagWithCount, error)
}

// PublicService は公開 API のロジック。
type PublicService struct {
	posts        publicPostRepo
	tags         publicTagRepo
	mediaBaseURL string
}

// NewPublicService は PublicService を作る。mediaBaseURL は画像の公開 URL の先頭（空なら画像の URL を返さない）。
func NewPublicService(posts publicPostRepo, tags publicTagRepo, mediaBaseURL string) *PublicService {
	return &PublicService{posts: posts, tags: tags, mediaBaseURL: strings.TrimRight(mediaBaseURL, "/")}
}

// ListPosts は公開記事の一覧を返す。
func (s *PublicService) ListPosts(ctx context.Context, p Page, tagSlug string) ([]PublicPost, PageMeta, error) {
	summaries, total, err := s.posts.ListPublic(ctx, tagSlug, p.PerPage, (p.Page-1)*p.PerPage)
	if err != nil {
		return nil, PageMeta{}, err
	}
	posts := make([]PublicPost, 0, len(summaries))
	for _, sm := range summaries {
		posts = append(posts, s.toPublic(sm))
	}
	return posts, PageMeta{
		Page: p.Page, PerPage: p.PerPage, Total: total,
		TotalPages: (total + p.PerPage - 1) / p.PerPage,
	}, nil
}

// GetPost は公開中の記事を返す。公開中でなければ ErrNotFound。
func (s *PublicService) GetPost(ctx context.Context, slug string) (*model.PublicPostDetail, *string, error) {
	d, err := s.posts.GetPublicBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	return d, s.mediaURL(d.CoverPath), nil
}

// Feed は公開中の記事の slug 一覧を返す。
func (s *PublicService) Feed(ctx context.Context) ([]model.FeedItem, error) {
	return s.posts.ListPublicFeed(ctx)
}

// Tags は公開記事数つきのタグ一覧を返す。
func (s *PublicService) Tags(ctx context.Context) ([]model.TagWithCount, error) {
	return s.tags.ListPublicWithCounts(ctx)
}

func (s *PublicService) toPublic(sm model.PublicPostSummary) PublicPost {
	return PublicPost{PublicPostSummary: sm, CoverImageURL: s.mediaURL(sm.CoverPath)}
}

// MediaURL は画像の保存先を公開 URL にする（管理 API でも使う）。
func (s *PublicService) MediaURL(path *string) *string { return s.mediaURL(path) }

func (s *PublicService) mediaURL(path *string) *string {
	if path == nil || s.mediaBaseURL == "" {
		return nil
	}
	u := s.mediaBaseURL + "/" + strings.TrimLeft(*path, "/")
	return &u
}
