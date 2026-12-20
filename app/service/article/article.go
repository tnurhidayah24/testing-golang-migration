package article

import (
	"context"
	"strings"
	"unicode/utf8"

	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/article"
	repo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
)

type Service struct{ repo *repo.Repository }

type TranslationInput struct {
	Locale  string
	Slug    string
	Title   string
	Excerpt string
	Content string
}

type WriteInput struct {
	ID              int
	Name            string
	Status          string
	HasStatus       bool
	CategoryIDs     []int
	HasCategoryIDs  bool
	Translations    []TranslationInput
	HasTranslations bool
}

func New(r *repo.Repository) *Service { return &Service{repo: r} }

func validText(s string, maxLen int, allowEmpty bool) bool {
	if strings.ContainsRune(s, 0) {
		return false
	}
	n := utf8.RuneCountInString(s)
	if !allowEmpty && n == 0 {
		return false
	}
	return maxLen <= 0 || n <= maxLen
}

func validStatus(status string) bool {
	switch status {
	case "draft", "published", "archived":
		return true
	default:
		return false
	}
}

func validLocale(locale string) bool {
	switch locale {
	case "id", "en":
		return true
	default:
		return false
	}
}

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

func (s *Service) Save(ctx context.Context, in WriteInput) (*model.Article, error) {
	name := strings.TrimSpace(in.Name)
	if in.ID < 0 || !validText(name, 150, false) {
		return nil, exception.ErrValidation
	}

	params := repo.SaveParams{
		ID:              in.ID,
		Name:            name,
		HasStatus:       in.HasStatus,
		HasCategoryIDs:  in.HasCategoryIDs,
		HasTranslations: in.HasTranslations,
	}

	if in.HasStatus {
		status := strings.TrimSpace(strings.ToLower(in.Status))
		if !validStatus(status) {
			return nil, exception.ErrValidation
		}
		params.Status = status
	}

	if in.HasCategoryIDs {
		seen := make(map[int]struct{}, len(in.CategoryIDs))
		ids := make([]int, 0, len(in.CategoryIDs))
		for _, id := range in.CategoryIDs {
			if id < 1 {
				return nil, exception.ErrValidation
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
		params.CategoryIDs = ids
	}

	if in.HasTranslations {
		seenLocales := make(map[string]struct{}, len(in.Translations))
		translations := make([]repo.TranslationParams, 0, len(in.Translations))
		for _, t := range in.Translations {
			locale := strings.TrimSpace(strings.ToLower(t.Locale))
			slug := strings.TrimSpace(strings.ToLower(t.Slug))
			title := strings.TrimSpace(t.Title)
			excerpt := strings.TrimSpace(t.Excerpt)
			content := strings.TrimSpace(t.Content)
			if !validLocale(locale) {
				return nil, exception.ErrValidation
			}
			if _, dup := seenLocales[locale]; dup {
				return nil, exception.ErrValidation
			}
			seenLocales[locale] = struct{}{}
			if !validText(slug, 180, false) || !validText(title, 200, false) || !validText(excerpt, 0, true) || !validText(content, 0, true) {
				return nil, exception.ErrValidation
			}
			translations = append(translations, repo.TranslationParams{
				Locale:  locale,
				Slug:    slug,
				Title:   title,
				Excerpt: excerpt,
				Content: content,
			})
		}
		params.Translations = translations
	}

	return s.repo.Save(ctx, params)
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return exception.ErrValidation
	}
	return s.repo.Delete(ctx, id)
}
