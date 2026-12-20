package migration

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"

	"gorm.io/gorm"
)

// ValidateFiles checks the embedded plan without opening a database.
func ValidateFiles() error {
	_, err := discover(files)
	return err
}

func Run(db *gorm.DB, command string, out io.Writer) error {
	plan, err := discover(files)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	return run(pool, plan, command, out)
}

func run(pool *sql.DB, plan []step, command string, out io.Writer) (err error) {
	ctx := context.Background()
	conn, err := pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Pin the same session across commits. Never return a locked connection to the pool.
	discard := func() { _ = conn.Raw(func(any) error { return driver.ErrBadConn }) }
	if _, err = conn.ExecContext(ctx, "SELECT pg_advisory_lock(70702001)"); err != nil {
		discard()
		return err
	}
	defer func() {
		var released bool
		e := conn.QueryRowContext(ctx, "SELECT pg_advisory_unlock(70702001)").Scan(&released)
		if e != nil || !released {
			discard()
			err = errors.Join(err, errors.New("migration lock release failed"), e)
		}
	}()
	state, err := history(ctx, conn, plan)
	if err != nil {
		return err
	}
	n := state.applied
	switch command {
	case "status", "dry-run", "validate":
		if state.needsUpgrade {
			fmt.Fprintln(out, "History initialization/upgrade pending (migrate up)")
		}
		for i, s := range plan {
			state := "pending"
			if i < n {
				state = "applied"
			}
			if command == "status" {
				fmt.Fprintf(out, "%03d %s %s %s\n", s.version, s.module, s.name, state)
			}
			if command == "dry-run" && i >= n {
				p := s.up
				b, err := files.ReadFile(p)
				if err != nil {
					return err
				}
				fmt.Fprintf(out, "-- %s\n%s\n", p, b)
			}
		}
		if command == "validate" {
			fmt.Fprintf(out, "Valid migrations: %d applied, %d pending\n", n, len(plan)-n)
		}
	case "check":
		if state.needsUpgrade || n != len(plan) {
			return errors.New("pending migrations or history upgrade: run migrate up")
		}
	case "down":
		if state.needsUpgrade {
			return errors.New("run migrate up before rollback")
		}
		if n == 0 {
			return errors.New("no applied migrations")
		}
		if state.protected {
			return errors.New("rollback disabled for data adopted from migration 001")
		}
		return execute(ctx, conn, plan[n-1], true)
	case "up":
		if state.needsUpgrade {
			if err := upgrade(ctx, conn, plan, state); err != nil {
				return err
			}
		}
		for _, s := range plan[n:] {
			if err := execute(ctx, conn, s, false); err != nil {
				return err
			}
		}
	default:
		return errors.New("usage: migrate up | down | status | validate | dry-run | check")
	}
	return nil
}
