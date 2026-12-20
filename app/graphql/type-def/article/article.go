package article

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/graphql/pagination"
)

var Item = graphql.NewObject(graphql.ObjectConfig{Name: "Article", Fields: graphql.Fields{
	"id":   {Type: graphql.Int},
	"name": {Type: graphql.String},
}})
var Page = pagination.PageType("Article", Item)
