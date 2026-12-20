package logger

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	requestIDHeader    = "X-Request-ID"
	maxRequestIDLength = 64
)

func Init() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
}

func isValidRequestID(id string) bool {
	if len(id) == 0 || len(id) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		ch := id[i]
		isAlpha := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
		isDigit := ch >= '0' && ch <= '9'
		if !isAlpha && !isDigit && ch != '-' && ch != '_' {
			return false
		}
	}
	return true
}

func resolveRequestID(values []string) string {
	if len(values) == 1 && isValidRequestID(values[0]) {
		return values[0]
	}
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// Never record headers, URLs, GraphQL documents, variables or response bodies.
func Requests(c *gin.Context) {
	start := time.Now()
	id := resolveRequestID(c.Request.Header.Values(requestIDHeader))
	c.Header(requestIDHeader, id)
	c.Next()
	status := c.Writer.Status()
	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	} else if status >= 400 {
		level = slog.LevelWarn
	}
	slog.Log(c.Request.Context(), level, "http_request", "request_id", id, "method", c.Request.Method, "route", c.FullPath(), "status", status, "duration_ms", time.Since(start).Milliseconds())
}
