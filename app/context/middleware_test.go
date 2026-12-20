package context

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/graphql-go/graphql"
	"github.com/tnurhidayah24/testing-golang-migration/app/config"
)

func TestGraphQLPrepareCtx(t *testing.T) {
	type requestKey struct{}
	access := NewAccess()
	field := &graphql.Field{Type: graphql.Int, Resolve: func(p graphql.ResolveParams) (any, error) {
		n, _ := p.Context.Value(requestKey{}).(int)
		return n, nil
	}}
	query := graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"probe": access.Public(field), "private": access.Auth(field),
	}}
	schema, err := graphql.NewSchema(graphql.SchemaConfig{Query: graphql.NewObject(query)})
	if err != nil {
		t.Fatal(err)
	}
	policies := access.Policies(query, graphql.ObjectConfig{Fields: graphql.Fields{}})
	cfg := config.API{RequestLimit: 10, QueryTimeout: time.Second}
	calls := 0
	prepare := func(ctx context.Context) context.Context {
		if _, ok := ctx.Deadline(); !ok {
			t.Error("missing query deadline")
		}
		calls++
		return context.WithValue(ctx, requestKey{}, calls)
	}
	check := func(h http.Handler, field string, status int, want string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"query":"query { `+field+` }"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status || !strings.Contains(w.Body.String(), want) {
			t.Fatalf("%s: HTTP %d %s", field, w.Code, w.Body.String())
		}
	}
	handler := GraphQL(schema, policies, prepare, nil, nil, cfg)
	check(handler, "private", http.StatusUnauthorized, "")
	check(handler, "probe", http.StatusOK, `"probe":1`)
	check(handler, "probe", http.StatusOK, `"probe":2`)
	check(GraphQL(schema, policies, nil, nil, nil, cfg), "probe", http.StatusOK, `"probe":0`)
}
