package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// ErrStale は楽観ロックの失敗（別の場所で更新済み）を表す。
var ErrStale = errors.New("stale")

// AdminPostRepository は管理画面の記事の SQL。
type AdminPostRepository struct{ pool *pgxpool.Pool }

// NewAdminPostRepository は AdminPostRepository を作る。
func NewAdminPostRepository(pool *pgxpool.Pool) *AdminPostRepository {
	return &AdminPostRepository{pool: pool}
}

const isVisibleExpr = `(p.status IN ('published','scheduled') AND p.published_at <= now())`

const adminTagsJSON = `COALESCE((
	SELECT json_agg(json_build_object('id', t.id, 'name', t.name, 'slug', t.slug) ORDER BY t.name)
	FROM app.post_tags pt JOIN app.tags t ON t.id = pt.tag_id
	WHERE pt.post_id = p.id), '[]'::json)`

const adminPostColumns = `p.id, p.slug, p.title, p.excerpt, p.body_markdown, p.body_html, p.cover_media_id, m.storage_path,
	p.status, p.published_at, p.has_promotion, ` + adminTagsJSON + `, ` + isVisibleExpr + `, p.created_at, p.updated_at`

func scanAdminPost(row pgx.Row) (*model.AdminPost, error) {
	var p model.AdminPost
	err := row.Scan(&p.ID, &p.Slug, &p.Title, &p.Excerpt, &p.BodyMarkdown, &p.BodyHTML, &p.CoverMediaID, &p.CoverPath,
		&p.Status, &p.PublishedAt, &p.HasPromotion, &p.Tags, &p.IsVisible, &p.CreatedAt, &p.UpdatedAt)
	return &p, err
}

// ListAdmin は記事を更新日時の新しい順に返す。status が空なら全ステータス。
func (r *AdminPostRepository) ListAdmin(ctx context.Context, status string, limit, offset int) ([]model.AdminPost, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM app.posts p WHERE ($1 = '' OR p.status = $1)`, status).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admin posts: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT `+adminPostColumns+`
		FROM app.posts p LEFT JOIN app.media m ON m.id = p.cover_media_id
		WHERE ($1 = '' OR p.status = $1)
		ORDER BY
		  -- 予約中で絞り込んだときは公開予定日時の早い順、それ以外は更新日時の新しい順（設計/03 A-02）
		  CASE WHEN $1 = 'scheduled' THEN p.published_at END ASC,
		  p.updated_at DESC, p.id
		LIMIT $2 OFFSET $3`, status, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin posts: %w", err)
	}
	posts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.AdminPost, error) {
		p, err := scanAdminPost(row)
		if err != nil {
			return model.AdminPost{}, err
		}
		return *p, nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("scan admin posts: %w", err)
	}
	return posts, total, nil
}

