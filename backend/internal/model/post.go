// Package model はドメインモデル（設計/07 §2）。
package model

import "time"

// 記事のステータス（設計/05 §4）。
const (
	StatusDraft     = "draft"
	StatusScheduled = "scheduled"
	StatusPublished = "published"
	StatusPrivate   = "private"
)

// TagRef は記事に付いたタグ。
type TagRef struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// PublicPostSummary は公開記事一覧の 1 件。
type PublicPostSummary struct {
	ID           string
	Slug         string
	Title        string
	Excerpt      string
	CoverPath    *string // 画像の保存先のパス（URL にするのは service）
	PublishedAt  time.Time
	HasPromotion bool
	Tags         []TagRef
}

// PublicPostDetail は公開記事の詳細。
type PublicPostDetail struct {
	PublicPostSummary
	BodyHTML          string
	UpdatedAt         time.Time
	AuthorDisplayName string
}

// FeedItem は公開中の記事の slug 一覧の 1 件（API-P05）。
type FeedItem struct {
	Slug        string
	Title       string
	PublishedAt time.Time
	UpdatedAt   time.Time
}

// TagWithCount は公開記事数つきのタグ（API-P03）。
type TagWithCount struct {
	Name      string
	Slug      string
	PostCount int
}
