package migration

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed modules
var files embed.FS

const layout = "20060102150405"

type step struct {
	version        int64
	module, name   string
	up             string
	down, checksum string
}

var identifier = regexp.MustCompile("^[a-z][a-z0-9]*(_[a-z0-9]+)*$")
var filename = regexp.MustCompile("^([0-9]{14})_(.+)[.](up|down)[.]sql$")

func ValidModule(name string) bool {
	return len(name) <= 40 && identifier.MatchString(name) && name != "public" && name != "information_schema" && !strings.HasPrefix(name, "pg_")
}

func discover(src fs.FS) ([]step, error) {
	modules, err := fs.Sub(src, "modules")
	if err != nil {
		return nil, err
	}
	steps, err := scan(modules)
	if err != nil {
		return nil, err
	}
	for i := range steps {
		if err := fingerprint(src, &steps[i]); err != nil {
			return nil, err
		}
	}
	return steps, nil
}

// scan accepts exactly one up/down pair per global timestamp.
func scan(modules fs.FS) ([]step, error) {
	versions := map[int64]*step{}
	err := fs.WalkDir(modules, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(p), ".sql") {
			return nil
		}
		module := path.Dir(p)
		parts := filename.FindStringSubmatch(path.Base(p))
		if !ValidModule(module) || parts == nil || !identifier.MatchString(parts[2]) || len(parts[2]) > 100 {
			return fmt.Errorf("invalid migration path %s", p)
		}
		if _, err := time.Parse(layout, parts[1]); err != nil || parts[1][0] == '0' {
			return fmt.Errorf("invalid UTC timestamp in %s", p)
		}
		v, _ := strconv.ParseInt(parts[1], 10, 64)
		s := versions[v]
		if s == nil {
			s = &step{version: v, module: module, name: parts[2]}
			versions[v] = s
		}
		if s.module != module || s.name != parts[2] {
			return fmt.Errorf("duplicate migration version %d: %s and %s", v, s.module+"/"+s.name, p)
		}
		if parts[3] == "up" {
			s.up = "modules/" + p
		} else {
			s.down = "modules/" + p
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	var steps []step
	for _, s := range versions {
		if s.up == "" || s.down == "" {
			return nil, fmt.Errorf("migration %d requires both up and down files", s.version)
		}
		steps = append(steps, *s)
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].version < steps[j].version })
	return steps, nil
}

func Prefix(module, name string, t time.Time) (string, error) {
	if !ValidModule(module) || !identifier.MatchString(name) || len(name) > 100 || t.Year() > 9999 {
		return "", fmt.Errorf("invalid migration module, description or timestamp: %s/%s", module, name)
	}
	return path.Join(module, t.UTC().Format(layout)+"_"+name), nil
}

// NextVersion includes files created after the CLI was built.
func NextVersion(modules fs.FS, now time.Time) (time.Time, error) {
	steps, err := scan(modules)
	if err != nil {
		return time.Time{}, err
	}
	t := now.UTC().Truncate(time.Second)
	if n := len(steps); n > 0 {
		last, _ := time.Parse(layout, strconv.FormatInt(steps[n-1].version, 10))
		if !t.After(last) {
			t = last.Add(time.Second)
		}
	}
	return t, nil
}
