package article

import (
	"context"
	"strings"

	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
)

func (s *Service) ListCategories(ctx context.Context) ([]model.Category, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) SaveCategory(ctx context.Context, id int, slug, name string) (*model.Category, error) {
	slug = strings.TrimSpace(strings.ToLower(slug))
	name = strings.TrimSpace(name)
	if id < 0 || !validText(slug, 100, false) || !validText(name, 100, false) {
		return nil, exception.ErrValidation
	}
	return s.repo.SaveCategory(ctx, id, slug, name)
}

func (s *Service) DeleteCategory(ctx context.Context, id int) error {
	if id < 1 {
		return exception.ErrValidation
	}
	return s.repo.DeleteCategory(ctx, id)
}
