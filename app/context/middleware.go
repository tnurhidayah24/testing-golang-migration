package context

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/tnurhidayah24/testing-golang-migration/app/config"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	auth "github.com/tnurhidayah24/testing-golang-migration/app/graphql/resolver/auth"
	authService "github.com/tnurhidayah24/testing-golang-migration/app/service/auth"
)

type resolverKey int

const AuthResolverKey resolverKey = 1

type limits struct {
	mu     sync.Mutex
	reset  time.Time
	counts map[string]int
}

func (l *limits) allow(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.reset) {
		l.reset = now.Add(time.Minute)
		l.counts = make(map[string]int)
	}
	if l.counts[key] >= max || (len(l.counts) >= 8192 && l.counts[key] == 0) {
		return false
	}
	l.counts[key]++
	return true
}

// Playground uses fragments for schema discovery. Keep them out of data queries.
func operation(query string, development bool, policies Policies) (operationKey, rule, bool) {
	doc, err := parser.Parse(parser.ParseParams{Source: query})
	if err != nil {
		return operationKey{}, rule{}, false
	}
	var op *ast.OperationDefinition
	for _, def := range doc.Definitions {
		switch d := def.(type) {
		case *ast.OperationDefinition:
			if op != nil {
				return operationKey{}, rule{}, false
			}
			op = d
		case *ast.FragmentDefinition:
			if !development {
				return operationKey{}, rule{}, false
			}
		default:
			return operationKey{}, rule{}, false
		}
	}
	if op == nil || op.SelectionSet == nil || len(op.SelectionSet.Selections) != 1 {
		return operationKey{}, rule{}, false
	}
	root, ok := op.SelectionSet.Selections[0].(*ast.Field)
	if !ok {
		return operationKey{}, rule{}, false
	}
	// Use the actual field name, never the client-supplied alias or operation name.
	key := operationKey{kind: op.Operation, name: root.Name.Value}
	if key.kind == "query" && (key.name == "__schema" || key.name == "__type" || key.name == "__typename") {
		return key, rule{}, development
	}
	policy, registered := policies[key]
	return key, policy, registered && len(doc.Definitions) == 1 && validSelection(root.SelectionSet, 1)
}

// Bound nested data queries independently of the domain's field names.
func validSelection(set *ast.SelectionSet, depth int) bool {
	if set == nil {
		return true
	}
	if depth > 8 || len(set.Selections) > 64 {
		return false
	}
	for _, selection := range set.Selections {
		field, ok := selection.(*ast.Field)
		if !ok || !validSelection(field.SelectionSet, depth+1) {
			return false
		}
	}
	return true
}

func GraphQL(schema graphql.Schema, policies Policies, prepareCtx func(context.Context) context.Context, authResolver *auth.Resolver, sessions *authService.Service, cfg config.API) http.Handler {
	var limit limits
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !limit.allow("api:"+ip, cfg.RequestLimit) {
			exception.Write(w, exception.ErrRate)
			return
		}
		if r.URL.RawQuery != "" {
			exception.Write(w, exception.ErrValidation)
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
			exception.Write(w, exception.ErrMedia)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var oversized *http.MaxBytesError
			if errors.As(err, &oversized) {
				exception.Write(w, exception.ErrSize)
			} else {
				exception.Write(w, exception.ErrJSON)
			}
			return
		}
		var req struct {
			Query         string
			OperationName string
			Variables     map[string]any
		}
		if json.Unmarshal(body, &req) != nil {
			exception.Write(w, exception.ErrJSON)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), cfg.QueryTimeout)
		defer cancel()
		key, policy, allowed := operation(req.Query, cfg.Development, policies)
		if !allowed {
			exception.Write(w, exception.ErrValidation)
			return
		}
		if key.kind == "mutation" && key.name == "login" {
			if !limit.allow("login:"+ip, cfg.LoginLimit) {
				exception.Write(w, exception.ErrRate)
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				exception.Write(w, exception.ErrRate)
				return
			}
		}
		if !policy.public {
			scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if len(r.Header.Values("Authorization")) != 1 || !ok || !strings.EqualFold(scheme, "Bearer") {
				exception.Write(w, exception.ErrUnauthorized)
				return
			}
			ctx, err = sessions.Authenticate(ctx, raw)
			if err != nil {
				exception.Write(w, err)
				return
			}
			user, ok := authService.CurrentUser(ctx)
			if !ok || (policy.role != "" && user.Role != policy.role) {
				exception.Write(w, exception.ErrForbidden)
				return
			}
		}
		ctx = context.WithValue(ctx, AuthResolverKey, authResolver)
		if prepareCtx != nil {
			ctx = prepareCtx(ctx)
		}
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: req.Query, OperationName: req.OperationName, VariableValues: req.Variables, Context: ctx})
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			exception.Write(w, ctx.Err())
			return
		}
		if len(result.Errors) > 0 {
			exception.Write(w, exception.FromGraphQL(result.Errors[0]))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}
