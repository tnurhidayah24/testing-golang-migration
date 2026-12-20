package context

import (
	"strings"

	"github.com/graphql-go/graphql"
)

type rule struct {
	public bool
	role   string
}

// Access collects rules while building one schema. Copy each field so the
// same resolver can be exposed under different names with separate policies.
type Access struct {
	fields map[*graphql.Field]rule
}

func NewAccess() *Access {
	return &Access{fields: make(map[*graphql.Field]rule)}
}

func (a *Access) bind(field *graphql.Field, policy rule) *graphql.Field {
	copyField := *field
	a.fields[&copyField] = policy
	return &copyField
}

func (a *Access) Public(field *graphql.Field) *graphql.Field {
	return a.bind(field, rule{public: true})
}

func (a *Access) Auth(field *graphql.Field) *graphql.Field {
	return a.bind(field, rule{})
}

func (a *Access) Role(role string, field *graphql.Field) *graphql.Field {
	if role == "" || strings.TrimSpace(role) != role {
		panic("invalid GraphQL role")
	}
	return a.bind(field, rule{role: role})
}

type operationKey struct {
	kind string
	name string
}

type Policies map[operationKey]rule

func (a *Access) Policies(query, mutation graphql.ObjectConfig) Policies {
	policies := make(Policies)
	for kind, root := range map[string]graphql.ObjectConfig{"query": query, "mutation": mutation} {
		for name, field := range root.Fields.(graphql.Fields) {
			// An unwrapped field gets the zero rule, which requires authentication.
			policies[operationKey{kind, name}] = a.fields[field]
		}
	}
	return policies
}
