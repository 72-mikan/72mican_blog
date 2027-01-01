package model

import "time"

// AdminTag は管理画面で扱うタグ（ID つき）。
type AdminTag struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// AdminPost は管理画面で扱う記事（全ステータス）。
type AdminPost struct {
	ID           string
	Slug         string
	Title        string
	Excerpt      string
	BodyMarkdown string
	BodyHTML     string
	CoverMediaID *string
	CoverPath    *string
	Status       string
	PublishedAt  *time.Time
	HasPromotion bool
	Tags         []AdminTag
	IsVisible    bool // 公開側に表示されているか
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// AdminTagWithCount は記事数（全ステータス）つきのタグ。
type AdminTagWithCount struct {
	AdminTag
	PostCount int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PostWrite は記事の作成・更新で保存する値（service が検証・計算した後の値）。
type PostWrite struct {
	Slug         string
	Title        string
	Excerpt      string
	BodyMarkdown string
	BodyHTML     string
	CoverMediaID *string
	Status       string
	PublishedAt  *time.Time
	HasPromotion bool
	TagIDs       []string
}

// PostState は記事のステータスに関わる値（ステータス変更の前後の比較に使う）。
type PostState struct {
	ID          string
	Slug        string
	Status      string
	PublishedAt *time.Time
	IsVisible   bool
	UpdatedAt   time.Time
}
