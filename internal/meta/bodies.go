package meta

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrNoBodies is returned when the schema lacks the bodies an operation needs.
var ErrNoBodies = errors.New("schema loaded without bodies")

// WithBodies returns the schema with the bodies of one object filled in:
// a routine, package, trigger or view, or the triggers of a table. A
// schema loaded with bodies is returned as is. s itself does not change:
// others read it concurrently.
func (s *Schema) WithBodies(ctx context.Context, q Querier, kind Kind, name string) (*Schema, error) {
	if !s.outline || !s.Has(kind, name) {
		return s, nil
	}
	out := *s
	out.filled = objectRef{kind, name}

	var err error
	switch kind {
	case KindProcedure:
		out.Procedures, err = withBody(ctx, q, s.Procedures, name, `select rdb$procedure_source from rdb$procedures
 where rdb$procedure_name = ? and rdb$package_name is null`, func(p *Procedure, src []string) {
			p.Source = src[0]
		})
	case KindFunction:
		out.Functions, err = withBody(ctx, q, s.Functions, name, `select rdb$function_source from rdb$functions
 where rdb$function_name = ? and rdb$package_name is null`, func(f *Function, src []string) {
			f.Source = src[0]
		})
	case KindPackage:
		out.Packages, err = withBody(ctx, q, s.Packages, name, `select rdb$package_header_source, rdb$package_body_source
  from rdb$packages where rdb$package_name = ?`, func(p *Package, src []string) {
			p.Header, p.Body = src[0], src[1]
		})
	case KindView:
		out.Views, err = withBody(ctx, q, s.Views, name, `select rdb$view_source from rdb$relations
 where rdb$relation_name = ?`, func(v *View, src []string) {
			v.Source = src[0]
		})
	case KindTrigger:
		out.Triggers, err = triggerBodies(ctx, q, s.Triggers, []string{name})
	case KindTable:
		var names []string
		for _, t := range s.TableTriggers(name) {
			names = append(names, t.Name)
		}
		out.Triggers, err = triggerBodies(ctx, q, s.Triggers, names)
	default:
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// hasBodies reports whether the DDL of an object can be built: the schema
// has every body or the bodies of that object. Without bodies, CREATE OR
// ALTER would empty a routine.
func (s *Schema) hasBodies(kind Kind, name string) error {
	if !s.outline || s.filled == (objectRef{kind, name}) {
		return nil
	}
	switch kind {
	case KindProcedure, KindFunction, KindPackage, KindTrigger, KindView, KindTable:
		return fmt.Errorf("%w: %s %s", ErrNoBodies, kind, name)
	default:
		return nil
	}
}

// named is an object of a schema list.
type named interface {
	Procedure | Function | Package | View | Trigger
}

func nameOf[T named](x *T) string {
	switch v := any(x).(type) {
	case *Procedure:
		return v.Name
	case *Function:
		return v.Name
	case *Package:
		return v.Name
	case *View:
		return v.Name
	case *Trigger:
		return v.Name
	}
	return ""
}

// withBody returns a copy of list in which the object called name is a
// copy with the text columns of query (one row, name as the parameter)
// set by fill.
func withBody[T named](ctx context.Context, q Querier, list []*T, name, query string,
	fill func(*T, []string),
) ([]*T, error) {
	i, ok := slices.BinarySearchFunc(list, name, func(x *T, n string) int { return strings.Compare(nameOf(x), n) })
	if !ok {
		return list, nil
	}
	src, err := readText(ctx, q, query, name)
	if err != nil {
		return nil, err
	}
	out := slices.Clone(list)
	obj := *list[i]
	if src != nil {
		fill(&obj, src)
	}
	out[i] = &obj
	return out, nil
}

func triggerBodies(ctx context.Context, q Querier, list []*Trigger, names []string) ([]*Trigger, error) {
	for _, n := range names {
		var err error
		list, err = withBody(ctx, q, list, n, `select rdb$trigger_source from rdb$triggers where rdb$trigger_name = ?`,
			func(t *Trigger, src []string) { t.Source = src[0] })
		if err != nil {
			return nil, err
		}
	}
	return list, nil
}

// readText returns the trimmed text columns of the first row of query, or
// nil if there is none. Bodies are read as BLOBs: one object at a time,
// that is a few round trips.
func readText(ctx context.Context, q Querier, query string, arg any) ([]string, error) {
	rows, err := q.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }() // rows.Err reports what matters

	if !rows.Next() {
		return nil, rows.Err()
	}
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	vals := make([]sql.NullString, len(cols))
	dest := make([]any, len(cols))
	for i := range vals {
		dest[i] = &vals[i]
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = strings.TrimSpace(v.String)
	}
	return out, rows.Err()
}
