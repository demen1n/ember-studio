package complete

import (
	"strings"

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
	dom     *meta.Domain
	v       *variable // a PSQL parameter or variable
	sub     *routine  // a subroutine or a routine of the package body
	at      int       // for v and sub: offset of the declaration in the text
	builtin word
}

// word is the name under the cursor.
type wordInfo struct {
	name, qualifier string
	colon           bool // :name, a PSQL variable in SQL
	idx             int  // index of its token
}

// wordAt finds the identifier at a byte offset of toks and the qualifier
// before it ("A" for A.B), if any.
func wordAt(toks []sqlparse.Token, offset int) (wordInfo, bool) {
	for i, t := range toks {
		if t.Start > offset || t.End < offset {
			continue
		}
		if t.Kind == sqlparse.NamedParam {
			return wordInfo{name: strings.ToUpper(t.Text[1:]), colon: true, idx: i}, true
		}
		w, isName := name(t)
		if !isName {
			continue
		}
		wi := wordInfo{name: w, idx: i}
		if i >= 2 && isPunct(toks[i-1], ".") {
			wi.qualifier, _ = name(toks[i-2])
		}
		return wi, true
	}
	return wordInfo{}, false
}

// resolve tells what the name at offset of text refers to.
func (x *Index) resolve(text string, offset int) (target, bool) {
	offset = min(max(offset, 0), len(text))
	stmt, base := statementAround(text, offset)
	if s, b := statementAt(text, offset); b >= 0 {
		stmt, base = s, b // hover may point anywhere in a statement
	}
	toks := meaningful(sqlparse.Lex(stmt))
	w, ok := wordAt(toks, offset-base)
	if !ok {
		return target{}, false
	}
	// Where a type is written, a domain goes before a variable or a table of its name.
	if d := x.domByName[w.name]; d != nil && w.qualifier == "" && typePositions(toks)[w.idx] {
		return target{kind: KindDomain, name: w.name, dom: d}, true
	}
	sc := scanScope(toks)
	if w.qualifier != "" {
		return x.resolveQualified(sc, w.qualifier, w.name)
	}
	r := sc.routineAt(offset - base)
	if t, ok := localTarget(sc, r, toks, w); ok {
		t.at += base
		return t, true
	}
	t, ok := x.resolveName(sc, w.name)
	if !ok && r != nil { // a variable in SQL, where no field has the name
		if v := r.variable(w.name); v != nil {
			return target{kind: KindVariable, name: v.name, v: v, at: v.at + base}, true
		}
	}
	return t, ok
}

// localTarget resolves a name declared in the statement: a variable of the
// routine at the cursor where PSQL is expected, or a subroutine.
func localTarget(sc scope, r *routine, toks []sqlparse.Token, w wordInfo) (target, bool) {
	if r != nil {
		if v := r.variable(w.name); v != nil && (w.colon || psqlAt(toks, w.idx, r)) {
			return target{kind: KindVariable, name: v.name, v: v, at: v.at}, true
		}
	}
	if w.colon {
		return target{}, false
	}
	for _, l := range sc.locals() {
		if l.name == w.name {
			return target{kind: l.kind, name: l.name, sub: l, at: l.at}, true
		}
	}
	return target{}, false
}

// psqlAt reports whether the token at i stands where PSQL, not SQL, is
// written: in a header, a declaration or a PSQL statement of r.
func psqlAt(toks []sqlparse.Token, i int, r *routine) bool {
	if r.body < 0 || toks[i].Start < r.body {
		return true
	}
	clause, _ := clauseAt(psqlStatement(toks[:i], r.body))
	return clause == ""
}

// variable finds a parameter or variable of r by name.
func (r *routine) variable(n string) *variable {
	for i := range r.vars {
		if r.vars[i].name == n {
			return &r.vars[i]
		}
	}
	return nil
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
	if d, ok := x.domByName[w]; ok {
		return target{kind: KindDomain, name: w, dom: d}, true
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

// KindLocal is a definition in the text itself: a PSQL variable or
// subroutine. Definition.Offset tells where.
const KindLocal = "local"

// Definition is an object to open from the editor, or a place in the text.
type Definition struct {
	Kind   string `json:"kind"` // table, view, procedure, function, package, generator, exception, domain, local
	Name   string `json:"name"`
	Offset int    `json:"offset"` // for local: byte offset of the declaration in the text
	// A routine of the package, when the name refers to one.
	Member     string `json:"member"`
	MemberKind string `json:"memberKind"` // procedure or function
}

// Definition finds the object the name at offset refers to: the relation
// of an alias or a field, the package of a packaged routine.
func (x *Index) Definition(text string, offset int) (Definition, bool) {
	t, ok := x.resolve(text, offset)
	if !ok {
		return Definition{}, false
	}
	if t.v != nil || t.sub != nil {
		return Definition{Kind: KindLocal, Name: t.name, Offset: t.at}, true
	}
	switch t.kind {
	case KindPackage:
		d := Definition{Kind: t.kind, Name: t.name}
		if t.proc != nil {
			d.Member, d.MemberKind = t.proc.Name, KindProcedure
		} else if t.fn != nil {
			d.Member, d.MemberKind = t.fn.Name, KindFunction
		}
		return d, true
	case KindField:
		if t.rel == nil {
			return Definition{}, false
		}
		return Definition{Kind: t.rel.kind, Name: t.rel.name}, true
	case KindTable, KindView, KindProcedure, KindFunction, KindGenerator, KindException, KindDomain:
		return Definition{Kind: t.kind, Name: t.name}, true
	default:
		return Definition{}, false
	}
}
