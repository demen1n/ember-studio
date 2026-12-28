package complete

import (
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Span is a name of a database object in a text, in byte offsets.
type Span struct {
	Start, End int
	Domain     bool // a domain where a data type is written
}

// Objects finds the names of database objects in text: relations, routines,
// packages, generators, exceptions and domains. Columns and aliases are not objects.
func (x *Index) Objects(text string) []Span {
	var out []Span
	for _, s := range sqlparse.Split(text) {
		toks := meaningful(sqlparse.Lex(s.Text))
		sc := scanScope(toks)
		inFrom := make(map[int]bool, len(sc.refs))
		for _, r := range sc.refs {
			if r.relation != "" {
				inFrom[r.start] = true
			}
		}
		types := typePositions(toks)
		for i, t := range toks {
			if types[i] && x.isDomain(t) {
				out = append(out, Span{Start: s.Start + t.Start, End: s.Start + t.End, Domain: true})
				continue
			}
			if x.isObject(sc, toks, i, inFrom[t.Start]) {
				out = append(out, Span{Start: s.Start + t.Start, End: s.Start + t.End})
			}
		}
	}
	return out
}

// isObject reports whether token i names an object; isRef is set where the
// statement names a relation.
func (x *Index) isObject(sc scope, toks []sqlparse.Token, i int, isRef bool) bool {
	t := toks[i]
	w, ok := name(t)
	if !ok || t.Kind == sqlparse.Ident && fbtypes.IsReserved(w) {
		return false
	}
	if i >= 2 && isPunct(toks[i-1], ".") {
		return x.isPackaged(sc, toks[i-2], w)
	}
	if !x.hasObject(w) {
		return false
	}
	if isRef {
		return true
	}
	if i > 0 && toks[i-1].Is("AS") {
		return false // the name of a result column
	}
	for _, r := range sc.refs {
		if r.alias == w {
			return false
		}
	}
	if i+1 < len(toks) && isPunct(toks[i+1], ".") {
		return true // TABLE.COLUMN, PACKAGE.ROUTINE
	}
	_, isField := x.fieldOfScope(sc, w)
	return !isField
}

func (x *Index) isDomain(t sqlparse.Token) bool {
	w, ok := name(t)
	return ok && x.domByName[w] != nil
}

func (x *Index) isPackaged(sc scope, pkg sqlparse.Token, member string) bool {
	q, ok := name(pkg)
	if !ok {
		return false
	}
	if _, ok := sc.relationFor(q); ok {
		return false
	}
	_, isProc := x.procedure(q, member)
	_, isFunc := x.function(q, member)
	return isProc || isFunc
}

func (x *Index) hasObject(w string) bool {
	return x.byName[w] != nil || x.funcByName[w] != nil || x.pkgByName[w] != nil || x.genByName[w] || x.excByName[w] != nil
}
