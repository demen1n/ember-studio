package meta

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Object types of RDB$DEPENDENCIES (obj_* in the Firebird sources).
const (
	objRelation       = 0
	objView           = 1
	objTrigger        = 2
	objComputed       = 3 // a computed column, by the name of its implicit domain
	objValidation     = 4 // CHECK of a domain, by the name of the domain
	objProcedure      = 5
	objExpressionIdx  = 6
	objException      = 7
	objField          = 9
	objIndex          = 10 // named in a PLAN
	objCharset        = 11
	objGenerator      = 14
	objFunction       = 15
	objCollation      = 17
	objPackageHeader  = 18
	objPackageBody    = 19
	objIndexCondition = 37 // WHERE of a partial index (FB5)
)

// Kinds that only lists of dependencies have.
const (
	KindCharset   Kind = "charset"
	KindCollation Kind = "collation"
)

// depTypes are the RDB$DEPENDENCIES types an object of a kind appears as.
var depTypes = map[Kind][]int{
	KindTable: {objRelation, objView}, KindView: {objRelation, objView}, KindTrigger: {objTrigger},
	KindProcedure: {objProcedure}, KindFunction: {objFunction}, KindPackage: {objPackageHeader, objPackageBody},
	KindException: {objException}, KindGenerator: {objGenerator}, KindDomain: {objField, objValidation},
	KindIndex: {objExpressionIdx, objIndexCondition, objIndex},
}

// Dependency is an object related to another one.
type Dependency struct {
	Kind   Kind     `json:"kind"` // "type N" for a type of the server unknown here
	Name   string   `json:"name"`
	Fields []string `json:"fields,omitempty"` // fields of a relation that are used
	// Via are the parts of a table that make the dependency.
	Via []DepVia `json:"via,omitempty"`
	// Known is false for what the schema does not have: it cannot be opened.
	Known bool `json:"known"`
}

// ViaKind is the kind of a part of a table or domain.
type ViaKind string

// Parts with dependencies of their own.
const (
	ViaColumn     ViaKind = "column" // computed, or of a domain
	ViaCheck      ViaKind = "check"
	ViaForeignKey ViaKind = "foreign key"
	ViaIndex      ViaKind = "index"
)

// DepVia is a part of a table or domain; CHECK of a domain has no name.
type DepVia struct {
	Kind ViaKind `json:"kind"`
	Name string  `json:"name"`
}

// Dependencies tells what uses an object and what it uses.
type Dependencies struct {
	UsedBy []Dependency `json:"usedBy"`
	Uses   []Dependency `json:"uses"`
}

// Dependencies reads the dependencies of an object from the server. Those
// of the parts of a table, which the server keeps under names of its own,
// are shown as the table's.
func (s *Schema) Dependencies(ctx context.Context, q Querier, kind Kind, name string) (Dependencies, error) {
	types, ok := depTypes[kind]
	if !ok {
		return Dependencies{}, fmt.Errorf("%w: dependencies of %s", ErrNotEditable, kind)
	}
	in := strings.Repeat(",?", len(types))[1:]
	args := []any{name}
	for _, t := range types {
		args = append(args, t)
	}

	// A reference to a package member names the member and puts the
	// package in RDB$PACKAGE_NAME.
	usedBy := `select trim(rdb$dependent_name), rdb$dependent_type, trim(rdb$field_name), null, null, null
  from rdb$dependencies where rdb$depended_on_name = ? and rdb$depended_on_type in (` + in + `)`
	usedByArgs := args
	if kind == KindPackage {
		usedBy += ` or rdb$package_name = ? and rdb$depended_on_type in (5, 15)`
		usedByArgs = append(slices.Clone(args), name)
	}
	by, err := readDeps(ctx, q, usedBy, usedByArgs)
	if err != nil {
		return Dependencies{}, fmt.Errorf("used by: %w", err)
	}
	parts, err := readParts(ctx, q, by)
	if err != nil {
		return Dependencies{}, fmt.Errorf("used by: %w", err)
	}

	query := `select ` + usedColumns + `, null, null
  from rdb$dependencies d where d.rdb$dependent_name = ? and d.rdb$dependent_type in (` + in + `)`
	if kind == KindTable {
		query += usesOfParts
		args = append(args, name, name, name)
	}
	of, err := readDeps(ctx, q, query, args)
	if err != nil {
		return Dependencies{}, fmt.Errorf("uses: %w", err)
	}

	self := objectRef{kind, name}
	d := Dependencies{UsedBy: s.mergeDeps(by, parts, self), Uses: s.mergeDeps(of, nil, self)}
	switch kind {
	case KindTable:
		s.addForeignKeys(&d, name)
		s.addDomains(&d, name)
	case KindDomain:
		s.addColumns(&d, name)
	case KindIndex:
		if ix := s.index(name); ix != nil {
			d.Uses = addDep(d.Uses, Dependency{Kind: KindTable, Name: ix.Table, Fields: ix.Fields, Known: s.Has(KindTable, ix.Table)})
			sortDeps(d.Uses)
		}
	default:
	}
	return d, nil
}

