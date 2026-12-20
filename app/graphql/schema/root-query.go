package schema

import (
	"github.com/tnurhidayah24/testing-golang-migration/app/context"
	authSchema "github.com/tnurhidayah24/testing-golang-migration/app/graphql/schema/auth"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access, features modules) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"me":                 middleware.Auth(authSchema.MeSchema()),
		"view_article":       middleware.Auth(features.Article.Get()),
		"article_page":       middleware.Public(features.Article.Page()),
		"article_categories": middleware.Auth(features.Article.Categories()),
		// generate:queries
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
