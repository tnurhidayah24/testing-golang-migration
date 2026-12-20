// Package pagination shares GraphQL list arguments and metadata across modules.
package pagination

import (
	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
)

func Arguments(limit int) graphql.FieldConfigArgument {
	return graphql.FieldConfigArgument{
		"page":       {Type: graphql.Int, DefaultValue: 1},
		"limit":      {Type: graphql.Int, DefaultValue: limit},
		"search":     {Type: graphql.String},
		"sort_by":    {Type: graphql.String, DefaultValue: "id"},
		"sort_order": {Type: graphql.String, DefaultValue: "ASC"},
	}
}

func List(args map[string]any) validation.List {
	var q validation.List
	q.Page, _ = args["page"].(int)
	q.Limit, _ = args["limit"].(int)
	q.Search, _ = args["search"].(string)
	q.Sort, _ = args["sort_by"].(string)
	q.Order, _ = args["sort_order"].(string)
	return q
}

func PageType(name string, item *graphql.Object) *graphql.Object {
	return graphql.NewObject(graphql.ObjectConfig{Name: name + "Page", Fields: graphql.Fields{
		"data":         {Type: graphql.NewList(item)},
		"total_data":   {Type: graphql.Int},
		"total_page":   {Type: graphql.Int},
		"current_page": {Type: graphql.Int},
		"limit":        {Type: graphql.Int},
	}})
}

// Result receives pagination arguments already validated by the service.
func Result(q validation.List, rows any, total int64) map[string]any {
	limit := int64(q.Limit)
	return map[string]any{"data": rows, "total_data": total, "total_page": (total + limit - 1) / limit, "current_page": q.Page, "limit": q.Limit}
}
