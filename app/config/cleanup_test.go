package config

import (
	"strings"
	"testing"
	"time"
)

func TestCleanupSettings(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, k := range []string{"DB_USER", "DB_PASSWORD", "DB_NAME"} {
		t.Setenv(k, "test")
	}
	t.Setenv("JWT_SECRET", strings.Repeat("ab", 32))
	invalid := map[string]string{
		"SESSION_CLEANUP_ENABLED":    "maybe",
		"SESSION_CLEANUP_INTERVAL":   "0s",
		"SESSION_RETENTION":          "-1h",
		"SESSION_CLEANUP_BATCH_SIZE": "10001",
	}
	for k := range invalid {
		t.Setenv(k, "")
	}
	cfg, err := Load()
	want := SessionCleanup{Enabled: true, Interval: 24 * time.Hour, Retention: 168 * time.Hour, BatchSize: 1000}
	if err != nil || cfg.Cleanup != want {
		t.Fatalf("defaults: %+v, %v", cfg.Cleanup, err)
	}
	for k, v := range invalid {
		t.Setenv(k, v)
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), k) {
			t.Errorf("%s: %v", k, err)
		}
		t.Setenv(k, "")
	}
	t.Setenv("SESSION_CLEANUP_ENABLED", "false")
	if cfg, err := Load(); err != nil || cfg.Cleanup.Enabled {
		t.Fatalf("disable cleanup: %v", err)
	}
}
