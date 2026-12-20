package article

import "github.com/graphql-go/graphql"

var CategoryInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "ArticleCategoryInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"slug": {Type: graphql.NewNonNull(graphql.String)},
		"name": {Type: graphql.NewNonNull(graphql.String)},
	},
})

func WriteCategory(update bool) graphql.FieldConfigArgument {
	args := graphql.FieldConfigArgument{"input": {Type: graphql.NewNonNull(CategoryInput)}}
	if update {
		args["id"] = ID()["id"]
	}
	return args
}
