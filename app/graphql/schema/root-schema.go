package schema

import (
	"context"

	"github.com/graphql-go/graphql"
	appcontext "github.com/tnurhidayah24/testing-golang-migration/app/context"
	"gorm.io/gorm"
	// generate:imports
)

type modules struct {
	// generate:modules
}

func InitGraphQLSchema(db *gorm.DB) (graphql.Schema, appcontext.Policies, func(context.Context) context.Context, error) {
	features := modules{
		// generate:wire
	}
	var prepareCtx func(context.Context) context.Context
	middleware := appcontext.NewAccess()
	rootQuery := initRootQuery(middleware, features)
	rootMutation := initRootMutation(middleware, features)

	schemaConfig := graphql.SchemaConfig{
		Query:    graphql.NewObject(rootQuery),
		Mutation: graphql.NewObject(rootMutation),
	}
	schema, err := graphql.NewSchema(schemaConfig)
	return schema, middleware.Policies(rootQuery, rootMutation), prepareCtx, err
}
