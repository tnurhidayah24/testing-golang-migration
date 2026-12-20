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
	input := p.Args["input"].(map[string]any)
	return r.service.Save(p.Context, id, input["name"].(string))
}
func (r *Resolver) Delete(p graphql.ResolveParams) (any, error) {
	err := r.service.Delete(p.Context, p.Args["id"].(int))
	return err == nil, err
}
