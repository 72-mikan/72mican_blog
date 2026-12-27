package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// PostRepository は記事の SQL。
type PostRepository struct{ q Querier }

// NewPostRepository は PostRepository を作る。
func NewPostRepository(q Querier) *PostRepository { return &PostRepository{q: q} }

// タグで絞り込む条件（$1 が空なら絞り込まない）。
const tagFilter = `($1 = '' OR EXISTS (
	SELECT 1 FROM app.post_tags ft JOIN app.tags t2 ON t2.id = ft.tag_id
	WHERE ft.post_id = p.id AND t2.slug = $1))`

// 記事に付いたタグ（名前順）の JSON 配列。
const tagsJSON = `COALESCE((
	SELECT json_agg(json_build_object('name', t.name, 'slug', t.slug) ORDER BY t.name)
	FROM app.post_tags pt JOIN app.tags t ON t.id = pt.tag_id
	WHERE pt.post_id = p.id), '[]'::json)`

// ListPublic は公開記事を公開日時の新しい順に返す。tagSlug が空なら全件。
func (r *PostRepository) ListPublic(ctx context.Context, tagSlug string, limit, offset int) ([]model.PublicPostSummary, int, error) {
	var total int
	if err := r.q.QueryRow(ctx,
		`SELECT count(*) FROM app.posts p WHERE `+visibleCondition+` AND `+tagFilter, tagSlug,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count public posts: %w", err)
	}
	if total == 0 {
		return []model.PublicPostSummary{}, 0, nil
	}

	rows, err := r.q.Query(ctx, `
		SELECT p.id, p.slug, p.title, p.excerpt, m.storage_path, p.published_at, p.has_promotion, `+tagsJSON+`
		FROM app.posts p
		LEFT JOIN app.media m ON m.id = p.cover_media_id
		WHERE `+visibleCondition+` AND `+tagFilter+`
		ORDER BY p.published_at DESC, p.id
		LIMIT $2 OFFSET $3`, tagSlug, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list public posts: %w", err)
	}
	posts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.PublicPostSummary, error) {
		var p model.PublicPostSummary
		err := row.Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.CoverPath, &p.PublishedAt, &p.HasPromotion, &p.Tags)
		return p, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("scan public posts: %w", err)
	}
	return posts, total, nil
}

// GetPublicBySlug は公開中の記事を返す。公開中でなければ ErrNotFound。
func (r *PostRepository) GetPublicBySlug(ctx context.Context, slug string) (*model.PublicPostDetail, error) {
	var p model.PublicPostDetail
	err := r.q.QueryRow(ctx, `
		SELECT p.id, p.slug, p.title, p.excerpt, m.storage_path, p.published_at, p.has_promotion, `+tagsJSON+`,
		       p.body_html, p.updated_at, a.display_name
		FROM app.posts p
		JOIN app.admin_users a ON a.id = p.author_id
		LEFT JOIN app.media m ON m.id = p.cover_media_id
		WHERE p.slug = $1 AND `+visibleCondition, slug,
	).Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.CoverPath, &p.PublishedAt, &p.HasPromotion, &p.Tags,
		&p.BodyHTML, &p.UpdatedAt, &p.AuthorDisplayName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get public post: %w", err)
	}
	return &p, nil
}

// ListPublicFeed は公開中の記事の slug 一覧を返す（API-P05）。
func (r *PostRepository) ListPublicFeed(ctx context.Context) ([]model.FeedItem, error) {
	rows, err := r.q.Query(ctx, `
		SELECT p.slug, p.title, p.published_at, p.updated_at
		FROM app.posts p
		WHERE `+visibleCondition+`
		ORDER BY p.published_at DESC, p.id`)
	if err != nil {
		return nil, fmt.Errorf("list feed: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.FeedItem, error) {
		var f model.FeedItem
		err := row.Scan(&f.Slug, &f.Title, &f.PublishedAt, &f.UpdatedAt)
		return f, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan feed: %w", err)
	}
	return items, nil
}
