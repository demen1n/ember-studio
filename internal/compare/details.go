package compare

import (
	"slices"

	"github.com/demen1n/ember-studio/internal/meta"
)

// tableDetails lists what differs in a table present in both databases:
// columns by name, constraints by name or, for generated names, by their
// definition.
func tableDetails(src, dst *meta.Schema, name string, descriptions bool) []string {
	st, _ := src.Table(name)
	dt, _ := dst.Table(name)
	out := []string{}
	out = append(out, diffNamed("столбец", columns(src, st, descriptions), columns(dst, dt, descriptions))...)
	out = append(out, diffNamed("ограничение", constraints(src, st), constraints(dst, dt))...)
	if st.Security != dt.Security {
		out = append(out, "SQL SECURITY")
	}
	if descriptions && st.Description != dt.Description {
		out = append(out, "описание таблицы")
	}
	if !slices.Equal(fieldOrder(st), fieldOrder(dt)) && len(out) == 0 {
		out = append(out, "порядок столбцов")
	}
	return out
}

// named is an element of a table with its definition, in order.
type named struct {
	key, ddl string
}

func columns(s *meta.Schema, t *meta.Table, descriptions bool) []named {
	out := make([]named, len(t.Fields))
	for i, f := range t.Fields {
		ddl := s.ColumnDDL(f)
		if descriptions {
			ddl += "\n" + f.Description
		}
		out[i] = named{key: f.Name, ddl: ddl}
	}
	return out
}

func constraints(s *meta.Schema, t *meta.Table) []named {
	out := make([]named, len(t.Constraints))
	for i, c := range t.Constraints {
		ddl := s.ConstraintDDL(c)
		key := c.Name
		if meta.IsGeneratedName(c.Name) {
			key = ddl
		}
		out[i] = named{key: key, ddl: ddl}
	}
	return out
}

func fieldOrder(t *meta.Table) []string {
	out := make([]string, len(t.Fields))
	for i, f := range t.Fields {
		out[i] = f.Name
	}
	return out
}

// diffNamed reports elements added (only in the source), dropped (only in
// the target) and changed, in the order of the source, then the target.
func diffNamed(what string, src, dst []named) []string {
	byKey := func(list []named) map[string]string {
		m := make(map[string]string, len(list))
		for _, n := range list {
			m[n.key] = n.ddl
		}
		return m
	}
	sm, dm := byKey(src), byKey(dst)
	out := []string{}
	for _, n := range src {
		d, ok := dm[n.key]
		switch {
		case !ok:
			out = append(out, "+ "+what+" "+n.key)
		case d != n.ddl:
			out = append(out, "≠ "+what+" "+n.key)
		}
	}
	for _, n := range dst {
		if _, ok := sm[n.key]; !ok {
			out = append(out, "− "+what+" "+n.key)
		}
	}
	return out
}
