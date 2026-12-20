package jobs

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tnurhidayah24/testing-golang-migration/app/config"
)

func TestSessionCleanup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cfg := config.SessionCleanup{Interval: time.Hour, Retention: 24 * time.Hour, BatchSize: 10}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		calls := 0
		cleanup := func(ctx context.Context, retention time.Duration, size int) (int64, error) {
			calls++
			if retention != cfg.Retention || size != cfg.BatchSize {
				t.Error("incorrect cleanup settings")
			}
			if calls == 1 {
				return 0, errors.New("temporary failure")
			}
			<-ctx.Done()
			return 0, ctx.Err()
		}
		RunSessionCleanup(ctx, cfg, cleanup)
		cfg.Enabled = true
		go RunSessionCleanup(ctx, cfg, cleanup)
		synctest.Wait()
		if calls != 0 {
			t.Fatal("unexpected cleanup on startup")
		}
		time.Sleep(2*cfg.Interval + time.Second)
		synctest.Wait()
		if calls != 2 {
			t.Fatalf("expected retry on next tick, got %d calls", calls)
		}
		cancel()
		synctest.Wait()
	})
}
