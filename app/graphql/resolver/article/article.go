package article

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"github.com/tnurhidayah24/testing-golang-migration/app/graphql/pagination"
	service "github.com/tnurhidayah24/testing-golang-migration/app/service/article"
)

type Resolver struct{ service *service.Service }

func New(s *service.Service) *Resolver { return &Resolver{service: s} }

func (r *Resolver) Get(p graphql.ResolveParams) (any, error) {
	return r.service.Get(p.Context, p.Args["id"].(int))
}

func (r *Resolver) Page(p graphql.ResolveParams) (any, error) {
	q := pagination.List(p.Args)
	rows, total, err := r.service.List(p.Context, q)
	if err != nil {
		return nil, err
	}
	return pagination.Result(q, rows, total), nil
}

func (r *Resolver) Save(p graphql.ResolveParams) (any, error) {
	id, update := p.Args["id"].(int)
	if update && id < 1 {
		return nil, exception.ErrValidation
	}
	raw := p.Args["input"].(map[string]any)
	in := service.WriteInput{
		ID:   id,
		Name: raw["name"].(string),
	}
	if v, ok := raw["status"]; ok && v != nil {
		s, ok := v.(string)
		if !ok {
			return nil, exception.ErrValidation
		}
		in.HasStatus = true
		in.Status = s
	}
	if v, ok := raw["category_ids"]; ok && v != nil {
		items, ok := v.([]any)
		if !ok {
			return nil, exception.ErrValidation
		}
		ids := make([]int, 0, len(items))
		for _, item := range items {
			cid, ok := item.(int)
			if !ok {
				return nil, exception.ErrValidation
			}
			ids = append(ids, cid)
		}
		in.HasCategoryIDs = true
		in.CategoryIDs = ids
	}
	if v, ok := raw["translations"]; ok && v != nil {
		items, ok := v.([]any)
		if !ok {
			return nil, exception.ErrValidation
		}
		translations := make([]service.TranslationInput, 0, len(items))
		for _, item := range items {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, exception.ErrValidation
			}
			t := service.TranslationInput{
				Locale: m["locale"].(string),
				Slug:   m["slug"].(string),
				Title:  m["title"].(string),
			}
			if excerpt, ok := m["excerpt"].(string); ok {
				t.Excerpt = excerpt
			}
			if content, ok := m["content"].(string); ok {
				t.Content = content
			}
			translations = append(translations, t)
		}
		in.HasTranslations = true
		in.Translations = translations
	}
	return r.service.Save(p.Context, in)
}

func (r *Resolver) Delete(p graphql.ResolveParams) (any, error) {
	err := r.service.Delete(p.Context, p.Args["id"].(int))
	return err == nil, err
}
