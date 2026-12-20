package article

import "github.com/graphql-go/graphql"

var Input = graphql.NewInputObject(graphql.InputObjectConfig{
	Name:   "ArticleInput",
	Fields: graphql.InputObjectConfigFieldMap{"name": {Type: graphql.NewNonNull(graphql.String)}},
})

func ID() graphql.FieldConfigArgument {
	return graphql.FieldConfigArgument{"id": {Type: graphql.NewNonNull(graphql.Int)}}
}
func Write(update bool) graphql.FieldConfigArgument {
	args := graphql.FieldConfigArgument{"input": {Type: graphql.NewNonNull(Input)}}
	if update {
		args["id"] = ID()["id"]
	}
	return args
}
