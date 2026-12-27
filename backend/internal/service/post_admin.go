package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/72-mikan/72mican_blog/backend/internal/markdown"
	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
)

// 記事の管理のエラー。
var (
	ErrConflict = errors.New("conflict")       // slug の重複
	ErrStale    = errors.New("stale")          // 楽観ロックの失敗（別の場所で更新済み）
	ErrBadMove  = errors.New("bad transition") // 許されないステータスの遷移
)

// FieldError は入力値のエラー（項目ごと）。
type FieldError struct {
	Field   string
	Message string
}

// InvalidInputError は入力値のエラーの一覧。
type InvalidInputError struct{ Fields []FieldError }

func (e *InvalidInputError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for _, f := range e.Fields {
		parts = append(parts, f.Field+": "+f.Message)
	}
	return "invalid input: " + strings.Join(parts, ", ")
}

func invalid(field, msg string) error {
	return &InvalidInputError{Fields: []FieldError{{Field: field, Message: msg}}}
}

// SlugPattern は記事・タグの slug の形式（設計/05）。
var SlugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const maxTagsPerPost = 10

// allowedMoves はステータスの遷移（設計/01 §3.3 の状態遷移図）。同じステータスへの変更は scheduled（予約日の変更）だけ。
var allowedMoves = map[string][]string{
	model.StatusDraft:     {model.StatusPublished, model.StatusScheduled},
	model.StatusScheduled: {model.StatusDraft, model.StatusScheduled, model.StatusPublished},
	model.StatusPublished: {model.StatusPrivate, model.StatusDraft},
	model.StatusPrivate:   {model.StatusPublished, model.StatusScheduled, model.StatusDraft},
}

// CanMove はステータスの遷移が許されるかを返す。
func CanMove(from, to string) bool {
	for _, s := range allowedMoves[from] {
		if s == to {
			return true
		}
	}
	return false
}

type adminPostRepo interface {
	ListAdmin(ctx context.Context, status string, limit, offset int) ([]model.AdminPost, int, error)
	GetAdmin(ctx context.Context, id string) (*model.AdminPost, error)
	CountExistingTags(ctx context.Context, ids []string) (int, error)
	MediaExists(ctx context.Context, id string) (bool, error)
	Create(ctx context.Context, authorID string, w model.PostWrite) (string, error)
	Update(ctx context.Context, id string, expected time.Time, build func(*model.PostState) (model.PostWrite, error)) (*model.PostState, error)
	ChangeStatus(ctx context.Context, id string, expected time.Time,
		decide func(*model.PostState) (string, *time.Time, error)) (*model.PostState, *model.PostState, error)
	Delete(ctx context.Context, id string) (*model.PostState, error)
}

// AdminPostService は管理画面の記事のロジック（設計/06 API-M01〜M05・M14）。
type AdminPostService struct {
	repo        adminPostRepo
	renderer    *markdown.Renderer
	publishHour int
	publishMin  int
	loc         *time.Location
	now         func() time.Time
}

// JST は予約日の解釈に使うタイムゾーン。
var JST = time.FixedZone("Asia/Tokyo", 9*60*60)

// NewAdminPostService は AdminPostService を作る。publishTime は予約の公開時刻（HH:MM、JST）。
func NewAdminPostService(repo adminPostRepo, renderer *markdown.Renderer, publishTime string, now func() time.Time) (*AdminPostService, error) {
	t, err := time.Parse("15:04", publishTime)
	if err != nil {
		return nil, fmt.Errorf("publish time: %w", err)
	}
	return &AdminPostService{repo: repo, renderer: renderer, publishHour: t.Hour(), publishMin: t.Minute(), loc: JST, now: now}, nil
}

// PostInput は記事の作成・更新の入力。
type PostInput struct {
	Title         string
	Slug          string
	Excerpt       string
	BodyMarkdown  string
	CoverMediaID  *string
	Status        string
	PublishedAt   *time.Time
	ScheduledDate *string // YYYY-MM-DD（JST）
	HasPromotion  bool
	TagIDs        []string
}

