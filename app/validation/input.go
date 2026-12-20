package validation

import (
	"encoding/base64"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"
)

func Email(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if len(s) > 254 || err != nil || a.Address != s || strings.ContainsRune(s, 0) {
		return "", exception.ErrValidation
	}
	return s, nil
}
func Password(p []byte) bool { return len(p) >= 15 && len(p) <= 256 }
func Refresh(s string) bool {
	b, err := base64.RawURLEncoding.Strict().DecodeString(s)
	return len(s) == 43 && err == nil && len(b) == 32
}
func Role(s string) bool { return s != "" && len(s) <= 64 && !strings.ContainsAny(s, "\x00\r\n") }

type List struct {
	Page, Limit, TypeID int
	Search, Sort, Order string
}

func (q List) Validate(extraSortFields ...string) error {
	if q.Page < 1 || q.Page > 1000000 || q.Limit < 1 || q.Limit > 100 || q.TypeID < 0 || utf8.RuneCountInString(q.Search) > 100 || strings.ContainsRune(q.Search, 0) {
		return exception.ErrValidation
	}
	switch q.Sort {
	case "id", "name", "created_at":
	default:
		if !slices.Contains(extraSortFields, q.Sort) {
			return exception.ErrValidation
		}
	}
	if q.Order != "ASC" && q.Order != "DESC" {
		return exception.ErrValidation
	}
	return nil
}
