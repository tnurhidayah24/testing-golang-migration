package migration

import (
	"testing"
	"testing/fstest"
	"time"
)

func TestEmbeddedPlan(t *testing.T) {
	steps, err := discover(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range steps {
		if s.version < 10000000000000 || s.up == "" || s.down == "" {
			t.Fatalf("invalid timestamp migration: %+v", s)
		}
	}
}

func TestGlobalVersions(t *testing.T) {
	modules := fstest.MapFS{}
	for _, p := range []string{"article/20270102112234_create_article", "stock/20270102112233_add_price"} {
		for _, dir := range []string{"up", "down"} {
			modules[p+"."+dir+".sql"] = &fstest.MapFile{Data: []byte("SELECT 1;")}
		}
	}
	steps, err := scan(modules)
	if err != nil || len(steps) != 2 || steps[0].module != "stock" {
		t.Fatalf("global order: %v %v", steps, err)
	}
	p, err := NextVersion(modules, time.Date(2027, 1, 2, 11, 22, 34, 0, time.UTC))
	if err != nil || p.Format(layout) != "20270102112235" {
		t.Fatalf("next version %s %v", p, err)
	}
	for _, bad := range []string{"public/20270102112235_bad.up.sql", "stock/20270102112234_other.up.sql", "bad.sql", "stock/20270230112235_bad.down.sql", "stock/20270102112235_lone.up.sql"} {
		modules[bad] = &fstest.MapFile{}
		if _, err := scan(modules); err == nil {
			t.Errorf("accepted %s", bad)
		}
		delete(modules, bad)
	}
}

func TestFingerprint(t *testing.T) {
	s := step{up: "up", down: "down"}
	src := fstest.MapFS{"up": {Data: []byte("SELECT 1;\r\n")}, "down": {Data: []byte("SELECT 2;")}}
	hash := func() string {
		t.Helper()
		if err := fingerprint(src, &s); err != nil {
			t.Fatal(err)
		}
		return s.checksum
	}
	original := hash()
	src["up"].Data = []byte("SELECT 1;\n")
	if hash() != original {
		t.Fatal("line endings changed digest")
	}
	src["down"].Data = []byte("SELECT 3;")
	if hash() == original {
		t.Fatal("down change ignored")
	}
	src["up"].Data = []byte("-- TODO")
	if err := fingerprint(src, &s); err == nil {
		t.Fatal("empty scaffold accepted")
	}
}