// List は記事の一覧を返す。
func (s *AdminPostService) List(ctx context.Context, status string, p Page) ([]model.AdminPost, PageMeta, error) {
	if status != "" && allowedMoves[status] == nil {
		return nil, PageMeta{}, invalid("status", "ステータスが正しくありません")
	}
	posts, total, err := s.repo.ListAdmin(ctx, status, p.PerPage, (p.Page-1)*p.PerPage)
	if err != nil {
		return nil, PageMeta{}, err
	}
	return posts, PageMeta{Page: p.Page, PerPage: p.PerPage, Total: total, TotalPages: (total + p.PerPage - 1) / p.PerPage}, nil
}

// Get は記事を返す。
func (s *AdminPostService) Get(ctx context.Context, id string) (*model.AdminPost, error) {
	p, err := s.repo.GetAdmin(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	return p, err
}

// Create は記事を作る（API-M03）。
func (s *AdminPostService) Create(ctx context.Context, authorID string, in PostInput) (*model.AdminPost, error) {
	if in.Status == model.StatusPrivate {
		return nil, invalid("status", "作成時に非公開は選べません")
	}
	w, err := s.prepare(ctx, in)
	if err != nil {
		return nil, err
	}
	if w.PublishedAt, err = s.publishedAtFor(in, nil); err != nil {
		return nil, err
	}
	id, err := s.repo.Create(ctx, authorID, w)
	if errors.Is(err, repository.ErrConflict) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	return s.repo.GetAdmin(ctx, id)
}

// Update は記事を更新する（API-M04）。更新前の状態も返す（旧 slug・表示されていたか）。
func (s *AdminPostService) Update(ctx context.Context, id string, in PostInput, expected time.Time) (*model.AdminPost, *model.PostState, error) {
	w, err := s.prepare(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	before, err := s.repo.Update(ctx, id, expected, func(before *model.PostState) (model.PostWrite, error) {
		if in.Status != before.Status && !CanMove(before.Status, in.Status) {
			return w, ErrBadMove
		}
		pa, err := s.publishedAtFor(in, before)
		w.PublishedAt = pa
		return w, err
	})
	if err != nil {
		return nil, nil, s.mapWriteError(err)
	}
	p, err := s.repo.GetAdmin(ctx, id)
	return p, before, err
}

// StatusInput はステータス変更の入力（API-M14）。
type StatusInput struct {
	Status        string
	PublishedAt   *time.Time
	ScheduledDate *string
	UpdatedAt     time.Time
}

// ChangeStatus はステータスだけを変更する（API-M14）。
func (s *AdminPostService) ChangeStatus(ctx context.Context, id string, in StatusInput) (before, after *model.PostState, err error) {
	if allowedMoves[in.Status] == nil {
		return nil, nil, invalid("status", "ステータスが正しくありません")
	}
	before, after, err = s.repo.ChangeStatus(ctx, id, in.UpdatedAt, func(b *model.PostState) (string, *time.Time, error) {
		if !CanMove(b.Status, in.Status) {
			return "", nil, ErrBadMove
		}
		switch in.Status {
		case model.StatusPublished:
			if in.PublishedAt != nil {
				return in.Status, utc(in.PublishedAt), nil
			}
			if b.PublishedAt != nil { // 非公開からの再公開では元の日時を引き継ぐ
				return in.Status, b.PublishedAt, nil
			}
			now := s.now().UTC()
			return in.Status, &now, nil
		case model.StatusScheduled:
			t, err := s.scheduledAt(in.ScheduledDate)
			return in.Status, t, err
		default: // private / draft は公開日時を変えない
			return in.Status, b.PublishedAt, nil
		}
	})
	if err != nil {
		return nil, nil, s.mapWriteError(err)
	}
	return before, after, nil
}

// Delete は記事を削除し、削除前の状態を返す（API-M05）。
func (s *AdminPostService) Delete(ctx context.Context, id string) (*model.PostState, error) {
	st, err := s.repo.Delete(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrNotFound
	}
	return st, err
}

// prepare は入力を検証し、本文を HTML に変換する（公開日時以外の保存する値を作る）。
func (s *AdminPostService) prepare(ctx context.Context, in PostInput) (model.PostWrite, error) {
	var fields []FieldError
	add := func(f, m string) { fields = append(fields, FieldError{Field: f, Message: m}) }

	title := strings.TrimSpace(in.Title)
	if n := utf8.RuneCountInString(title); n < 1 || n > 200 {
		add("title", "1〜200 文字で入力してください")
	}
	if len(in.Slug) > 200 || !SlugPattern.MatchString(in.Slug) {
		add("slug", "半角英小文字・数字・ハイフンで入力してください（200 文字以内）")
	}
	excerpt := strings.TrimSpace(in.Excerpt)
	if utf8.RuneCountInString(excerpt) > 300 {
		add("excerpt", "300 文字以内で入力してください")
	}
	if utf8.RuneCountInString(in.BodyMarkdown) > markdown.MaxLength {
		add("body_markdown", fmt.Sprintf("%d 文字以内で入力してください", markdown.MaxLength))
	}
	if allowedMoves[in.Status] == nil {
		add("status", "ステータスが正しくありません")
	}
	tagIDs := dedupe(in.TagIDs)
	if len(tagIDs) > maxTagsPerPost {
		add("tag_ids", fmt.Sprintf("タグは %d 個までです", maxTagsPerPost))
	}
	if len(fields) > 0 {
		return model.PostWrite{}, &InvalidInputError{Fields: fields}
	}

	if n, err := s.repo.CountExistingTags(ctx, tagIDs); err != nil {
		return model.PostWrite{}, err
	} else if n != len(tagIDs) {
		return model.PostWrite{}, invalid("tag_ids", "存在しないタグが含まれています")
	}
	if in.CoverMediaID != nil {
		if ok, err := s.repo.MediaExists(ctx, *in.CoverMediaID); err != nil {
			return model.PostWrite{}, err
		} else if !ok {
			return model.PostWrite{}, invalid("cover_media_id", "画像が見つかりません")
		}
	}

	html, err := s.renderer.Render(in.BodyMarkdown)
	if err != nil {
		return model.PostWrite{}, err
	}
	if excerpt == "" {
		excerpt = markdown.Excerpt(in.BodyMarkdown, markdown.ExcerptLength)
	}
	return model.PostWrite{
		Slug: in.Slug, Title: title, Excerpt: excerpt, BodyMarkdown: in.BodyMarkdown, BodyHTML: html,
		CoverMediaID: in.CoverMediaID, Status: in.Status, HasPromotion: in.HasPromotion, TagIDs: tagIDs,
	}, nil
}

// publishedAtFor は保存する公開日時を決める（設計/06 API-M03 の published_at・scheduled_date のルール）。
// before は更新前の状態（作成時は nil）。
func (s *AdminPostService) publishedAtFor(in PostInput, before *model.PostState) (*time.Time, error) {
	if in.Status == model.StatusScheduled {
		return s.scheduledAt(in.ScheduledDate)
	}
	if in.PublishedAt != nil {
		return utc(in.PublishedAt), nil
	}
	if before != nil && before.PublishedAt != nil {
		return before.PublishedAt, nil // 指定がなければ保存済みの日時を引き継ぐ
	}
	if in.Status == model.StatusPublished {
		now := s.now().UTC()
		return &now, nil
	}
	return nil, nil
}

// scheduledAt は予約日（JST の日付）を「その日の公開時刻」の UTC にする。現在より後でなければエラー。
func (s *AdminPostService) scheduledAt(date *string) (*time.Time, error) {
	if date == nil || *date == "" {
		return nil, invalid("scheduled_date", "予約日を指定してください")
	}
	d, err := time.ParseInLocation("2006-01-02", *date, s.loc)
	if err != nil {
		return nil, invalid("scheduled_date", "YYYY-MM-DD の形式で指定してください")
	}
	t := time.Date(d.Year(), d.Month(), d.Day(), s.publishHour, s.publishMin, 0, 0, s.loc).UTC()
	if !t.After(s.now()) {
		return nil, invalid("scheduled_date", "公開時刻を過ぎた日は選べません。翌日以降を指定してください")
	}
	return &t, nil
}

func (s *AdminPostService) mapWriteError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrStale):
		return ErrStale
	case errors.Is(err, repository.ErrConflict):
		return ErrConflict
	}
	return err
}

// ScheduledDateOf は予約中の記事の予約日（JST の日付）を返す。
func ScheduledDateOf(status string, publishedAt *time.Time) *string {
	if status != model.StatusScheduled || publishedAt == nil {
		return nil
	}
	d := publishedAt.In(JST).Format("2006-01-02")
	return &d
}

func utc(t *time.Time) *time.Time {
	u := t.UTC()
	return &u
}

func dedupe(ids []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
