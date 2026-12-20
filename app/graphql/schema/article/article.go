package article

import (
	"github.com/graphql-go/graphql"
	repo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/article"
	input "github.com/tnurhidayah24/testing-golang-migration/app/graphql/input/article"
	"github.com/tnurhidayah24/testing-golang-migration/app/graphql/pagination"
	resolver "github.com/tnurhidayah24/testing-golang-migration/app/graphql/resolver/article"
	types "github.com/tnurhidayah24/testing-golang-migration/app/graphql/type-def/article"
	service "github.com/tnurhidayah24/testing-golang-migration/app/service/article"
	"gorm.io/gorm"
)

type Fields struct{ r *resolver.Resolver }

func New(db *gorm.DB) *Fields { return &Fields{r: resolver.New(service.New(repo.New(db)))} }

func (f *Fields) Get() *graphql.Field {
	return &graphql.Field{Type: types.Item, Args: input.ID(), Resolve: f.r.Get}
}
func (f *Fields) Page() *graphql.Field {
	return &graphql.Field{Type: types.Page, Args: pagination.Arguments(10), Resolve: f.r.Page}
}
func (f *Fields) Create() *graphql.Field {
	return &graphql.Field{Type: types.Item, Args: input.Write(false), Resolve: f.r.Save}
}
func (f *Fields) Update() *graphql.Field {
	return &graphql.Field{Type: types.Item, Args: input.Write(true), Resolve: f.r.Save}
}
func (f *Fields) Delete() *graphql.Field {
	return &graphql.Field{Type: graphql.Boolean, Args: input.ID(), Resolve: f.r.Delete}
}
