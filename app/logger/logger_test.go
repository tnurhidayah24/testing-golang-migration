package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func runTestRequest(t *testing.T, headers []string) (string, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	defer slog.SetDefault(prev)

	r := gin.New()
	r.Use(Requests)
	r.GET("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	for _, h := range headers {
		req.Header.Add(requestIDHeader, h)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("invalid log json: %v (raw=%q)", err, buf.String())
	}
	return w.Header().Get(requestIDHeader), entry
}

func TestRequests_ValidIncomingID(t *testing.T) {
	const incoming = "gw-req_123ABC"
	got, entry := runTestRequest(t, []string{incoming})
	if got != incoming {
		t.Fatalf("expected header %q, got %q", incoming, got)
	}
	if entry["request_id"] != incoming {
		t.Fatalf("expected log request_id %q, got %v", incoming, entry["request_id"])
	}
}

func TestRequests_GeneratesWhenMissingOrInvalid(t *testing.T) {
	cases := []struct {
		name    string
		headers []string
	}{
		{"missing", nil},
		{"empty", []string{""}},
		{"too_long", []string{strings.Repeat("a", maxRequestIDLength+1)}},
		{"invalid_chars", []string{"bad id\nwith-newline"}},
		{"duplicate_headers", []string{"first-id", "second-id"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, entry := runTestRequest(t, tc.headers)
			if len(got) != 32 || !isValidRequestID(got) {
				t.Fatalf("expected generated 32-char hex request id, got %q", got)
			}
			if entry["request_id"] != got {
				t.Fatalf("expected log request_id %q to match header, got %v", got, entry["request_id"])
			}
		})
	}
}
