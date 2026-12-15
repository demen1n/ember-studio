package meta

import (
	"cmp"
	"slices"
)

// DefinitionOptions say how Definition renders an object.
type DefinitionOptions struct {
	SortFields bool // table columns by name, not by position
	Comments   bool // COMMENT ON statements
}

// Definition returns the DDL of one object on its own, for comparing
// databases: a table without its indices and triggers, which are objects
// of their own; a sequence without START WITH, which only matters to a new
// one and does not change without losing the current value; the rest as
// CreateScript.
func (s *Schema) Definition(kind Kind, name string, o DefinitionOptions) ([]Statement, error) {
	var out []Statement
	if kind == KindTable && s.Has(kind, name) {
		t := s.table(name)
		if o.SortFields {
			c := *t
			c.Fields = slices.SortedFunc(slices.Values(t.Fields), func(a, b *Field) int { return cmp.Compare(a.Name, b.Name) })
			t = &c
		}
		out = append([]Statement{s.createTable(t, true)}, tableComments(t)...)
	} else {
		var err error
		if out, err = s.CreateScript(kind, name); err != nil {
			return nil, err
		}
	}
	if kind == KindGenerator {
		g := s.generator(name)
		out[0] = stmt("CREATE SEQUENCE %s INCREMENT BY %d", q(g.Name), g.Increment)
	}
	if !o.Comments {
		out = slices.DeleteFunc(out, func(st Statement) bool { return isComment(st.SQL) })
	}
	return out, nil
}

func isComment(sql string) bool {
	_, ok := cutPrefixFold(sql, "COMMENT ON ")
	return ok
}

// ColumnDDL renders the definition of a column as in CREATE TABLE.
func (s *Schema) ColumnDDL(f *Field) string { return s.columnSQL(f) }

// ConstraintDDL renders a table constraint as in CREATE TABLE; generated
// names (INTEG_n, RDB$PRIMARYn...) are left out.
func (s *Schema) ConstraintDDL(c *Constraint) string { return s.constraintSQL(c) }

// IsGeneratedName says whether the server named an object itself:
// INTEG_n, RDB$PRIMARYn, RDB$FOREIGNn and the like.
func IsGeneratedName(name string) bool { return isAutoName(name) }
