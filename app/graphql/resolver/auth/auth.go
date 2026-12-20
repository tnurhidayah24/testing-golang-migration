package auth

import (
	"context"
	service "github.com/tnurhidayah24/testing-golang-migration/app/service/auth"
)

type Resolver struct{ service *service.Service }

func New(s *service.Service) *Resolver { return &Resolver{service: s} }

func tokenResult(tokens *service.Tokens, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return map[string]any{"access_token": tokens.AccessToken, "refresh_token": tokens.RefreshToken, "expires_in": tokens.ExpiresIn}, nil
}
func (r *Resolver) Login(ctx context.Context, email, password string) (any, error) {
	return tokenResult(r.service.Login(ctx, email, password))
}
func (r *Resolver) Refresh(ctx context.Context, token string) (any, error) {
	return tokenResult(r.service.Refresh(ctx, token))
}
func (r *Resolver) Logout(ctx context.Context) (any, error) {
	if err := r.service.Logout(ctx); err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}