// usedColumns are what an object of RDB$DEPENDENCIES d uses.
const usedColumns = `trim(d.rdb$depended_on_name), d.rdb$depended_on_type, trim(d.rdb$field_name), trim(d.rdb$package_name)`

// usesOfParts adds what the computed columns, the constraints and the
// indices of a table use.
const usesOfParts = `
union all
select ` + usedColumns + `, 'column', trim(f.rdb$field_name)
  from rdb$relation_fields f
  join rdb$dependencies d on d.rdb$dependent_name = f.rdb$field_source and d.rdb$dependent_type = 3
 where f.rdb$relation_name = ?
union all
select ` + usedColumns + `, trim(lower(c.rdb$constraint_type)), trim(c.rdb$constraint_name)
  from rdb$relation_constraints c
  join rdb$check_constraints t on t.rdb$constraint_name = c.rdb$constraint_name
  join rdb$dependencies d on d.rdb$dependent_name = t.rdb$trigger_name and d.rdb$dependent_type = 2
 where c.rdb$relation_name = ? and c.rdb$constraint_type <> 'NOT NULL'
union all
select ` + usedColumns + `, 'index', trim(i.rdb$index_name)
  from rdb$indices i
  join rdb$dependencies d on d.rdb$dependent_name = i.rdb$index_name and d.rdb$dependent_type in (6, 37)
 where i.rdb$relation_name = ?`

// depRow is a row of RDB$DEPENDENCIES, seen from one of its ends.
type depRow struct {
	name       string
	typ        int
	field, pkg string
	via        DepVia
}

func readDeps(ctx context.Context, q Querier, query string, args []any) ([]depRow, error) {
	var out []depRow
	err := eachRow(ctx, q, query, args, func(rows *sql.Rows) error {
		var (
			r                         depRow
			field, pkg, kind, viaName sql.NullString
		)
		if err := rows.Scan(&r.name, &r.typ, &field, &pkg, &kind, &viaName); err != nil {
			return err
		}
		r.field, r.pkg = field.String, pkg.String
		r.via = DepVia{Kind: ViaKind(kind.String), Name: viaName.String}
		out = append(out, r)
		return nil
	})
	return out, err
}

