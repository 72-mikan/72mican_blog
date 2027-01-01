package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/72-mikan/72mican_blog/backend/internal/model"
	"github.com/72-mikan/72mican_blog/backend/internal/repository"
)

type adminTagRepo interface {
	ListAdmin(ctx context.Context) ([]model.AdminTagWithCount, error)
	Create(ctx context.Context, name, slug string) (*model.AdminTag, error)
	Update(ctx context.Context, id, name, slug string) (*model.AdminTag, error)
	Delete(ctx context.Context, id string) error
}

// AdminTagService はタグの管理（API-M06〜M09）。
type AdminTagService struct{ repo adminTagRepo }

// NewAdminTagService は AdminTagService を作る。
func NewAdminTagService(repo adminTagRepo) *AdminTagService { return &AdminTagService{repo: repo} }

// List はタグの一覧を返す。
func (s *AdminTagService) List(ctx context.Context) ([]model.AdminTagWithCount, error) {
	return s.repo.ListAdmin(ctx)
}

// Create はタグを作る。
func (s *AdminTagService) Create(ctx context.Context, name, slug string) (*model.AdminTag, error) {
	name, err := validateTag(name, slug)
	if err != nil {
		return nil, err
	}
	t, err := s.repo.Create(ctx, name, slug)
	if errors.Is(err, repository.ErrConflict) {
		return nil, ErrConflict
	}
	return t, err
}

// Update はタグを更新する。
func (s *AdminTagService) Update(ctx context.Context, id, name, slug string) (*model.AdminTag, error) {
	name, err := validateTag(name, slug)
	if err != nil {
		return nil, err
	}
	t, err := s.repo.Update(ctx, id, name, slug)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return nil, ErrNotFound
	case errors.Is(err, repository.ErrConflict):
		return nil, ErrConflict
	}
	return t, err
}

// Delete はタグを削除する。
func (s *AdminTagService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); errors.Is(err, repository.ErrNotFound) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return nil
}

func validateTag(name, slug string) (string, error) {
	var fields []FieldError
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 50 {
		fields = append(fields, FieldError{Field: "name", Message: "1〜50 文字で入力してください"})
	}
	if len(slug) > 50 || !SlugPattern.MatchString(slug) {
		fields = append(fields, FieldError{Field: "slug", Message: "半角英小文字・数字・ハイフンで入力してください（50 文字以内）"})
	}
	if len(fields) > 0 {
		return "", &InvalidInputError{Fields: fields}
	}
	return name, nil
}
