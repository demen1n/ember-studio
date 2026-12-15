package meta

import (
	"context"
	"database/sql"
	"strings"
)

// RDB$INDEX_TYPE value of descending indices.
const indexDescending = 1

func (l *loader) loadIndices(ctx context.Context, s *Schema) error {
	byName := map[string]*Index{}

	condition := "null, null"
	if l.version.AtLeast(5, 0) {
		condition = l.text("rdb$condition_source", shortChars)
	}

	err := l.each(ctx, `select trim(rdb$index_name), trim(rdb$relation_name), coalesce(rdb$unique_flag, 0),
       coalesce(rdb$index_type, 0), coalesce(rdb$index_inactive, 0),
       `+l.text("rdb$expression_source", shortChars)+`, `+condition+`,
       `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0), rdb$statistics
  from rdb$indices`, func(r *sql.Rows) error {
		var (
			ix                            Index
			unique, typ, inactive, system int64
			expr, cond, desc              blobText
			stat                          sql.NullFloat64
		)
		if err := r.Scan(&ix.Name, &ix.Table, &unique, &typ, &inactive, &expr.short, &expr.long,
			&cond.short, &cond.long, &desc.short, &desc.long, &system, &stat); err != nil {
			return err
		}
		ix.Unique = unique == 1
		ix.Descending = typ == indexDescending
		ix.Inactive = inactive == 1
		ix.Expression = expr.trimmed()
		ix.Condition = cond.trimmed()
		ix.Description = desc.String()
		ix.System = system != 0
		if stat.Valid {
			ix.Statistics = &stat.Float64
		}

		byName[ix.Name] = &ix
		s.Indices = append(s.Indices, &ix)
		return nil
	})
	if err != nil {
		return err
	}

	return l.each(ctx, `select trim(rdb$index_name), trim(rdb$field_name)
  from rdb$index_segments order by rdb$index_name, rdb$field_position`, func(r *sql.Rows) error {
		var index, field string
		if err := r.Scan(&index, &field); err != nil {
			return err
		}
		if ix, ok := byName[index]; ok {
			ix.Fields = append(ix.Fields, field)
		}
		return nil
	})
}

func (l *loader) loadConstraints(ctx context.Context, s *Schema) error {
	tables := map[string]*Table{}
	for _, t := range s.Tables {
		tables[t.Name] = t
	}
	indices := map[string]*Index{}
	for _, ix := range s.Indices {
		indices[ix.Name] = ix
	}

	checks, err := l.loadCheckSources(ctx)
	if err != nil {
		return err
	}

	type pending struct {
		c     *Constraint
		refUQ string
	}
	var fks []pending
	byName := map[string]*Constraint{}

	err = l.each(ctx, `select trim(rc.rdb$constraint_name), trim(rc.rdb$constraint_type), trim(rc.rdb$relation_name),
       trim(rc.rdb$index_name), trim(ref.rdb$const_name_uq), trim(ref.rdb$update_rule), trim(ref.rdb$delete_rule)
  from rdb$relation_constraints rc
  left join rdb$ref_constraints ref on ref.rdb$constraint_name = rc.rdb$constraint_name
 where rc.rdb$constraint_type <> 'NOT NULL'`, func(r *sql.Rows) error {
		var (
			c                      Constraint
			kind, table            string
			index, refUQ, upd, del sql.NullString
		)
		if err := r.Scan(&c.Name, &kind, &table, &index, &refUQ, &upd, &del); err != nil {
			return err
		}
		c.Kind = ConstraintKind(kind)
		c.Index = index.String
		c.OnUpdate = upd.String
		c.OnDelete = del.String
		c.Check = checks[c.Name]

		if ix, ok := indices[c.Index]; ok {
			c.Fields = ix.Fields
			ix.Constraint = c.Name
		}
		if t, ok := tables[table]; ok {
			t.Constraints = append(t.Constraints, &c)
		}
		byName[c.Name] = &c
		if c.Kind == ForeignKey {
			fks = append(fks, pending{c: &c, refUQ: refUQ.String})
		}
		return nil
	})
	if err != nil {
		return err
	}

	for _, fk := range fks {
		uq, ok := byName[fk.refUQ]
		if !ok {
			continue
		}
		fk.c.RefFields = uq.Fields
		if ix, ok := indices[uq.Index]; ok {
			fk.c.RefTable = ix.Table
		}
	}
	return nil
}

// loadCheckSources returns CHECK clauses by constraint name and remembers
// every trigger listed in RDB$CHECK_CONSTRAINTS, so that the trigger list
// skips them.
func (l *loader) loadCheckSources(ctx context.Context) (map[string]string, error) {
	l.checkTrigs = map[string]bool{}
	checks := map[string]string{}

	err := l.each(ctx, `select trim(cc.rdb$constraint_name), trim(cc.rdb$trigger_name), rc.rdb$constraint_type,
       t.rdb$trigger_type, `+l.text("t.rdb$trigger_source", sourceChars)+`
  from rdb$check_constraints cc
  join rdb$relation_constraints rc on rc.rdb$constraint_name = cc.rdb$constraint_name
  left join rdb$triggers t on t.rdb$trigger_name = cc.rdb$trigger_name`, func(r *sql.Rows) error {
		var (
			name, trigger, kind string
			trigType            sql.NullInt64
			src                 blobText
		)
		if err := r.Scan(&name, &trigger, &kind, &trigType, &src.short, &src.long); err != nil {
			return err
		}
		l.checkTrigs[trigger] = true

		// Each CHECK has a BEFORE INSERT and a BEFORE UPDATE trigger with one source.
		if strings.TrimSpace(kind) == string(Check) && src.Valid() && checks[name] == "" {
			checks[name] = src.trimmed()
		}
		return nil
	})
	return checks, err
}
