package generator

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tnurhidayah24/testing-golang-migration/app/config"
	"github.com/tnurhidayah24/testing-golang-migration/app/database/migration"
	"github.com/tnurhidayah24/testing-golang-migration/app/utils"
	"gorm.io/gorm"
)

// Diff builds a short-lived Go entry point so GORM sees the actual model types
// (including imported and embedded fields) without a handwritten registry.
func Diff(args []string) error {
	dry := len(args) > 0 && args[len(args)-1] == "--dry-run"
	if dry {
		args = args[:len(args)-1]
	}
	module := ""
	if len(args) > 1 || len(args) == 1 && !migration.ValidModule(args[0]) {
		return errors.New("usage: migrate diff [module] [--dry-run]")
	}
	if len(args) == 1 {
		module = args[0]
	}
	src, err := modelProgram(module, dry)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp("", "migration-models-*.go")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(src)
	if e := errors.Join(err, file.Close()); e != nil {
		return e
	}
	cmd := exec.Command("go", "run", file.Name())
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func modelProgram(module string, dry bool) (string, error) {
	cmd := exec.Command("go", "list", "-json", "./app/generator", "./app/database/models/...")
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return "", err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var imports, models strings.Builder
	fmt.Fprintln(&imports, "package main\nimport (\n\"fmt\"\n\"os\"")
	ordinal := 0
	for dec.More() {
		var pkg struct {
			Dir, ImportPath string
			GoFiles         []string
		}
		if err := dec.Decode(&pkg); err != nil {
			return "", err
		}
		if strings.HasSuffix(pkg.ImportPath, "/app/generator") {
			fmt.Fprintf(&imports, "gen %q\n", pkg.ImportPath)
			continue
		}
		group := filepath.Base(pkg.Dir)
		if group == "references" {
			group = "reference"
		}
		if module != "" && module != group {
			continue
		}
		names, err := modelNames(pkg.Dir, pkg.GoFiles)
		if err != nil {
			return "", err
		}
		if len(names) == 0 {
			continue
		}
		ordinal++
		fmt.Fprintf(&imports, "m%d %q\n", ordinal, pkg.ImportPath)
		for _, name := range names {
			fmt.Fprintf(&models, "{Module:%q,Value:&m%d.%s{}},\n", group, ordinal, name)
		}
	}
	if ordinal == 0 {
		return "", errors.New("no model structs found for requested module")
	}
	return fmt.Sprintf("%s)\nfunc main(){if err:=gen.DiffModels([]gen.Model{\n%s},%t);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}", imports.String(), models.String(), dry), nil
}

// Include explicit TableName receivers and conventional structs with an ID.
// Views and DTOs without a TableName or primary key are ignored.
func modelNames(dir string, files []string) ([]string, error) {
	names := map[string]bool{}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil || d.Name.Name != "TableName" {
					continue
				}
				expr := d.Recv.List[0].Type
				if p, ok := expr.(*ast.StarExpr); ok {
					expr = p.X
				}
				if id, ok := expr.(*ast.Ident); ok && id.IsExported() {
					names[id.Name] = true
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					typ, ok := spec.(*ast.TypeSpec)
					if !ok || !typ.Name.IsExported() || typ.TypeParams != nil || strings.HasSuffix(typ.Name.Name, "View") {
						continue
					}
					st, ok := typ.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, field := range st.Fields.List {
						if len(field.Names) == 1 && field.Names[0].Name == "ID" {
							names[typ.Name.Name] = true
						}
					}
				}
			}
		}
	}
	result := []string{}
	for name := range names {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

type Model struct {
	Module string
	Value  any
}

func DiffModels(models []Model, dry bool) error {
	cfg, err := config.LoadDatabase()
	if err != nil {
		return err
	}
	db, err := utils.ConnectDB(cfg)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := migration.Run(db, "check", io.Discard); err != nil {
		return err
	}
	return planDiff(db, models, dry, ".", os.Stdout)
}

func planDiff(db *gorm.DB, models []Model, dry bool, root string, out io.Writer) error {
	plans := map[string]*sqlPlan{}
	seen := map[string]bool{}
	err := db.Transaction(func(tx *gorm.DB) error {
		for _, m := range models {
			if !migration.ValidModule(m.Module) {
				return fmt.Errorf("invalid schema %q", m.Module)
			}
			stmt := &gorm.Statement{DB: tx}
			if err := stmt.Parse(m.Value); err != nil {
				return err
			}
			table := strings.TrimPrefix(stmt.Schema.Table, m.Module+".")
			full := m.Module + "." + table
			if seen[full] || !validName(table) {
				return fmt.Errorf("invalid or duplicate table %q", full)
			}
			seen[full] = true
			if plans[m.Module] == nil {
				plans[m.Module] = &sqlPlan{}
				var exists bool
				if err := tx.Raw("SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_namespace WHERE nspname=?)", m.Module).Scan(&exists).Error; err != nil {
					return err
				}
				if !exists {
					plans[m.Module].add("CREATE SCHEMA "+quote(m.Module), "DROP SCHEMA "+quote(m.Module)+" RESTRICT")
				}
			}
			if err := plans[m.Module].compare(tx, m.Module, table, stmt.Schema); err != nil {
				return fmt.Errorf("%s: %w", full, err)
			}
		}
		return nil
	}, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	var modules []string
	for module, p := range plans {
		if len(p.up) > 0 || len(p.constraints) > 0 {
			modules = append(modules, module)
		}
	}
	sort.Strings(modules)
	if len(modules) == 0 {
		fmt.Fprintln(out, "No supported model changes")
		return nil
	}
	var changes []change
	now, err := nextVersion(root)
	if err != nil {
		return err
	}
	for _, module := range modules {
		up, down := plans[module].sql()
		pair, err := migrationPair(root, module, "model_diff", up, down, now)
		if err != nil {
			return err
		}
		changes = append(changes, pair...)
		now = now.Add(time.Second)
	}
	return writePairs(changes, dry, out)
}
