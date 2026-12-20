package auth

import (
	"context"
	"errors"
	"time"
)

// CleanupSessions keeps a fixed cutoff for the entire run. Only committed
// batches count towards the total, even when a later batch fails.
func (a *Service) CleanupSessions(ctx context.Context, retention time.Duration, batchSize int) (int64, error) {
	if retention <= 0 || batchSize <= 0 {
		return 0, errors.New("invalid session cleanup parameters")
	}
	cutoff := time.Now().Add(-retention)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		batch, cancel := context.WithTimeout(ctx, 30*time.Second)
		n, locked, err := a.repo.DeleteInactiveBatch(batch, cutoff, batchSize)
		cancel()
		if err != nil || !locked {
			return total, err
		}
		total += n
		if n < int64(batchSize) {
			return total, nil
		}
	}
}
