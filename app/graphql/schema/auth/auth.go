package authSchema

import (
	"strconv"

	"github.com/tnurhidayah24/testing-golang-migration/app/context"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	authResolver "github.com/tnurhidayah24/testing-golang-migration/app/graphql/resolver/auth"
	authTypeDef "github.com/tnurhidayah24/testing-golang-migration/app/graphql/type-def/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/service/auth"

	"github.com/graphql-go/graphql"
)

func MeSchema() *graphql.Field {
	return &graphql.Field{
		Type:        authTypeDef.CurrentUser,
		Description: "ID dan role pengguna dari sesi aktif.",
		Resolve: func(p graphql.ResolveParams) (any, error) {
			user, ok := auth.CurrentUser(p.Context)
			if !ok {
				return nil, exception.ErrUnauthorized
			}
			return map[string]any{"id": strconv.FormatUint(user.UserID, 10), "role": user.Role}, nil
		},
	}
}

func LoginSchema() *graphql.Field {
	return &graphql.Field{
		Type:        authTypeDef.Tokens,
		Description: "Membuat sesi dengan email dan password.",
		Args: graphql.FieldConfigArgument{
			"input": {Type: graphql.NewNonNull(authTypeDef.LoginInput)},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			r := p.Context.Value(context.AuthResolverKey).(*authResolver.Resolver)
			input := p.Args["input"].(map[string]any)
			return r.Login(p.Context, input["email"].(string), input["password"].(string))
		},
	}
}

func RefreshTokenSchema() *graphql.Field {
	return &graphql.Field{
		Type:        authTypeDef.Tokens,
		Description: "Menukar refresh token sekali pakai dengan pasangan token baru.",
		Args: graphql.FieldConfigArgument{
			"refresh_token": {Type: authTypeDef.RequiredString},
		},
		Resolve: func(p graphql.ResolveParams) (any, error) {
			r := p.Context.Value(context.AuthResolverKey).(*authResolver.Resolver)
			return r.Refresh(p.Context, p.Args["refresh_token"].(string))
		},
	}
}

func LogoutSchema() *graphql.Field {
	return &graphql.Field{
		Type:        authTypeDef.Logout,
		Description: "Mencabut sesi yang sedang digunakan.",
		Resolve: func(p graphql.ResolveParams) (any, error) {
			r := p.Context.Value(context.AuthResolverKey).(*authResolver.Resolver)
			return r.Logout(p.Context)
		},
	}
}
