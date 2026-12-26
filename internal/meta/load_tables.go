package meta

import (
	"context"
	"database/sql"
	"fmt"
)

// RDB$RELATION_TYPE values.
const (
	relPersistent  = 0
	relView        = 1
	relExternal    = 2
	relVirtual     = 3 // monitoring tables
	relGTTPreserve = 4
	relGTTDelete   = 5
)

// Identity types of RDB$RELATION_FIELDS.RDB$IDENTITY_TYPE.
const identityAlways = 0

func (l *loader) loadRelations(ctx context.Context, s *Schema) error {
	tables := map[string]*Table{}
	views := map[string]*View{}

	err := l.each(ctx, `select trim(rdb$relation_name), coalesce(rdb$relation_type, 0), rdb$view_blr is not null,
       `+l.body("rdb$view_source", sourceChars)+`, trim(rdb$external_file),
       `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0), `+l.security()+`
  from rdb$relations`, func(r *sql.Rows) error {
		var (
			name            string
			relType, system int64
			isView          bool
			ext             sql.NullString
			src, desc       blobText
			definer         sql.NullBool
		)
		if err := r.Scan(&name, &relType, &isView, &src.short, &src.long, &ext, &desc.short, &desc.long, &system,
			&definer); err != nil {
			return err
		}

		if isView || relType == relView {
			v := &View{Name: name, Source: src.trimmed(), Description: desc.String(), System: system != 0}
			views[name] = v
			s.Views = append(s.Views, v)
			return nil
		}

		t := &Table{Name: name, ExternalFile: ext.String, Description: desc.String(), System: system != 0, Security: securityOf(definer)}
		switch {
		case relType == relGTTPreserve:
			t.Kind = TableGTTPreserve
		case relType == relGTTDelete:
			t.Kind = TableGTTDelete
		case relType == relExternal || ext.String != "":
			t.Kind = TableExternal
		case relType == relVirtual:
			t.System = true
		}
		tables[name] = t
		s.Tables = append(s.Tables, t)
		return nil
	})
	if err != nil {
		return err
	}

	if err := l.loadRelationFields(ctx, tables, views); err != nil {
		return err
	}
	return l.loadViewDependencies(ctx, views)
}

// RDB$DEPENDENCIES object types.
const (
	depRelation = 0
	depView     = 1
)

func (l *loader) loadViewDependencies(ctx context.Context, views map[string]*View) error {
	return l.each(ctx, fmt.Sprintf(`select distinct trim(rdb$dependent_name), trim(rdb$depended_on_name)
  from rdb$dependencies
 where rdb$dependent_type = %d and rdb$depended_on_type = %d`, depView, depRelation), func(r *sql.Rows) error {
		var view, on string
		if err := r.Scan(&view, &on); err != nil {
			return err
		}
		if v, ok := views[view]; ok && on != view {
			v.DependsOn = append(v.DependsOn, on)
		}
		return nil
	})
}

func (l *loader) loadRelationFields(ctx context.Context, tables map[string]*Table, views map[string]*View) error {
	return l.each(ctx, `select trim(rf.rdb$relation_name), trim(rf.rdb$field_name), coalesce(rf.rdb$field_position, 0),
       trim(rf.rdb$field_source), coalesce(rf.rdb$null_flag, 0), `+l.text("rf.rdb$default_source", shortChars)+`, rf.rdb$collation_id,
       `+l.text("rf.rdb$description", shortChars)+`, rf.rdb$identity_type, trim(rf.rdb$generator_name),
       g.rdb$initial_value, g.rdb$generator_increment
  from rdb$relation_fields rf
  left join rdb$generators g on g.rdb$generator_name = rf.rdb$generator_name
 order by rf.rdb$relation_name, rf.rdb$field_position`, func(r *sql.Rows) error {
		var (
			rel, source         string
			f                   Field
			notNull             int64
			def, desc           blobText
			gen                 sql.NullString
			collation, identity sql.NullInt64
			start, increment    sql.NullInt64
		)
		err := r.Scan(&rel, &f.Name, &f.Position, &source, &notNull, &def.short, &def.long, &collation,
			&desc.short, &desc.long, &identity, &gen, &start, &increment)
		if err != nil {
			return err
		}

		f.NotNull = notNull == 1
		f.Default = stripDefault(def.String())
		f.Description = desc.String()
		if identity.Valid {
			f.Identity = &Identity{
				Always:    identity.Int64 == identityAlways,
				Generator: gen.String,
				Start:     start.Int64,
				Increment: increment.Int64,
			}
		}

		if src, ok := l.fields[source]; ok {
			f.Type = l.dataType(src, collation)
			f.OwnCollation = f.Type.Collation
			f.Computed = src.computed
			if !isImplicitDomain(source) {
				f.Domain = source
				if f.Type.Collation == l.dataType(src, sql.NullInt64{}).Collation {
					f.OwnCollation = ""
				}
			}
		}

		if t, ok := tables[rel]; ok {
			t.Fields = append(t.Fields, &f)
		} else if v, ok := views[rel]; ok {
			v.Fields = append(v.Fields, &f)
		}
		return nil
	})
}
