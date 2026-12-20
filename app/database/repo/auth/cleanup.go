package auth

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// DeleteInactiveBatch serializes deletes across replicas. The transaction
// releases its advisory lock on commit, rollback or connection loss.
func (r *Repository) DeleteInactiveBatch(ctx context.Context, cutoff time.Time, limit int) (int64, bool, error) {
	var locked bool
	var deleted int64
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw("SELECT pg_try_advisory_xact_lock(70702002)").Scan(&locked).Error; err != nil || !locked {
			return err
		}
		// Keep all token hashes for surviving sessions, including used tokens.
		result := tx.Exec(`
			WITH candidates AS (
				SELECT id FROM auth.sessions
				WHERE expires_at <= ? OR revoked_at <= ?
				ORDER BY expires_at, id
				LIMIT ? FOR UPDATE SKIP LOCKED
			)
			DELETE FROM auth.sessions AS s USING candidates AS c WHERE s.id = c.id`,
			cutoff, cutoff, limit)
		deleted = result.RowsAffected
		return result.Error
	})
	if err != nil {
		return 0, false, err
	}
	return deleted, locked, nil
}
