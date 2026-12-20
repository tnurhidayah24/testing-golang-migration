package generator

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlanAndRegistration(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"go.mod", "app/database/migration/modules/README.md", "app/graphql/schema/root-query.go", "app/graphql/schema/root-mutation.go", "app/graphql/schema/root-schema.go", "app/database/seeder/seeder.go"} {
		b, err := os.ReadFile(filepath.Join("..", "..", name))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"../escape", "invalid-name", "func", "testing", "reference", "auth", "",
		"public", "information_schema", "pg_catalog", "pg_toast", "pg_custom"} {
		if Generate(root, bad, false, io.Discard) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if err := Generate(root, "sample_book", true, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "app/service")); !os.IsNotExist(err) {
		t.Fatal("dry-run modified files")
	}
	for _, name := range []string{"sample_book", "sample_author"} {
		if err := Generate(root, name, false, io.Discard); err != nil {
			t.Fatal(err)
		}
		table := `"` + name + `".mod_` + name
		for file, want := range map[string][]string{
			"migration/modules/" + name + "/*_create_" + name + ".up.sql":   {`CREATE SCHEMA IF NOT EXISTS "` + name + `";`, "CREATE TABLE " + table + " ("},
			"migration/modules/" + name + "/*_create_" + name + ".down.sql": {"DROP TABLE IF EXISTS " + table + " RESTRICT;", `DROP SCHEMA IF EXISTS "` + name + `" RESTRICT;`},
			"models/" + name + "/" + name + ".go":                           {`return "` + name + ".mod_" + name + `"`},
			"repo/" + name + "/" + name + ".go":                             {".Table(model.", "{}.TableName())"},
			"seeder/seed_" + name + ".go":                                   {"tx.Table(row.TableName())"},
		} {
			files, err := filepath.Glob(filepath.Join(root, "app/database", file))
			if err != nil || len(files) != 1 {
				t.Fatalf("%s: matches %v, error %v", file, files, err)
			}
			data, err := os.ReadFile(files[0])
			if err != nil {
				t.Fatal(err)
			}
			for _, fragment := range want {
				if !strings.Contains(string(data), fragment) {
					t.Errorf("%s missing %q", file, fragment)
				}
			}
		}
	}
	path := filepath.Join(root, "app/graphql/schema/root-mutation.go")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"createSampleBook", "deleteSampleAuthor"} {
		if !strings.Contains(string(before), field) {
			t.Fatal("missing field", field)
		}
	}
	if Generate(root, "sample_book", false, io.Discard) == nil {
		t.Fatal("duplicate accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(before) {
		t.Fatal("duplicate modified registry")
	}
}
