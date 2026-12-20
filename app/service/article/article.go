package article

import (
	"context"
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	repo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
	"strings"
	"unicode/utf8"
)

type Service struct{ repo *repo.Repository }

func New(r *repo.Repository) *Service { return &Service{repo: r} }

func (s *Service) Get(ctx context.Context, id int) (*model.Article, error) {
	if id < 1 {
		return nil, exception.ErrValidation
	}
	return s.repo.Get(ctx, id)
}
func (s *Service) List(ctx context.Context, q validation.List) ([]model.Article, int64, error) {
	if err := q.Validate(); err != nil {
		return nil, 0, err
	}
	return s.repo.List(ctx, q)
}
func (s *Service) Save(ctx context.Context, id int, name string) (*model.Article, error) {
	name = strings.TrimSpace(name)
	if id < 0 || name == "" || utf8.RuneCountInString(name) > 150 || strings.ContainsRune(name, 0) {
		return nil, exception.ErrValidation
	}
	return s.repo.Save(ctx, id, name)
}
func (s *Service) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return exception.ErrValidation
	}
	return s.repo.Delete(ctx, id)
}
