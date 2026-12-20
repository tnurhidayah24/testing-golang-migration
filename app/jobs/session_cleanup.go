package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/tnurhidayah24/testing-golang-migration/app/config"
)

func RunSessionCleanup(ctx context.Context, cfg config.SessionCleanup, cleanup func(context.Context, time.Duration, int) (int64, error)) {
	if !cfg.Enabled {
		return
	}
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deleted, err := cleanup(ctx, cfg.Retention, cfg.BatchSize)
			if err != nil && ctx.Err() == nil {
				slog.Error("session_cleanup_failed", "sessions_deleted", deleted, "error", err)
			} else {
				slog.Info("session_cleanup", "sessions_deleted", deleted)
			}
		}
	}
}
