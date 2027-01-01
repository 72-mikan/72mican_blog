package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// ListAdmin はすべてのタグを記事数（全ステータス）つきで名前順に返す（API-M06）。
func (r *TagRepository) ListAdmin(ctx context.Context) ([]model.AdminTagWithCount, error) {
	rows, err := r.q.Query(ctx, `
		SELECT t.id, t.name, t.slug, count(pt.post_id)::int, t.created_at, t.updated_at
		FROM app.tags t LEFT JOIN app.post_tags pt ON pt.tag_id = t.id
		GROUP BY t.id ORDER BY t.name`)
	if err != nil {
		return nil, fmt.Errorf("list admin tags: %w", err)
	}
	tags, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.AdminTagWithCount, error) {
		var t model.AdminTagWithCount
		err := row.Scan(&t.ID, &t.Name, &t.Slug, &t.PostCount, &t.CreatedAt, &t.UpdatedAt)
		return t, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan admin tags: %w", err)
	}
	return tags, nil
}

// Create はタグを作る。名前か slug が重複していれば ErrConflict。
func (r *TagRepository) Create(ctx context.Context, name, slug string) (*model.AdminTag, error) {
	t := model.AdminTag{Name: name, Slug: slug}
	err := r.q.QueryRow(ctx, `INSERT INTO app.tags (name, slug) VALUES ($1, $2) RETURNING id`, name, slug).Scan(&t.ID)
	if isUniqueViolation(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, fmt.Errorf("create tag: %w", err)
	}
	return &t, nil
}

// Update はタグを更新する。なければ ErrNotFound、重複は ErrConflict。
func (r *TagRepository) Update(ctx context.Context, id, name, slug string) (*model.AdminTag, error) {
	t := model.AdminTag{ID: id, Name: name, Slug: slug}
	var got string
	err := r.q.QueryRow(ctx, `UPDATE app.tags SET name = $2, slug = $3 WHERE id = $1 RETURNING id`, id, name, slug).Scan(&got)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if isUniqueViolation(err) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, fmt.Errorf("update tag: %w", err)
	}
	return &t, nil
}

// Delete はタグを削除する（記事との紐づけも消える）。なければ ErrNotFound。
func (r *TagRepository) Delete(ctx context.Context, id string) error {
	var got string
	err := r.q.QueryRow(ctx, `DELETE FROM app.tags WHERE id = $1 RETURNING id`, id).Scan(&got)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	return nil
}
