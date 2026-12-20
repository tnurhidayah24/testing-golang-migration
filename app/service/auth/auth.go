package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"github.com/tnurhidayah24/testing-golang-migration/app/validation"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/tnurhidayah24/testing-golang-migration/app/config"
	model "github.com/tnurhidayah24/testing-golang-migration/app/database/models/auth"
	repo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"golang.org/x/crypto/argon2"
)

const issuer = "golang-migration"
const audience = "graphql"

type Service struct {
	repo *repo.Repository
	cfg  config.Auth
}
type sessionKey struct{}

type Principal struct {
	UserID    uint64
	Role      string
	SessionID string
}

func CurrentUser(ctx context.Context) (Principal, bool) {
	user, ok := ctx.Value(sessionKey{}).(Principal)
	return user, ok
}

func New(r *repo.Repository, cfg config.Auth) *Service { return &Service{repo: r, cfg: cfg} }

type Tokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

func SetRole(ctx context.Context, r *repo.Repository, email, role string) error {
	email, err := validation.Email(email)
	role = strings.TrimSpace(role)
	if err != nil || !validation.Role(role) {
		return exception.ErrValidation
	}
	return r.SetRole(ctx, email, role)
}

func randomToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
func digest(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:])
}
func passwordHash(password, salt []byte) []byte {
	return argon2.IDKey(password, salt, 2, 19*1024, 1, 32)
}

func CreateUser(ctx context.Context, r *repo.Repository, email string, password []byte) error {
	email, err := validation.Email(email)
	if err != nil || !validation.Password(password) {
		return errors.New("enter a valid email and a password of 15-256 bytes")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	return r.CreateUser(ctx, &model.User{Email: email, Salt: salt, PasswordHash: passwordHash(password, salt)})
}

func (a *Service) Login(ctx context.Context, email, password string) (*Tokens, error) {
	email, err := validation.Email(email)
	if err != nil || !validation.Password([]byte(password)) {
		return nil, exception.ErrCredentials
	}
	user, err := a.repo.User(ctx, email)
	if err != nil && !errors.Is(err, exception.ErrNotFound) {
		return nil, err
	}
	if err != nil {
		user.Salt = make([]byte, 16)
	}
	hash := passwordHash([]byte(password), user.Salt)
	if err != nil || subtle.ConstantTimeCompare(hash, user.PasswordHash) != 1 {
		return nil, exception.ErrCredentials
	}
	id, err := randomToken()
	if err != nil {
		return nil, err
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	s := model.Session{ID: id, UserID: user.ID, ExpiresAt: time.Now().Add(a.cfg.SessionTTL)}
	if err := a.repo.Start(ctx, s, digest(refresh)); err != nil {
		return nil, err
	}
	return a.tokens(s, refresh)
}

func (a *Service) Refresh(ctx context.Context, old string) (*Tokens, error) {
	if !validation.Refresh(old) {
		return nil, exception.ErrRefresh
	}
	refresh, err := randomToken()
	if err != nil {
		return nil, err
	}
	s, err := a.repo.Rotate(ctx, digest(old), digest(refresh))
	if err != nil {
		if errors.Is(err, repo.ErrDenied) || errors.Is(err, exception.ErrNotFound) {
			return nil, exception.ErrRefresh
		}
		return nil, err
	}
	return a.tokens(s, refresh)
}

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func (a *Service) tokens(s model.Session, refresh string) (*Tokens, error) {
	now := time.Now().Truncate(time.Second)
	end := now.Add(a.cfg.AccessTTL)
	if s.ExpiresAt.Before(end) {
		end = s.ExpiresAt.Truncate(time.Second)
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{SessionID: s.ID, RegisteredClaims: jwt.RegisteredClaims{
		Subject: strconv.FormatUint(s.UserID, 10), Issuer: issuer, Audience: jwt.ClaimStrings{audience},
		IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(end),
		ID: digest(refresh),
	}}).SignedString(a.cfg.Key)
	if err != nil {
		return nil, err
	}
	return &Tokens{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(end.Sub(now).Seconds())}, nil
}

func (a *Service) Authenticate(ctx context.Context, raw string) (context.Context, error) {
	var c claims
	token, err := jwt.ParseWithClaims(raw, &c, func(*jwt.Token) (any, error) { return a.cfg.Key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithIssuedAt())
	if errors.Is(err, jwt.ErrTokenExpired) && !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
		return nil, exception.ErrExpired
	}
	if err != nil || !token.Valid {
		return nil, exception.ErrToken
	}
	uid, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil || c.SessionID == "" {
		return nil, exception.ErrToken
	}
	role, err := a.repo.ActiveRole(ctx, c.SessionID, uid)
	if err != nil && !errors.Is(err, exception.ErrNotFound) {
		return nil, err
	}
	if err != nil || role == "" {
		return nil, exception.ErrToken
	}
	user := Principal{UserID: uid, Role: role, SessionID: c.SessionID}
	return context.WithValue(ctx, sessionKey{}, user), nil
}

func (a *Service) Logout(ctx context.Context) error {
	user, ok := CurrentUser(ctx)
	if !ok {
		return exception.ErrUnauthorized
	}
	return a.repo.Revoke(ctx, user.SessionID)
}
