package meta

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// Object types of RDB$DEPENDENCIES (obj_* in the Firebird sources).
const (
	objRelation      = 0
	objView          = 1
	objTrigger       = 2
	objProcedure     = 5
	objException     = 7
	objField         = 9
	objGenerator     = 14
	objFunction      = 15
	objPackageHeader = 18
	objPackageBody   = 19
)

// depTypes are the RDB$DEPENDENCIES types an object of a kind appears as.
var depTypes = map[Kind][]int{
	KindTable: {objRelation, objView}, KindView: {objRelation, objView}, KindTrigger: {objTrigger},
	KindProcedure: {objProcedure}, KindFunction: {objFunction}, KindPackage: {objPackageHeader, objPackageBody},
	KindException: {objException}, KindGenerator: {objGenerator}, KindDomain: {objField},
}

// Dependency is an object related to another one.
type Dependency struct {
	Kind   Kind     `json:"kind"`
	Name   string   `json:"name"`
	Fields []string `json:"fields,omitempty"` // fields of a relation that are used
}

// Dependencies tells what uses an object and what it uses.
type Dependencies struct {
	UsedBy []Dependency `json:"usedBy"`
	Uses   []Dependency `json:"uses"`
}

// Dependencies reads the dependencies of an object from the server.
// Objects the schema does not show (check constraint triggers, implicit
// domains) are left out.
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
	usedBy := `select trim(rdb$dependent_name), rdb$dependent_type, trim(rdb$field_name), null
  from rdb$dependencies where rdb$depended_on_name = ? and rdb$depended_on_type in (` + in + `)`
	if kind == KindPackage {
		usedBy += ` or rdb$package_name = ? and rdb$depended_on_type in (5, 15)`
		args = append(args, name)
	}
	var d Dependencies
	var err error
	d.UsedBy, err = s.readDeps(ctx, q, usedBy, args, name)
	if err != nil {
		return Dependencies{}, fmt.Errorf("used by: %w", err)
	}
	d.Uses, err = s.readDeps(ctx, q, `select trim(rdb$depended_on_name), rdb$depended_on_type, trim(rdb$field_name),
       trim(rdb$package_name)
  from rdb$dependencies where rdb$dependent_name = ? and rdb$dependent_type in (`+in+`)`, args[:len(types)+1], name)
	if err != nil {
		return Dependencies{}, fmt.Errorf("uses: %w", err)
	}
	return d, nil
}

func (s *Schema) readDeps(ctx context.Context, q Querier, query string, args []any, self string) ([]Dependency, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	byKey := map[string]*Dependency{}
	for rows.Next() {
		var (
			name       string
			typ        int
			field, pkg sql.NullString
		)
		if err := rows.Scan(&name, &typ, &field, &pkg); err != nil {
			return nil, err
		}
		if pkg.String != "" { // a package member: show the package
			name, typ, field.String = pkg.String, objPackageHeader, name
		}
		kind, ok := s.depKind(typ, name)
		if !ok || name == self {
			continue
		}
		key := string(kind) + "\x00" + name
		dep := byKey[key]
		if dep == nil {
			dep = &Dependency{Kind: kind, Name: name}
			byKey[key] = dep
		}
		if field.String != "" && !slices.Contains(dep.Fields, field.String) {
			dep.Fields = append(dep.Fields, field.String)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]Dependency, 0, len(byKey))
	for _, d := range byKey {
		slices.Sort(d.Fields)
		out = append(out, *d)
	}
	slices.SortFunc(out, func(a, b Dependency) int {
		if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
			return c
		}
		return strings.Compare(a.Name, b.Name)
	})
	return out, nil
}

// depKind maps a dependency type to a kind the schema has the object of.
func (s *Schema) depKind(typ int, name string) (Kind, bool) {
	var kind Kind
	switch typ {
	case objRelation, objView:
		kind = KindTable
		if s.Has(KindView, name) {
			kind = KindView
		}
	case objTrigger:
		kind = KindTrigger
	case objProcedure:
		kind = KindProcedure
	case objFunction:
		kind = KindFunction
	case objPackageHeader, objPackageBody:
		kind = KindPackage
	case objException:
		kind = KindException
	case objGenerator:
		kind = KindGenerator
	case objField:
		kind = KindDomain
	default:
		return "", false
	}
	return kind, s.Has(kind, name)
}
