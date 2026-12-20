package article

import "github.com/graphql-go/graphql"

var Category = graphql.NewObject(graphql.ObjectConfig{
	Name: "ArticleCategory",
	Fields: graphql.Fields{
		"id":   {Type: graphql.Int},
		"slug": {Type: graphql.String},
		"name": {Type: graphql.String},
	},
})
