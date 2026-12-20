package migration

import (
	"context"
	"database/sql"
	"fmt"
)

// Each version and its history record succeed or roll back together.
func execute(ctx context.Context, conn *sql.Conn, s step, down bool) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	path := s.up
	if down {
		path = s.down
	}
	b, err := files.ReadFile(path)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, string(b)); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if down {
		_, err = tx.ExecContext(ctx, "DELETE FROM public.golang_migrations WHERE version=$1", s.version)
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO public.golang_migrations(version,module,name,checksum) VALUES ($1,$2,$3,$4)", s.version, s.module, s.name, s.checksum)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
