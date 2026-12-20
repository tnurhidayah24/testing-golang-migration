package article

import "github.com/graphql-go/graphql"

var TranslationInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "ArticleTranslationInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"locale":  {Type: graphql.NewNonNull(graphql.String)},
		"slug":    {Type: graphql.NewNonNull(graphql.String)},
		"title":   {Type: graphql.NewNonNull(graphql.String)},
		"excerpt": {Type: graphql.String},
		"content": {Type: graphql.String},
	},
})

var Input = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "ArticleInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"name":         {Type: graphql.NewNonNull(graphql.String)},
		"status":       {Type: graphql.String},
		"category_ids": {Type: graphql.NewList(graphql.NewNonNull(graphql.Int))},
		"translations": {Type: graphql.NewList(graphql.NewNonNull(TranslationInput))},
	},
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
