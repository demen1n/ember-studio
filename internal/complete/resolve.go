package complete

import (
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// target is what a name under the cursor refers to.
type target struct {
	kind    string // Kind* constant
	name    string // object name; the package for packaged routines
	alias   string // set when the word is an alias
	rel     *relation
	field   *field
	proc    *meta.Procedure
	fn      *meta.Function
	pkg     *meta.Package
	exc     *meta.Exception
	builtin word
}

// wordAt finds the identifier at a byte offset of stmt and the qualifier
// before it ("A" for A.B), if any.
func wordAt(stmt string, offset int) (word, qualifier string, ok bool) {
	toks := meaningful(sqlparse.Lex(stmt))
	for i, t := range toks {
		if t.Start > offset || t.End < offset {
			continue
		}
		w, isName := name(t)
		if !isName {
			continue
		}
		if i >= 2 && isPunct(toks[i-1], ".") {
			qualifier, _ = name(toks[i-2])
		}
		return w, qualifier, true
	}
	return "", "", false
}

// resolve tells what the name at offset of text refers to.
func (x *Index) resolve(text string, offset int) (target, bool) {
	offset = min(max(offset, 0), len(text))
	stmt, base := statementAround(text, offset)
	if s, b := statementAt(text, offset); b >= 0 {
		stmt, base = s, b // hover may point anywhere in a statement
	}
	w, q, ok := wordAt(stmt, offset-base)
	if !ok {
		return target{}, false
	}
	sc := scanScope(meaningful(sqlparse.Lex(stmt)))
	if q != "" {
		return x.resolveQualified(sc, q, w)
	}
	return x.resolveName(sc, w)
}

// statementAt returns the whole statement around offset, -1 if none.
func statementAt(text string, offset int) (string, int) {
	for _, s := range sqlparse.Split(text) {
		if s.Start <= offset && offset <= s.End {
			return s.Text, s.Start
		}
	}
	return "", -1
}

func (x *Index) resolveQualified(sc scope, q, w string) (target, bool) {
	relName := ""
	switch {
	case (q == "NEW" || q == "OLD") && sc.triggerTable != "":
		relName = sc.triggerTable
	default:
		if r, ok := sc.relationFor(q); ok {
			relName = r
		} else if _, ok := x.lookupRelation(q); ok {
			relName = q
		}
	}
	if r, ok := x.lookupRelation(relName); ok {
		for i := range r.fields {
			if r.fields[i].name == w {
				return target{kind: KindField, name: r.name, rel: r, field: &r.fields[i]}, true
			}
		}
		return target{}, false
	}
	if p, ok := x.procedure(q, w); ok {
		return target{kind: KindPackage, name: q, proc: p}, true
	}
	if f, ok := x.function(q, w); ok {
		return target{kind: KindPackage, name: q, fn: f}, true
	}
	return target{}, false
}

func (x *Index) resolveName(sc scope, w string) (target, bool) {
	for _, r := range sc.refs {
		if r.alias != w {
			continue
		}
		rel, _ := x.lookupRelation(r.relation)
		t := target{kind: KindAlias, alias: w, name: r.relation, rel: rel}
		if rel != nil {
			t.kind = rel.kind
		}
		return t, true
	}
	if r, ok := x.lookupRelation(w); ok {
		return target{kind: r.kind, name: r.name, rel: r, proc: r.proc}, true
	}
	if f, ok := x.function("", w); ok {
		return target{kind: KindFunction, name: w, fn: f}, true
	}
	if p, ok := x.pkgByName[w]; ok {
		return target{kind: KindPackage, name: w, pkg: p}, true
	}
	if x.genByName[w] {
		return target{kind: KindGenerator, name: w}, true
	}
	if e, ok := x.excByName[w]; ok {
		return target{kind: KindException, name: w, exc: e}, true
	}
	if b, ok := builtinByName(w, x.major); ok {
		return target{kind: KindBuiltin, name: w, builtin: b}, true
	}
	return x.fieldOfScope(sc, w)
}

// fieldOfScope finds an unqualified field among the statement relations.
func (x *Index) fieldOfScope(sc scope, w string) (target, bool) {
	for _, r := range sc.refs {
		rel, ok := x.lookupRelation(r.relation)
		if !ok {
			continue
		}
		for i := range rel.fields {
			if rel.fields[i].name == w {
				return target{kind: KindField, name: rel.name, rel: rel, field: &rel.fields[i]}, true
			}
		}
	}
	return target{}, false
}

// Definition is an object to open from the editor.
type Definition struct {
	Kind string `json:"kind"` // table, view, procedure, function, package, generator, exception
	Name string `json:"name"`
}

// Definition finds the object the name at offset refers to: the relation
// of an alias or a field, the package of a packaged routine.
func (x *Index) Definition(text string, offset int) (Definition, bool) {
	t, ok := x.resolve(text, offset)
	if !ok {
		return Definition{}, false
	}
	switch t.kind {
	case KindField:
		if t.rel == nil {
			return Definition{}, false
		}
		return Definition{Kind: t.rel.kind, Name: t.rel.name}, true
	case KindTable, KindView, KindProcedure, KindFunction, KindPackage, KindGenerator, KindException:
		return Definition{Kind: t.kind, Name: t.name}, true
	default:
		return Definition{}, false
	}
}
