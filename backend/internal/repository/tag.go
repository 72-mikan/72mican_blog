package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
)

// TagRepository はタグの SQL。
type TagRepository struct{ q Querier }

// NewTagRepository は TagRepository を作る。
func NewTagRepository(q Querier) *TagRepository { return &TagRepository{q: q} }

// ListPublicWithCounts は公開記事が 1 件以上あるタグを、公開記事数つきで名前順に返す（API-P03）。
// 下書きにだけ付いたタグは出さない（公開前の記事の話題を推測されないように）。
func (r *TagRepository) ListPublicWithCounts(ctx context.Context) ([]model.TagWithCount, error) {
	rows, err := r.q.Query(ctx, `
		SELECT t.name, t.slug, count(*)::int
		FROM app.tags t
		JOIN app.post_tags pt ON pt.tag_id = t.id
		JOIN app.posts p ON p.id = pt.post_id
		WHERE `+visibleCondition+`
		GROUP BY t.id
		ORDER BY t.name`)
	if err != nil {
		return nil, fmt.Errorf("list public tags: %w", err)
	}
	tags, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.TagWithCount, error) {
		var t model.TagWithCount
		err := row.Scan(&t.Name, &t.Slug, &t.PostCount)
		return t, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan public tags: %w", err)
	}
	return tags, nil
}
