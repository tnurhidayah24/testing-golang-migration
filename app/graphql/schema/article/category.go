package article

import (
	"github.com/graphql-go/graphql"
	input "github.com/tnurhidayah24/testing-golang-migration/app/graphql/input/article"
	types "github.com/tnurhidayah24/testing-golang-migration/app/graphql/type-def/article"
)

func (f *Fields) Categories() *graphql.Field {
	return &graphql.Field{Type: graphql.NewList(types.Category), Resolve: f.r.Categories}
}
func (f *Fields) CreateCategory() *graphql.Field {
	return &graphql.Field{Type: types.Category, Args: input.WriteCategory(false), Resolve: f.r.SaveCategory}
}
func (f *Fields) UpdateCategory() *graphql.Field {
	return &graphql.Field{Type: types.Category, Args: input.WriteCategory(true), Resolve: f.r.SaveCategory}
}
func (f *Fields) DeleteCategory() *graphql.Field {
	return &graphql.Field{Type: graphql.Boolean, Args: input.ID(), Resolve: f.r.DeleteCategory}
}
