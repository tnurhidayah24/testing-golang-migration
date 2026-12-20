package migration

import (
	"context"
	"database/sql"
	"fmt"
)

// Only the history adapter knows the old numbering. Fresh installs use discovery alone.
var numbered = [...]struct {
	name, checksum string
	end            int
}{
	{"baseline", "79a7b973b9fb652dd51db4cbc4298e8a4dcfe471adf10998b79b0ed20826bf96", 6},
	{"testing_type", "20accabdd0778350127aa6f1b57d1f8bd82cea8602eb90111ae38db1d9ed0fa4", 7},
}

// A changed or reordered target must never be marked applied without executing its SQL.
func verifyMapping(plan []step, count int) error {
	expected := [...]string{
		"9e3b6cd856fba26572cfa64e524573a3c74f78f5a38159cacb03af5c41040bcb",
		"47022b060ec2b094d9185dc7352d11e5044ad9e741e2f6325312126e6c5f3cf5",
		"29ed2d700bb47d0aa6333f0eb7c1bfc054d24aabc8d3332d2404079612a61942",
		"48a96d853f775d8e123230b744fc9923ec2477d40c51f66ad2cc32fedb464163",
		"57e4c096ae4ee541c03ede121d7b2fe27f6d76cdc32df2107f4678a8b89cf656",
		"c622695a8abb92ae4661b83f81608119a7e212a230f0c5782499e919879eb4d5",
		"81db2442322f464648f4b87a650a0618b0aa0ba5a04e5b2c7befe62fd5765e91",
	}
	for i := 0; i < count; i++ {
		if i >= len(plan) || plan[i].checksum != expected[i] {
			return fmt.Errorf("cannot convert numbered history: timestamp migration %d missing or changed", i+1)
		}
	}
	return nil
}

type historyState struct {
	applied, oldCount               int
	needsUpgrade, modern, protected bool
}

func history(ctx context.Context, conn *sql.Conn, plan []step) (historyState, error) {
	var h historyState
	var exists bool
	err := conn.QueryRowContext(ctx, `SELECT to_regclass('public.golang_migrations') IS NOT NULL,
 EXISTS(SELECT 1 FROM pg_attribute WHERE attrelid=to_regclass('public.golang_migrations') AND attname='checksum' AND NOT attisdropped)`).Scan(&exists, &h.modern)
	h.needsUpgrade = !h.modern
	if err != nil || !exists {
		return h, err
	}
	query := "SELECT version,name,'','',false FROM public.golang_migrations"
	if h.modern {
		query = `SELECT version,name,module,checksum,COALESCE((to_jsonb(m)->>'protected')::boolean,false) FROM public.golang_migrations m`
	}
	rows, err := conn.QueryContext(ctx, query+" ORDER BY version")
	if err != nil {
		return h, err
	}
	defer rows.Close()
	for rows.Next() {
		var s step
		if err := rows.Scan(&s.version, &s.name, &s.module, &s.checksum, &h.protected); err != nil {
			return h, err
		}
		if s.version == 1 || s.version == 2 {
			old := numbered[s.version-1]
			if s.version != int64(h.oldCount+1) || s.name != old.name || h.modern && (s.module != "legacy" || s.checksum != old.checksum) {
				return h, fmt.Errorf("incompatible numbered migration %03d: check name, order and checksum", s.version)
			}
			h.needsUpgrade = true
			h.oldCount++
			h.applied = old.end
			continue
		}
		i := h.applied
		if !h.modern || i >= len(plan) || s.version != plan[i].version || s.module != plan[i].module || s.name != plan[i].name {
			return h, fmt.Errorf("migration history diverged at %d (%s), check missing or out-of-order versions", s.version, s.name)
		}
		if s.checksum != plan[i].checksum {
			return h, fmt.Errorf("checksum mismatch at %d (%s)", s.version, s.name)
		}
		h.applied++
	}
	if err := rows.Err(); err != nil {
		return h, err
	}
	if h.oldCount > 0 {
		return h, verifyMapping(plan, numbered[h.oldCount-1].end)
	}
	return h, nil
}

// Convert metadata atomically, leaving later timestamp rows and application data intact.
func upgrade(ctx context.Context, conn *sql.Conn, plan []step, h historyState) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if !h.modern {
		if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS public.golang_migrations (
 version bigint PRIMARY KEY, name text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now());
 ALTER TABLE public.golang_migrations ALTER COLUMN version TYPE bigint,
 ADD COLUMN module text, ADD COLUMN checksum text;`); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "ALTER TABLE public.golang_migrations ADD COLUMN IF NOT EXISTS protected boolean NOT NULL DEFAULT false"); err != nil {
		return err
	}
	start := 0
	for i, old := range numbered[:h.oldCount] {
		for _, s := range plan[start:old.end] {
			result, err := tx.ExecContext(ctx, `INSERT INTO public.golang_migrations(version,module,name,checksum,applied_at,protected)
 SELECT $1,$2,$3,$4,applied_at,$5 FROM public.golang_migrations WHERE version=$6`, s.version, s.module, s.name, s.checksum, i == 0, i+1)
			if err != nil {
				return err
			}
			if n, err := result.RowsAffected(); err != nil || n != 1 {
				return fmt.Errorf("expected one history row for %03d", i+1)
			}
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM public.golang_migrations WHERE version=$1", i+1); err != nil {
			return err
		}
		start = old.end
	}
	if !h.modern {
		if _, err := tx.ExecContext(ctx, "ALTER TABLE public.golang_migrations ALTER COLUMN module SET NOT NULL, ALTER COLUMN checksum SET NOT NULL"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
