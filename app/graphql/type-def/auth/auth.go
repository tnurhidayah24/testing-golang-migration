package auth

import "github.com/graphql-go/graphql"

var RequiredString = graphql.NewNonNull(graphql.String)
var CurrentUser = graphql.NewObject(graphql.ObjectConfig{Name: "CurrentUser", Fields: graphql.Fields{
	"id":   {Type: graphql.NewNonNull(graphql.ID)},
	"role": {Type: RequiredString},
}})
var LoginInput = graphql.NewInputObject(graphql.InputObjectConfig{Name: "LoginInput", Fields: graphql.InputObjectConfigFieldMap{
	"email":    {Type: RequiredString},
	"password": {Type: RequiredString},
}})
var Tokens = graphql.NewObject(graphql.ObjectConfig{Name: "Tokens", Fields: graphql.Fields{
	"access_token":  {Type: RequiredString},
	"refresh_token": {Type: RequiredString},
	"expires_in":    {Type: graphql.NewNonNull(graphql.Int)},
}})
var Logout = graphql.NewObject(graphql.ObjectConfig{Name: "LogoutResult", Fields: graphql.Fields{
	"success": {Type: graphql.NewNonNull(graphql.Boolean)},
}})