// GetAdmin は記事を返す（全ステータス）。なければ ErrNotFound。
func (r *AdminPostRepository) GetAdmin(ctx context.Context, id string) (*model.AdminPost, error) {
	p, err := scanAdminPost(r.pool.QueryRow(ctx, `
		SELECT `+adminPostColumns+`
		FROM app.posts p LEFT JOIN app.media m ON m.id = p.cover_media_id
		WHERE p.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get admin post: %w", err)
	}
	return p, nil
}

// GetState は記事のステータスに関わる値を返す。なければ ErrNotFound。
func (r *AdminPostRepository) GetState(ctx context.Context, id string) (*model.PostState, error) {
	return getState(ctx, r.pool, id, false)
}

func getState(ctx context.Context, q Querier, id string, forUpdate bool) (*model.PostState, error) {
	sql := `SELECT p.id, p.slug, p.status, p.published_at, ` + isVisibleExpr + `, p.updated_at FROM app.posts p WHERE p.id = $1`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	var s model.PostState
	err := q.QueryRow(ctx, sql, id).Scan(&s.ID, &s.Slug, &s.Status, &s.PublishedAt, &s.IsVisible, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get post state: %w", err)
	}
	return &s, nil
}

// CountExistingTags は存在するタグの数を返す（tag_ids の確認用）。
func (r *AdminPostRepository) CountExistingTags(ctx context.Context, ids []string) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var n int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM app.tags WHERE id = ANY($1::uuid[])`, ids).Scan(&n); err != nil {
		return 0, fmt.Errorf("count tags: %w", err)
	}
	return n, nil
}

// MediaExists は画像が存在するかを返す。
func (r *AdminPostRepository) MediaExists(ctx context.Context, id string) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app.media WHERE id = $1)`, id).Scan(&ok); err != nil {
		return false, fmt.Errorf("media exists: %w", err)
	}
	return ok, nil
}

// Create は記事とタグを 1 トランザクションで保存する。slug が重複していれば ErrConflict。
func (r *AdminPostRepository) Create(ctx context.Context, authorID string, w model.PostWrite) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO app.posts (author_id, slug, title, excerpt, body_markdown, body_html, cover_media_id, status, published_at, has_promotion)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
			authorID, w.Slug, w.Title, w.Excerpt, w.BodyMarkdown, w.BodyHTML, w.CoverMediaID, w.Status, w.PublishedAt, w.HasPromotion,
		).Scan(&id); err != nil {
			return err
		}
		return replaceTags(ctx, tx, id, w.TagIDs)
	})
	if isUniqueViolation(err) {
		return "", ErrConflict
	}
	if err != nil {
		return "", fmt.Errorf("create post: %w", err)
	}
	return id, nil
}

// Update は楽観ロック（updated_at の一致）つきで記事を更新し、タグを置き換える。
// build は更新前の状態から保存する値を作る（遷移の確認や公開日時の引き継ぎ）。
// 更新前の状態を返す（キャッシュの再検証に使う）。updated_at が違えば ErrStale、slug の重複は ErrConflict。
func (r *AdminPostRepository) Update(ctx context.Context, id string, expected time.Time,
	build func(before *model.PostState) (model.PostWrite, error)) (*model.PostState, error) {
	var before *model.PostState
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		if before, err = getState(ctx, tx, id, true); err != nil {
			return err
		}
		if !before.UpdatedAt.Equal(expected) {
			return ErrStale
		}
		w, err := build(before)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE app.posts SET slug = $2, title = $3, excerpt = $4, body_markdown = $5, body_html = $6,
			  cover_media_id = $7, status = $8, published_at = $9, has_promotion = $10
			WHERE id = $1`,
			id, w.Slug, w.Title, w.Excerpt, w.BodyMarkdown, w.BodyHTML, w.CoverMediaID, w.Status, w.PublishedAt, w.HasPromotion,
		); err != nil {
			return err
		}
		return replaceTags(ctx, tx, id, w.TagIDs)
	})
	if isUniqueViolation(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	return before, nil
}

// ChangeStatus は楽観ロックつきでステータスと公開日時を変更する。decide は変更前の状態から新しい公開日時を決める。
func (r *AdminPostRepository) ChangeStatus(ctx context.Context, id string, expected time.Time,
	decide func(before *model.PostState) (status string, publishedAt *time.Time, err error)) (before, after *model.PostState, err error) {
	err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		var err error
		if before, err = getState(ctx, tx, id, true); err != nil {
			return err
		}
		if !before.UpdatedAt.Equal(expected) {
			return ErrStale
		}
		status, publishedAt, err := decide(before)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE app.posts SET status = $2, published_at = $3 WHERE id = $1`, id, status, publishedAt); err != nil {
			return err
		}
		after, err = getState(ctx, tx, id, false)
		return err
	})
	return before, after, err
}

// Delete は記事を削除し、削除前の状態を返す。なければ ErrNotFound。
func (r *AdminPostRepository) Delete(ctx context.Context, id string) (*model.PostState, error) {
	var s model.PostState
	err := r.pool.QueryRow(ctx, `
		DELETE FROM app.posts p WHERE p.id = $1
		RETURNING p.id, p.slug, p.status, p.published_at, `+isVisibleExpr+`, p.updated_at`, id,
	).Scan(&s.ID, &s.Slug, &s.Status, &s.PublishedAt, &s.IsVisible, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("delete post: %w", err)
	}
	return &s, nil
}

func replaceTags(ctx context.Context, tx pgx.Tx, postID string, tagIDs []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM app.post_tags WHERE post_id = $1`, postID); err != nil {
		return err
	}
	if len(tagIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO app.post_tags (post_id, tag_id) SELECT $1, unnest($2::uuid[]) ON CONFLICT DO NOTHING`, postID, tagIDs)
	return err
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
