package article

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
)

func (r *Resolver) Categories(p graphql.ResolveParams) (any, error) {
	return r.service.ListCategories(p.Context)
}

func (r *Resolver) SaveCategory(p graphql.ResolveParams) (any, error) {
	id, update := p.Args["id"].(int)
	if update && id < 1 {
		return nil, exception.ErrValidation
	}
	raw := p.Args["input"].(map[string]any)
	return r.service.SaveCategory(p.Context, id, raw["slug"].(string), raw["name"].(string))
}

func (r *Resolver) DeleteCategory(p graphql.ResolveParams) (any, error) {
	err := r.service.DeleteCategory(p.Context, p.Args["id"].(int))
	return err == nil, err
}
