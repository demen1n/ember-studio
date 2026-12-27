package meta

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Querier runs a query; *sql.Tx satisfies it.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// loader holds the lookup tables shared by the per-object loaders.
type loader struct {
	q          Querier
	version    fb.Version
	plainBlobs bool // read text BLOBs as BLOBs, see text
	bodies     bool // read routine, trigger and view bodies
	log        *slog.Logger
	rows       int // rows read by each, for the step log

	charsets   map[int64]charset
	collations map[[2]int64]string
	fields     map[string]*fieldSource // RDB$FIELDS by name
	checkTrigs map[string]bool         // triggers that implement CHECK constraints
	pkgProcs   []*Procedure            // packaged routines, attached after packages
	pkgFuncs   []*Function
}

type charset struct {
	name  string
	bytes int64
}

// fieldSource is a row of RDB$FIELDS: a domain, explicit or implicit.
type fieldSource struct {
	name        string
	typ         fbtypes.Type
	charsetID   sql.NullInt64
	collationID sql.NullInt64
	notNull     bool
	def         string
	check       string
	computed    string
	description string
	system      bool
}

// Load reads the whole schema with a fixed set of queries, whatever the
// number of objects. q should be a read-only transaction.
func Load(ctx context.Context, q Querier, v fb.Version) (*Schema, error) {
	return loadSchema(ctx, q, v, true, slog.New(slog.DiscardHandler))
}

// LoadOutline reads the schema without the bodies of procedures,
// functions, packages, triggers and views: they can take megabytes. Get
// them with WithBodies.
// Steps are logged at debug level.
func LoadOutline(ctx context.Context, q Querier, v fb.Version, log *slog.Logger) (*Schema, error) {
	return loadSchema(ctx, q, v, false, log)
}

func loadSchema(ctx context.Context, q Querier, v fb.Version, bodies bool, log *slog.Logger) (*Schema, error) {
	s, err := (&loader{q: q, version: v, bodies: bodies, log: log}).load(ctx)
	if err == nil || ctx.Err() != nil {
		return s, err
	}
	// Text that does not convert to UTF8 (old databases keep metadata in
	// other character sets) fails the casts: read it as BLOBs, slowly.
	se, _ := fb.AsServerError(err)
	log.Warn("metadata text is read as BLOBs", "gds", se.GDSCode)
	return (&loader{q: q, version: v, bodies: bodies, plainBlobs: true, log: log}).load(ctx)
}

func (l *loader) load(ctx context.Context) (*Schema, error) {
	if l.log == nil {
		l.log = slog.New(slog.DiscardHandler)
	}
	s := &Schema{outline: !l.bodies}

	steps := []struct {
		name string
		run  func(context.Context, *Schema) error
	}{
		{"character sets", l.loadCharsets},
		{"database", l.loadDatabase},
		{"fields", l.loadFieldSources},
		{"relations", l.loadRelations},
		{"indices", l.loadIndices},
		{"constraints", l.loadConstraints},
		{"procedures", l.loadProcedures},
		{"functions", l.loadFunctions},
		{"packages", l.loadPackages},
		{"package members", l.attachPackageMembers},
		{"triggers", l.loadTriggers},
		{"generators", l.loadGenerators},
		{"exceptions", l.loadExceptions},
		{"roles", l.loadRoles},
		{"grants", l.loadGrants},
	}
	for _, step := range steps {
		start := time.Now()
		l.rows = 0
		if err := step.run(ctx, s); err != nil {
			return nil, fmt.Errorf("load %s: %w", step.name, err)
		}
		l.log.Debug("meta.load step", "step", step.name, "rows", l.rows, "took", time.Since(start))
	}
	s.sort()
	slices.SortFunc(s.Grants, CompareGrants)
	return s, nil
}

