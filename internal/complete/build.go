package complete

import (
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Groups order items of equal match quality.
const (
	gJoin = iota - 3 // by a foreign key
	gJoinChild
	gKeyword // keywords where a value is complete
	gFirst
	gSecond
	gThird
	gFourth
	gFifth
	gSixth
	gLast
	gRest // keywords that hardly fit
)

type cand struct {
	Item
	name  string // what the typed prefix is matched against
	group int
	order int // within the group
}

type builder struct {
	x     *Index
	c     cursorCtx
	cands []cand
	// linked is set when a foreign key gave something to offer.
	linked bool
}

func (b *builder) add(group int, name, kind, detail string) {
	ins := b.ident(name)
	b.cands = append(b.cands, cand{Item: Item{Label: ins, Kind: kind, Detail: detail, Insert: ins}, name: name, group: group})
}

func (b *builder) addSnippet(group int, name, kind, detail, snippet string) {
	label := b.ident(name)
	b.cands = append(b.cands, cand{
		Item: Item{Label: label, Kind: kind, Detail: detail, Insert: snippet, Snippet: true},
		name: name, group: group,
	})
}

// ident quotes a name if needed and follows the user's case for bare ones.
func (b *builder) ident(name string) string {
	q := fbtypes.QuoteIdent(name)
	if q == name && b.c.lower {
		return strings.ToLower(name)
	}
	return q
}

func (b *builder) keyword(s string) string {
	if b.c.lower {
		return strings.ToLower(s)
	}
	return s
}

func (b *builder) build() {
	if f, ok := b.handlers()[b.c.kind]; ok {
		f()
	}
}

func (b *builder) handlers() map[ctxKind]func() {
	return map[ctxKind]func(){
		ctxStart: func() {
			b.keywords(gFirst, starters)
			if b.c.inPSQL {
				b.variables(gSecond)
			}
		},
		ctxKeywords: func() { b.keywords(gFirst, b.c.follow) },
		ctxRelations: func() {
			b.relations(true)
			if b.c.inPSQL {
				b.locals(gSecond, KindProcedure)
			}
		},
		ctxTables: func() { b.relations(false) },
		ctxViews:  b.views,
		ctxProcedures: func() {
			b.locals(gFirst, KindProcedure)
			b.procedures(gFirst, b.c.execute)
			b.packages(gSecond)
		},
		ctxFunctions: func() { b.functions(gFirst); b.packages(gSecond) },
		ctxPackages:  func() { b.packages(gFirst) },
		ctxGenerators: func() {
			for _, g := range b.x.generators {
				b.add(gFirst, g, KindGenerator, "генератор")
			}
		},
		ctxExceptions: func() {
			for _, e := range b.x.exceptions {
				b.add(gFirst, e.Name, KindException, e.Message)
			}
		},
		ctxColumns: b.columns,
		ctxExpression: func() {
			if b.c.inPSQL {
				b.variables(gFirst)
				b.locals(gFirst, KindFunction)
			}
			b.functions(gFirst)
			b.builtins(gSecond)
			b.keywords(gThird, nil)
		},
		ctxInsertColumns: func() {
			if r, ok := b.x.lookupRelation(b.c.relation); ok {
				b.fields(gFirst, r, "")
			}
		},
		ctxQualified: b.qualified,
		ctxPhrase:    b.phrase,
		ctxVariables: func() { b.variables(gFirst) },
		ctxPSQL:      b.psqlExpression,
		ctxTypes:     b.types,
		ctxDomains:   func() { b.domains(gFirst) },
	}
}

// keywords adds the keywords of the server version: the preferred in their
// order as group, the rest last. Without preferred all of them are in group.
func (b *builder) keywords(group int, preferred []string) {
	order := make(map[string]int, len(preferred))
	for i, w := range preferred {
		if _, ok := order[w]; !ok {
			order[w] = i
		}
	}
	for _, k := range keywords {
		if k.since > b.x.major {
			continue
		}
		n, ok := order[k.text]
		g := group
		if !ok && preferred != nil {
			g = gRest
		}
		b.addKeyword(g, n, k.text)
	}
}

func (b *builder) addKeyword(group, order int, text string) {
	k := b.keyword(text)
	b.cands = append(b.cands, cand{Item: Item{Label: k, Kind: KindKeyword, Insert: k}, name: text, group: group, order: order})
}

// phrase offers only the words that go on with the last one.
func (b *builder) phrase() {
	for i, w := range b.c.follow {
		b.addKeyword(gFirst, i, w)
	}
}

func (b *builder) builtins(group int) {
	for _, f := range builtins {
		if f.since > b.x.major {
			continue
		}
		name := b.keyword(f.text)
		b.cands = append(b.cands, cand{
			Item: Item{Label: name, Kind: KindBuiltin, Detail: f.text + f.sig, Insert: escapeSnippet(name) + "($0)", Snippet: true},
			name: f.text, group: group,
		})
	}
}

// relations offers tables and views; with procs, selectable procedures too.
// System relations come last.
func (b *builder) relations(procs bool) {
	for _, r := range b.x.relations {
		g := gFirst
		if r.system {
			g = gFifth
		}
		b.add(g, r.name, r.kind, relationDetail(r))
	}
	if !procs {
		return
	}
	for _, p := range b.x.procs {
		if p.Kind == meta.ProcedureExecutable || p.System {
			continue
		}
		b.routine(gSecond, p.Name, KindProcedure, procSignature(p), p.Inputs)
	}
	b.packages(gThird)
}

func relationDetail(r *relation) string {
	kind := "таблица"
	if r.kind == KindView {
		kind = "представление"
	}
	if r.desc != "" {
		return kind + " — " + r.desc
	}
	return kind
}

func (b *builder) views() {
	for _, r := range b.x.relations {
		if r.kind == KindView && !r.system {
			b.add(gFirst, r.name, KindView, relationDetail(r))
		}
	}
}

func (b *builder) procedures(group int, withArgs bool) {
	for _, p := range b.x.procs {
		if p.System {
			continue
		}
		if withArgs {
			b.routine(group, p.Name, KindProcedure, procSignature(p), p.Inputs)
		} else {
			b.add(group, p.Name, KindProcedure, procSignature(p))
		}
	}
}

func (b *builder) functions(group int) {
	for _, f := range b.x.funcs {
		if !f.System {
			b.routine(group, f.Name, KindFunction, funcSignature(f), f.Inputs)
		}
	}
}

func (b *builder) packages(group int) {
	for _, p := range b.x.packages {
		if !p.System {
			b.add(group, p.Name, KindPackage, "пакет")
		}
	}
}

// routine adds a call with its input parameters as snippet placeholders.
func (b *builder) routine(group int, name, kind, detail string, inputs []*meta.Param) {
	if len(inputs) == 0 {
		b.add(group, name, kind, detail)
		return
	}
	args := make([]string, len(inputs))
	for i, p := range inputs {
		n, arg := strconv.Itoa(i+1), ""
		if p.Name == "" { // an argument of a legacy UDF
			arg = "arg" + n
		} else {
			arg = escapeSnippet(b.ident(p.Name))
		}
		args[i] = "${" + n + ":" + arg + "}"
	}
	b.addSnippet(group, name, kind, detail, escapeSnippet(b.ident(name))+"("+strings.Join(args, ", ")+")")
}

func (b *builder) fields(group int, r *relation, owner string) {
	for _, f := range r.fields {
		detail := f.typ
		if owner != "" {
			detail += " · " + owner
		}
		b.add(group, f.name, KindField, detail)
	}
}

// columns offers what fits in an expression of a statement with relations.
func (b *builder) columns() {
	kw := gLast
	if b.c.afterTerm {
		kw = gKeyword
	}
	for _, r := range b.c.sc.refs {
		rel, known := b.x.lookupRelation(r.relation)
		switch {
		case r.alias != "":
			b.add(gFirst, r.alias, KindAlias, "алиас "+r.relation)
		case known:
			b.add(gThird, rel.name, rel.kind, relationDetail(rel))
		}
		if known {
			owner := r.alias
			if owner == "" {
				owner = rel.name
			}
			b.fields(gSecond, rel, owner)
		}
	}
	if b.c.sc.triggerTable != "" {
		b.cands = append(b.cands,
			cand{Item: Item{Label: b.keyword("NEW"), Kind: KindAlias, Detail: "новая запись " + b.c.sc.triggerTable, Insert: b.keyword("NEW")}, name: "NEW", group: gFirst},
			cand{Item: Item{Label: b.keyword("OLD"), Kind: KindAlias, Detail: "старая запись " + b.c.sc.triggerTable, Insert: b.keyword("OLD")}, name: "OLD", group: gFirst})
	}
	if b.c.inPSQL {
		b.variables(gThird)
		b.locals(gFourth, KindFunction)
	}
	b.functions(gFourth)
	b.packages(gFifth)
	b.builtins(gSixth)
	b.keywords(kw, b.c.follow)
}

// qualified completes after "name.": fields of an alias or relation,
// NEW/OLD in a trigger, routines of a package.
func (b *builder) qualified() {
	q := b.c.qualifier
	if (q == "NEW" || q == "OLD") && b.c.sc.triggerTable != "" {
		if r, ok := b.x.lookupRelation(b.c.sc.triggerTable); ok {
			b.fields(gFirst, r, "")
		}
		return
	}
	if relName, ok := b.c.sc.relationFor(q); ok {
		if r, ok := b.x.lookupRelation(relName); ok {
			b.fields(gFirst, r, "")
		}
		return
	}
	if r, ok := b.x.lookupRelation(q); ok {
		b.fields(gFirst, r, "")
		return
	}
	if p, ok := b.x.pkgByName[q]; ok {
		for _, pr := range p.Procedures {
			if !pr.Private {
				b.routine(gFirst, pr.Name, KindProcedure, procSignature(pr), pr.Inputs)
			}
		}
		for _, f := range p.Functions {
			if !f.Private {
				b.routine(gFirst, f.Name, KindFunction, funcSignature(f), f.Inputs)
			}
		}
	}
}

// escapeSnippet keeps $, } and \ of names literal in a Monaco snippet.
func escapeSnippet(s string) string {
	return strings.NewReplacer(`\`, `\\`, `$`, `\$`, `}`, `\}`).Replace(s)
}
