package ddl

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// FromMeta builds the editor model of a table of the schema.
func FromMeta(s *meta.Schema, t *meta.Table) *Table {
	out := &Table{Name: t.Name, Description: t.Description, Security: string(t.Security)}
	switch t.Kind {
	case meta.TableGTTPreserve:
		out.Temporary = "PRESERVE"
	case meta.TableGTTDelete:
		out.Temporary = "DELETE"
	}
	for _, f := range t.Fields {
		out.Columns = append(out.Columns, columnOf(f, s.Charset))
	}
	for _, c := range t.Constraints {
		switch c.Kind {
		case meta.PrimaryKey:
			out.PrimaryKey = &Key{Name: c.Name, Columns: clone(c.Fields)}
		case meta.Unique:
			out.Uniques = append(out.Uniques, Key{Name: c.Name, Columns: clone(c.Fields)})
		case meta.ForeignKey:
			out.ForeignKeys = append(out.ForeignKeys, ForeignKey{
				Name: c.Name, Columns: clone(c.Fields), RefTable: c.RefTable, RefColumns: clone(c.RefFields),
				OnUpdate: action(c.OnUpdate), OnDelete: action(c.OnDelete),
			})
		case meta.Check:
			out.Checks = append(out.Checks, Check{Name: c.Name, Condition: checkCondition(c.Check)})
		}
	}
	for _, ix := range s.TableIndices(t.Name) {
		if ix.Constraint != "" {
			continue
		}
		out.Indices = append(out.Indices, Index{
			Name: ix.Name, Unique: ix.Unique, Descending: ix.Descending, Active: !ix.Inactive,
			Columns: clone(ix.Fields), Expression: unwrap(ix.Expression),
			Condition: strings.TrimSpace(cutWord(ix.Condition, "WHERE")), Description: ix.Description,
		})
	}
	return out
}

func columnOf(f *meta.Field, dbCharset string) Column {
	c := Column{
		Name: f.Name, OrigName: f.Name, Domain: f.Domain, Type: specOf(f.Type, dbCharset),
		Collation: f.OwnCollation, NotNull: f.NotNull, Default: f.Default,
		Computed: unwrap(f.Computed), Description: f.Description,
	}
	if f.Identity != nil {
		c.Identity = &Identity{Always: f.Identity.Always, Start: f.Identity.Start, Increment: f.Identity.Increment}
		c.NotNull = true
	}
	return c
}

// action maps the stored referential action; RESTRICT is the default.
func action(a string) string {
	if a == "RESTRICT" {
		return ""
	}
	return a
}

// checkCondition strips CHECK and the outer parentheses of a stored clause.
func checkCondition(clause string) string {
	return unwrap(cutWord(strings.TrimSpace(clause), "CHECK"))
}

// cutWord removes a leading keyword, any case.
func cutWord(s, word string) string {
	if len(s) >= len(word) && strings.EqualFold(s[:len(word)], word) {
		return strings.TrimSpace(s[len(word):])
	}
	return s
}

// unwrap removes parentheses around a whole expression: (a + (b)) → a + (b).
func unwrap(expr string) string {
	expr = strings.TrimSpace(expr)
	for len(expr) >= 2 && expr[0] == '(' && expr[len(expr)-1] == ')' && closesAtEnd(expr) {
		expr = strings.TrimSpace(expr[1 : len(expr)-1])
	}
	return expr
}

// closesAtEnd reports whether the opening parenthesis at 0 closes at the
// last byte; strings are skipped.
func closesAtEnd(s string) bool {
	depth := 0
	inStr := false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\'':
			inStr = !inStr
		case inStr:
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return i == len(s)-1
			}
		}
	}
	return false
}

func clone(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return append([]string{}, s...)
}