func eachRow(ctx context.Context, q Querier, query string, args []any, fn func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// tablePart is what stands behind a name the server made.
type tablePart struct {
	table string
	via   DepVia
}

type partKey struct {
	typ  int
	name string
}

// partQueries find the tables of implicit domains of computed columns and
// of the triggers of constraints. A view repeats the domains of its table.
var partQueries = map[int]string{
	objComputed: `select trim(f.rdb$field_source), trim(f.rdb$relation_name), 'column', trim(f.rdb$field_name)
  from rdb$fields d
  join rdb$relation_fields f on f.rdb$field_source = d.rdb$field_name
  join rdb$relations r on r.rdb$relation_name = f.rdb$relation_name
 where d.rdb$computed_blr is not null and r.rdb$view_blr is null`,
	objTrigger: `select trim(t.rdb$trigger_name), trim(c.rdb$relation_name), trim(lower(c.rdb$constraint_type)),
       trim(c.rdb$constraint_name)
  from rdb$check_constraints t
  join rdb$relation_constraints c on c.rdb$constraint_name = t.rdb$constraint_name
 where c.rdb$constraint_type <> 'NOT NULL'`,
}

// readParts reads the parts of tables that rows may name.
func readParts(ctx context.Context, q Querier, rows []depRow) (map[partKey]tablePart, error) {
	out := map[partKey]tablePart{}
	for typ, query := range partQueries {
		if !slices.ContainsFunc(rows, func(r depRow) bool { return r.typ == typ }) {
			continue
		}
		err := eachRow(ctx, q, query, nil, func(rows *sql.Rows) error {
			var (
				name string
				p    tablePart
			)
			if err := rows.Scan(&name, &p.table, &p.via.Kind, &p.via.Name); err != nil {
				return err
			}
			out[partKey{typ, name}] = p
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("read the parts of tables: %w", err)
		}
	}
	return out, nil
}

// mergeDeps makes one dependency of the rows of an object, without self.
func (s *Schema) mergeDeps(rows []depRow, parts map[partKey]tablePart, self objectRef) []Dependency {
	out := []Dependency{}
	for _, r := range rows {
		dep := s.dependency(r, parts)
		if dep.Kind == self.kind && dep.Name == self.name {
			continue
		}
		out = addDep(out, dep)
	}
	sortDeps(out)
	return out
}

// dependency tells what the other end of a row is.
func (s *Schema) dependency(r depRow, parts map[partKey]tablePart) Dependency {
	var d Dependency
	if r.field != "" {
		d.Fields = []string{r.field}
	}
	if r.via.Kind != "" {
		d.Via = []DepVia{r.via}
	}
	if r.pkg != "" { // a package member: show the package
		d.Kind, d.Name, d.Fields = KindPackage, r.pkg, []string{r.name}
		d.Known = s.Has(d.Kind, d.Name)
		return d
	}
	if p, ok := parts[partKey{r.typ, r.name}]; ok {
		d.Kind, d.Name, d.Via = KindTable, p.table, []DepVia{p.via}
		d.Known = s.Has(d.Kind, d.Name)
		return d
	}
	d.Kind, d.Name = s.depKind(r.typ, r.name), r.name
	switch r.typ {
	case objValidation:
		d.Via = []DepVia{{Kind: ViaCheck}}
	case objExpressionIdx, objIndexCondition:
		if ix := s.index(r.name); ix != nil {
			d.Kind, d.Name, d.Via = KindTable, ix.Table, []DepVia{{Kind: ViaIndex, Name: ix.Name}}
		}
	case objTrigger: // the server makes some for WITH CHECK OPTION of a view
		if t := s.trigger(r.name); t != nil && t.System && s.Has(KindView, t.Table) {
			d.Kind, d.Name = KindView, t.Table
		}
	}
	d.Known = s.Has(d.Kind, d.Name)
	return d
}

// depKind maps a dependency type to a kind.
func (s *Schema) depKind(typ int, name string) Kind {
	switch typ {
	case objRelation, objView:
		if s.Has(KindView, name) {
			return KindView
		}
		return KindTable
	case objTrigger:
		return KindTrigger
	case objProcedure:
		return KindProcedure
	case objFunction:
		return KindFunction
	case objPackageHeader, objPackageBody:
		return KindPackage
	case objException:
		return KindException
	case objGenerator:
		return KindGenerator
	case objField, objValidation:
		return KindDomain
	case objExpressionIdx, objIndexCondition, objIndex:
		return KindIndex
	case objCharset:
		return KindCharset
	case objCollation:
		return KindCollation
	default:
		return Kind("type " + strconv.Itoa(typ))
	}
}

// addForeignKeys adds the tables on the other side of the foreign keys of a
// table: RDB$DEPENDENCIES has only those with an action. Fields are those
// of the table that is referenced.
func (s *Schema) addForeignKeys(d *Dependencies, name string) {
	for _, t := range s.Tables {
		for _, c := range t.Constraints {
			if c.Kind != ForeignKey || t.Name == c.RefTable {
				continue
			}
			dep := Dependency{Kind: KindTable, Fields: c.RefFields, Via: []DepVia{{ViaForeignKey, c.Name}}, Known: true}
			if c.RefTable == name {
				dep.Name = t.Name
				d.UsedBy = addDep(d.UsedBy, dep)
			}
			if t.Name == name {
				dep.Name = c.RefTable
				d.Uses = addDep(d.Uses, dep)
			}
		}
	}
	sortDeps(d.UsedBy)
	sortDeps(d.Uses)
}

// addDomains adds the domains of the columns of a table, which
// RDB$DEPENDENCIES does not have either.
func (s *Schema) addDomains(d *Dependencies, name string) {
	t := s.table(name)
	if t == nil {
		return
	}
	for _, f := range t.Fields {
		if f.Domain != "" {
			d.Uses = addDep(d.Uses, Dependency{
				Kind: KindDomain, Name: f.Domain, Via: []DepVia{{ViaColumn, f.Name}}, Known: s.Has(KindDomain, f.Domain),
			})
		}
	}
	sortDeps(d.Uses)
}

// addColumns is the reverse: the tables with columns of a domain.
func (s *Schema) addColumns(d *Dependencies, domain string) {
	for _, t := range s.Tables {
		for _, f := range t.Fields {
			if f.Domain == domain {
				d.UsedBy = addDep(d.UsedBy, Dependency{
					Kind: KindTable, Name: t.Name, Via: []DepVia{{ViaColumn, f.Name}}, Known: true,
				})
			}
		}
	}
	sortDeps(d.UsedBy)
}

// addDep adds a dependency, or its fields and parts to the one that is
// there already.
func addDep(list []Dependency, dep Dependency) []Dependency {
	i := slices.IndexFunc(list, func(d Dependency) bool { return d.Kind == dep.Kind && d.Name == dep.Name })
	if i < 0 {
		i = len(list)
		list = append(list, Dependency{Kind: dep.Kind, Name: dep.Name, Known: dep.Known})
	}
	d := &list[i]
	d.Fields = append(slices.Clone(d.Fields), dep.Fields...)
	slices.Sort(d.Fields)
	d.Fields = slices.Compact(d.Fields)
	d.Via = append(slices.Clone(d.Via), dep.Via...)
	slices.SortFunc(d.Via, func(a, b DepVia) int {
		return cmp.Or(strings.Compare(string(a.Kind), string(b.Kind)), strings.Compare(a.Name, b.Name))
	})
	d.Via = slices.Compact(d.Via)
	return list
}

func sortDeps(list []Dependency) {
	slices.SortFunc(list, func(a, b Dependency) int {
		return cmp.Or(strings.Compare(string(a.Kind), string(b.Kind)), strings.Compare(a.Name, b.Name))
	})
}
