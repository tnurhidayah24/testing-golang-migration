package generator

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var sqlName = regexp.MustCompile("^[a-z_][a-z0-9_]{0,62}$")

func validName(s string) bool { return sqlName.MatchString(s) }
func quote(s string) string   { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

type sqlPlan struct {
	up, down                     []string
	constraints, dropConstraints []string
}

func (p *sqlPlan) add(up, down string) {
	p.up = append(p.up, up+";")
	p.down = append(p.down, down+";")
}
func (p *sqlPlan) sql() (string, string) {
	down := slices.Concat(p.down, p.dropConstraints)
	slices.Reverse(down)
	return strings.Join(slices.Concat(p.up, p.constraints), "\n") + "\n",
		"-- Review data loss before rollback. Back up affected tables first.\n" + strings.Join(down, "\n") + "\n"
}

func (p *sqlPlan) compare(db *gorm.DB, module, table string, s *schema.Schema) error {
	full := quote(module) + "." + quote(table)
	var exists bool
	if err := db.Raw("SELECT to_regclass(?) IS NOT NULL", full).Scan(&exists).Error; err != nil {
		return err
	}
	columns := map[string]string{}
	if exists {
		var rows []struct{ Name, SQLType string }
		if err := db.Raw("SELECT attname AS name,format_type(atttypid,atttypmod) AS sql_type FROM pg_catalog.pg_attribute WHERE attrelid=to_regclass(?) AND attnum>0 AND NOT attisdropped", full).Scan(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			columns[row.Name] = row.SQLType
		}
	}
	var definitions, pk []string
	added := map[string]bool{}
	for _, name := range s.DBNames {
		f := s.FieldsByDBName[name]
		if f.IgnoreMigration {
			continue
		}
		if !validName(name) {
			return fmt.Errorf("invalid column %q", name)
		}
		if current, ok := columns[name]; ok {
			var before, after int
			if _, err := fmt.Sscanf(current, "character varying(%d)", &before); err == nil {
				if _, err := fmt.Sscanf(db.Dialector.DataTypeOf(f), "varchar(%d)", &after); err == nil && before != after {
					if after < before {
						return fmt.Errorf("use a manual migration to narrow %s", name)
					}
					alter := "ALTER TABLE " + full + " ALTER COLUMN " + quote(name) + " TYPE varchar(%d)"
					p.add(fmt.Sprintf(alter, after), fmt.Sprintf(alter, before))
				}
			}
			continue
		}
		if f.PrimaryKey {
			if exists {
				return fmt.Errorf("use a manual migration for primary key %s", name)
			}
			pk = append(pk, quote(name))
		}
		if f.TagSettings["CHECK"] != "" {
			return fmt.Errorf("use a manual migration for CHECK on %s", name)
		}
		typ := db.Migrator().FullDataTypeOf(f).SQL
		if strings.ContainsAny(typ, ";\r\n") {
			return fmt.Errorf("unsupported definition for %s", name)
		}
		definition := quote(name) + " " + typ
		added[name] = true
		if !exists {
			definitions = append(definitions, definition)
			continue
		}
		p.add("ALTER TABLE "+full+" ADD COLUMN "+definition, "ALTER TABLE "+full+" DROP COLUMN "+quote(name)+" RESTRICT")
	}
	if !exists {
		if len(pk) == 0 {
			return fmt.Errorf("new table requires a primary key")
		}
		definitions = append(definitions, "PRIMARY KEY ("+strings.Join(pk, ", ")+")")
		p.add("CREATE TABLE "+full+" (\n  "+strings.Join(definitions, ",\n  ")+"\n)", "DROP TABLE "+full+" RESTRICT")
	}
	if err := p.indexes(db, module, full, s); err != nil {
		return err
	}
	return p.references(module, full, s, added)
}

func (p *sqlPlan) indexes(db *gorm.DB, module, full string, s *schema.Schema) error {
	indexes := s.ParseIndexes()
	names := make([]string, 0, len(indexes))
	for name := range indexes {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		idx := indexes[name]
		if !validName(name) || idx.Type != "" || idx.Where != "" || idx.Option != "" || idx.Comment != "" || idx.Class != "" && idx.Class != "UNIQUE" {
			return fmt.Errorf("use a manual migration for index %s", name)
		}
		var columns []string
		for _, part := range idx.Fields {
			if !validName(part.DBName) || part.Expression != "" || part.Collate != "" || part.Sort != "" || part.Length != 0 {
				return fmt.Errorf("unsupported index option on %s", name)
			}
			columns = append(columns, quote(part.DBName))
		}
		qualified := quote(module) + "." + quote(name)
		var exists bool
		if err := db.Raw("SELECT to_regclass(?) IS NOT NULL", qualified).Scan(&exists).Error; err != nil {
			return err
		}
		if exists {
			continue
		}
		kind := "INDEX"
		if idx.Class == "UNIQUE" {
			kind = "UNIQUE INDEX"
		}
		p.add("CREATE "+kind+" "+quote(name)+" ON "+full+" ("+strings.Join(columns, ", ")+")", "DROP INDEX "+qualified+" RESTRICT")
	}
	return nil
}

// Add foreign keys last so a referenced table can be declared later in the module.
func (p *sqlPlan) references(module, full string, s *schema.Schema, added map[string]bool) error {
	for _, rel := range s.Relationships.BelongsTo {
		c := rel.ParseConstraint()
		if c == nil || len(c.ForeignKeys) == 0 || !added[c.ForeignKeys[0].DBName] {
			continue
		}
		target := strings.TrimPrefix(c.ReferenceSchema.Table, module+".")
		if !validName(target) || !validName(c.Name) {
			return fmt.Errorf("use a manual migration for cross-schema or custom constraint %s", c.Name)
		}
		var local, remote []string
		for _, f := range c.ForeignKeys {
			local = append(local, quote(f.DBName))
		}
		for _, f := range c.References {
			remote = append(remote, quote(f.DBName))
		}
		sql := "ALTER TABLE " + full + " ADD CONSTRAINT " + quote(c.Name) + " FOREIGN KEY (" + strings.Join(local, ", ") + ") REFERENCES " + quote(module) + "." + quote(target) + " (" + strings.Join(remote, ", ") + ")"
		for _, action := range []struct{ kind, value string }{{"DELETE", c.OnDelete}, {"UPDATE", c.OnUpdate}} {
			if action.value == "" {
				continue
			}
			v := strings.ToUpper(action.value)
			switch v {
			case "CASCADE", "RESTRICT", "NO ACTION", "SET NULL", "SET DEFAULT":
			default:
				return fmt.Errorf("invalid FK action %s", v)
			}
			sql += " ON " + action.kind + " " + v
		}
		p.constraints = append(p.constraints, sql+";")
		p.dropConstraints = append(p.dropConstraints, "ALTER TABLE "+full+" DROP CONSTRAINT "+quote(c.Name)+";")
	}
	return nil
}
