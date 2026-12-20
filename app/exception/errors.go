package exception

import (
	"context"
	"errors"
)

// Only explicitly declared errors may be sent to clients.
type Error struct {
	Code    string
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

var (
	ErrUnauthorized = &Error{"UNAUTHORIZED", 401, "Access token required"}
	ErrCredentials  = &Error{"INVALID_CREDENTIALS", 401, "Email atau password salah."}
	ErrToken        = &Error{"INVALID_TOKEN", 401, "Access token tidak valid."}
	ErrExpired      = &Error{"TOKEN_EXPIRED", 401, "Access token kedaluwarsa."}
	ErrRefresh      = &Error{"INVALID_REFRESH_TOKEN", 401, "Refresh token tidak valid atau sudah digunakan."}
	ErrForbidden    = &Error{"FORBIDDEN", 403, "Akses ditolak."}
	ErrNotFound     = &Error{"NOT_FOUND", 404, "Data tidak ditemukan."}
	ErrConflict     = &Error{"CONFLICT", 409, "Data sudah ada."}
	ErrValidation   = &Error{"VALIDATION_ERROR", 400, "Periksa operasi GraphQL dan variabel input."}
	ErrJSON         = &Error{"INVALID_JSON", 400, "Body JSON tidak valid."}
	ErrSize         = &Error{"PAYLOAD_TOO_LARGE", 413, "Request terlalu besar."}
	ErrMedia        = &Error{"UNSUPPORTED_MEDIA_TYPE", 415, "Gunakan application/json."}
	ErrRate         = &Error{"RATE_LIMITED", 429, "Terlalu banyak permintaan. Coba lagi nanti."}
	ErrTimeout      = &Error{"TIMEOUT", 504, "Waktu permintaan habis."}
	ErrInternal     = &Error{"INTERNAL_SERVER_ERROR", 500, "Terjadi kesalahan pada server."}
)

func Public(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return ErrTimeout
	}
	return ErrInternal
}
