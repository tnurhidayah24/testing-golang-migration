package schema

import (
	"github.com/tnurhidayah24/testing-golang-migration/app/context"
	authSchema "github.com/tnurhidayah24/testing-golang-migration/app/graphql/schema/auth"

	"github.com/graphql-go/graphql"
)

func initRootMutation(middleware *context.Access, features modules) graphql.ObjectConfig {
	mutationFields := graphql.Fields{
		"login":          middleware.Public(authSchema.LoginSchema()),
		"refreshToken":   middleware.Public(authSchema.RefreshTokenSchema()),
		"logout":         middleware.Auth(authSchema.LogoutSchema()),
		"createArticle":  middleware.Role("admin", features.Article.Create()),
		"updateArticle":  middleware.Role("admin", features.Article.Update()),
		"deleteArticle":  middleware.Role("admin", features.Article.Delete()),
		"createCategory": middleware.Role("admin", features.Article.CreateCategory()),
		"updateCategory": middleware.Role("admin", features.Article.UpdateCategory()),
		"deleteCategory": middleware.Role("admin", features.Article.DeleteCategory()),
		// generate:mutations
	}
	return graphql.ObjectConfig{
		Name:   "Mutation",
		Fields: mutationFields,
	}
}