// each runs query and calls scan for every row.
func (l *loader) each(ctx context.Context, query string, scan func(*sql.Rows) error, args ...any) error {
	rows, err := l.q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }() // rows.Err reports what matters

	for rows.Next() {
		l.rows++
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (l *loader) loadCharsets(ctx context.Context, s *Schema) error {
	l.charsets = map[int64]charset{}
	err := l.each(ctx, `select rdb$character_set_id, trim(rdb$character_set_name), coalesce(rdb$bytes_per_character, 1)
  from rdb$character_sets`, func(r *sql.Rows) error {
		var (
			id int64
			cs charset
		)
		if err := r.Scan(&id, &cs.name, &cs.bytes); err != nil {
			return err
		}
		l.charsets[id] = cs
		return nil
	})
	if err != nil {
		return err
	}

	l.collations = map[[2]int64]string{}
	err = l.each(ctx, `select rdb$character_set_id, rdb$collation_id, trim(rdb$collation_name),
       coalesce(rdb$system_flag, 0) from rdb$collations order by rdb$collation_name`,
		func(r *sql.Rows) error {
			var (
				csID, collID int64
				name         string
				system       int64
			)
			if err := r.Scan(&csID, &collID, &name, &system); err != nil {
				return err
			}
			if system == 0 {
				s.UserCollations = append(s.UserCollations, name)
			}
			l.collations[[2]int64{csID, collID}] = name
			return nil
		})
	if err != nil {
		return err
	}
	s.Charsets = l.charsetList()
	return nil
}

// charsetList lists the character sets by name, each with its default
// collation (id 0) first.
func (l *loader) charsetList() []Charset {
	byID := map[int64]*Charset{}
	for id, cs := range l.charsets {
		byID[id] = &Charset{Name: cs.name}
	}
	for k, name := range l.collations {
		if c := byID[k[0]]; c != nil && k[1] != 0 {
			c.Collations = append(c.Collations, name)
		}
	}
	out := make([]Charset, 0, len(byID))
	for id, c := range byID {
		slices.Sort(c.Collations)
		if def, ok := l.collations[[2]int64{id, 0}]; ok {
			c.Collations = append([]string{def}, c.Collations...)
		}
		out = append(out, *c)
	}
	slices.SortFunc(out, func(a, b Charset) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func (l *loader) loadDatabase(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select coalesce(trim(rdb$character_set_name), 'NONE') from rdb$database`, func(r *sql.Rows) error {
		return r.Scan(&s.Charset)
	})
}

func (l *loader) loadFieldSources(ctx context.Context, s *Schema) error {
	l.fields = map[string]*fieldSource{}
	return l.each(ctx, `select trim(rdb$field_name), rdb$field_type, coalesce(rdb$field_sub_type, 0),
       coalesce(rdb$field_length, 0), coalesce(rdb$character_length, 0), coalesce(rdb$field_precision, 0),
       coalesce(rdb$field_scale, 0), coalesce(rdb$segment_length, 0), rdb$character_set_id, rdb$collation_id,
       coalesce(rdb$null_flag, 0), `+l.text("rdb$default_source", shortChars)+`, `+l.text("rdb$validation_source", shortChars)+`,
       `+l.text("rdb$computed_source", shortChars)+`, `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0)
  from rdb$fields`, func(r *sql.Rows) error {
		var (
			f                    fieldSource
			code                 sql.NullInt64
			notNull, system      int64
			def, check, computed blobText
			desc                 blobText
		)
		err := r.Scan(&f.name, &code, &f.typ.SubType, &f.typ.Length, &f.typ.CharLength, &f.typ.Precision,
			&f.typ.Scale, &f.typ.SegmentSize, &f.charsetID, &f.collationID,
			&notNull, &def.short, &def.long, &check.short, &check.long,
			&computed.short, &computed.long, &desc.short, &desc.long, &system)
		if err != nil {
			return err
		}
		f.typ.Code = int(code.Int64)
		f.typ = f.typ.Canonical()
		f.notNull = notNull == 1
		f.def = stripDefault(def.String())
		f.check = check.trimmed()
		f.computed = computed.trimmed()
		f.description = desc.String()
		f.system = system != 0
		l.fields[f.name] = &f

		if !isImplicitDomain(f.name) && !f.system {
			s.Domains = append(s.Domains, &Domain{
				Name: f.name, Type: l.dataType(&f, sql.NullInt64{}), NotNull: f.notNull,
				Default: f.def, Check: f.check, Description: f.description,
			})
		}
		return nil
	})
}

// dataType resolves character set and collation names. A non-null
// collationOverride (column or parameter level) wins over the domain's.
func (l *loader) dataType(f *fieldSource, collationOverride sql.NullInt64) DataType {
	t := DataType{Type: f.typ}
	if !f.typ.IsText() || !f.charsetID.Valid {
		return t
	}

	cs := l.charsets[f.charsetID.Int64]
	t.Charset = cs.name
	if t.CharLength == 0 && cs.bytes > 0 && f.typ.Code != fbtypes.CodeBlob {
		t.CharLength = t.Length / int(cs.bytes)
	}

	coll := f.collationID
	if collationOverride.Valid {
		coll = collationOverride
	}
	if coll.Valid && coll.Int64 != 0 {
		t.Collation = l.collations[[2]int64{f.charsetID.Int64, coll.Int64}]
	}
	return t
}

// isImplicitDomain reports whether a domain was created for one column or
// parameter (RDB$123), as opposed to a user domain.
func isImplicitDomain(name string) bool {
	rest, ok := strings.CutPrefix(name, "RDB$")
	if !ok || rest == "" {
		return false
	}
	return strings.Trim(rest, "0123456789") == ""
}

// stripDefault removes the DEFAULT keyword or = sign the catalog keeps.
func stripDefault(src string) string {
	src = strings.TrimSpace(src)
	if rest, ok := cutPrefixFold(src, "DEFAULT"); ok {
		return strings.TrimSpace(rest)
	}
	if rest, ok := strings.CutPrefix(src, "="); ok {
		return strings.TrimSpace(rest)
	}
	return src
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) < len(prefix) || !strings.EqualFold(s[:len(prefix)], prefix) {
		return s, false
	}
	return s[len(prefix):], true
}

func (s *Schema) sort() {
	slices.SortFunc(s.Domains, func(a, b *Domain) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Tables, func(a, b *Table) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Views, func(a, b *View) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Procedures, func(a, b *Procedure) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Functions, func(a, b *Function) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Packages, func(a, b *Package) int { return strings.Compare(a.Name, b.Name) })
	for _, p := range s.Packages {
		slices.SortFunc(p.Procedures, func(a, b *Procedure) int { return strings.Compare(a.Name, b.Name) })
		slices.SortFunc(p.Functions, func(a, b *Function) int { return strings.Compare(a.Name, b.Name) })
	}
	slices.SortFunc(s.Triggers, func(a, b *Trigger) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Generators, func(a, b *Generator) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Exceptions, func(a, b *Exception) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Roles, func(a, b *Role) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(s.Indices, func(a, b *Index) int { return strings.Compare(a.Name, b.Name) })
}
