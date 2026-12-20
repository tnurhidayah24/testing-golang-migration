package generator

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/tnurhidayah24/testing-golang-migration/app/database/migration"
)

const migrationDir = "database/migration/modules"

func nextVersion(root string) (time.Time, error) {
	return migration.NextVersion(os.DirFS(filepath.Join(root, "app", migrationDir)), time.Now())
}

func migrationPrefix(root, module, name string) (string, error) {
	t, err := nextVersion(root)
	if err != nil {
		return "", err
	}
	return prefix(module, name, t)
}

func prefix(module, name string, t time.Time) (string, error) {
	if !filepath.IsLocal(module) {
		return "", fmt.Errorf("invalid module %q", module)
	}
	p, err := migration.Prefix(module, name, t)
	return migrationDir + "/" + p, err
}

func Migration(root, module, name string, dry bool, out io.Writer) error {
	t, err := nextVersion(root)
	if err != nil {
		return err
	}
	pair, err := migrationPair(root, module, name, "-- TODO: write forward SQL.\n", "-- TODO: review impact on existing data before writing rollback SQL.\n", t)
	if err != nil {
		return err
	}
	return writePairs(pair, dry, out)
}

func migrationPair(root, module, name, up, down string, t time.Time) ([]change, error) {
	p, err := prefix(module, name, t)
	if err != nil {
		return nil, err
	}
	base := filepath.Join(root, "app", p)
	return []change{{path: base + ".up.sql", after: []byte(up)}, {path: base + ".down.sql", after: []byte(down)}}, nil
}

func writePairs(changes []change, dry bool, out io.Writer) error {
	for _, c := range changes {
		fmt.Fprintln(out, c.path)
		if dry {
			fmt.Fprintln(out, string(c.after))
		}
	}
	if dry {
		return nil
	}
	return apply(changes)
}
