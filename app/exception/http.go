package exception

import (
	"encoding/json"
	"net/http"

	"github.com/graphql-go/graphql/gqlerrors"
)

func FromGraphQL(item gqlerrors.FormattedError) error {
	if len(item.Path) == 0 {
		return ErrValidation
	}
	if located, ok := item.OriginalError().(*gqlerrors.Error); ok && located.OriginalError != nil {
		return located.OriginalError
	}
	return ErrInternal
}

func Write(w http.ResponseWriter, err error) {
	e := Public(err)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if e.Status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if e.Status == 429 {
		w.Header().Set("Retry-After", "60")
	}
	w.WriteHeader(e.Status)
	json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{
		"message": e.Message, "extensions": map[string]any{"code": e.Code, "status": e.Status},
	}}})
}
