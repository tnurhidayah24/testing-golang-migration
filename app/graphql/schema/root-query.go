package schema

import (
	"github.com/tnurhidayah24/testing-golang-migration/app/context"
	authSchema "github.com/tnurhidayah24/testing-golang-migration/app/graphql/schema/auth"

	"github.com/graphql-go/graphql"
)

func initRootQuery(middleware *context.Access, features modules) graphql.ObjectConfig {
	queryFields := graphql.Fields{
		"me": middleware.Auth(authSchema.MeSchema()),
		// generate:queries
	}
	return graphql.ObjectConfig{
		Name:   "Query",
		Fields: queryFields,
	}
}
