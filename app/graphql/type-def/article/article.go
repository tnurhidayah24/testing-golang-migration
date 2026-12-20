package article

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/graphql/pagination"
)

var Translation = graphql.NewObject(graphql.ObjectConfig{
	Name: "ArticleTranslation",
	Fields: graphql.Fields{
		"id":         {Type: graphql.Int},
		"article_id": {Type: graphql.Int},
		"locale":     {Type: graphql.String},
		"slug":       {Type: graphql.String},
		"title":      {Type: graphql.String},
		"excerpt":    {Type: graphql.String},
		"content":    {Type: graphql.String},
	},
})

var Item = graphql.NewObject(graphql.ObjectConfig{
	Name: "Article",
	Fields: graphql.Fields{
		"id":           {Type: graphql.Int},
		"name":         {Type: graphql.String},
		"status":       {Type: graphql.String},
		"published_at": {Type: graphql.DateTime},
		"categories":   {Type: graphql.NewList(Category)},
		"translations": {Type: graphql.NewList(Translation)},
	},
})

var Page = pagination.PageType("Article", Item)
