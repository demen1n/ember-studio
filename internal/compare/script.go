package compare

import (
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Script brings the target in line with the source. Statements run in
// order; Blocked lists changes the server refuses, left out; Warnings are
// what may fail on data.
type Script struct {
	Statements []Statement `json:"statements"`
	Blocked    []string    `json:"blocked"`
	Warnings   []string    `json:"warnings"`
}

// Statement is a statement of the script. Danger explains why it may lose
// data; PSQL ones need SET TERM around them.
type Statement struct {
	SQL    string `json:"sql"`
	Danger string `json:"danger"`
	PSQL   bool   `json:"psql"`
}

// BuildScript builds the script that brings dst in line with src on a
// server of a major version. Privileges that the source lacks are revoked
// first and those that the target lacks are granted last; between them, in
// phases:
//
//  1. Code that changes or goes lets go of everything: triggers are
//     dropped, views, procedures and functions become stubs that read
//     nothing, package bodies are dropped; views only in the target go.
//  2. Sequences, exceptions and roles are created and altered.
//  3. Foreign keys that the source lacks or that stand in the way of a
//     changing key, and indices to re-create are dropped; domains are
//     created and altered; new and changed routines get their headers as
//     stubs; tables change; domains only in the target go; indices and
//     foreign keys are created.
//  4. Package headers, views in the order they read each other, routines,
//     package bodies and triggers get their source DDL.
//  5. Routines, packages, exceptions, sequences and roles only in the
//     target go.
//
// So no statement meets an object of the target that still uses what it
// changes, and no object is created before what it uses.
func BuildScript(src, dst *meta.Schema, o Options, major int) Script {
	kinds := o.Kinds
	if len(kinds) == 0 {
		kinds = Kinds
	}
	b := &builder{src: src, dst: dst, o: o, major: major, kinds: kinds}
	b.prepareTables()
	b.prepareCode()
	if b.on(KindGrant) {
		b.revokes()
	}
	b.detach()
	b.createSimple()
	b.structure()
	b.code()
	b.dropCode()
	b.dropSimple()
	if b.on(KindGrant) {
		b.grants()
	}
	return b.out
}

// structure changes domains, tables and indices.
func (b *builder) structure() {
	if b.on(meta.KindTable) {
		b.dropForeignKeys()
	}
	if b.on(meta.KindIndex) {
		b.dropIndices()
	}
	if b.on(meta.KindDomain) {
		b.domains(false)
	}
	b.stubs()
	if b.on(meta.KindTable) {
		b.tables()
	}
	if b.on(meta.KindDomain) {
		b.domains(true)
	}
	if b.on(meta.KindIndex) {
		b.createIndices()
	}
	if b.on(meta.KindTable) {
		b.addForeignKeys()
	}
}

// Text renders the script for the script runner: blocked changes and
// warnings as comments on top, dangerous statements with their reason,
// PSQL inside SET TERM.
func (s Script) Text() string {
	var b strings.Builder
	for _, x := range s.Blocked {
		b.WriteString("-- НЕ ВЫПОЛНЯЕТСЯ: " + oneLine(x) + "\n")
	}
	for _, x := range s.Warnings {
		b.WriteString("-- ВНИМАНИЕ: " + oneLine(x) + "\n")
	}
	if len(s.Blocked)+len(s.Warnings) > 0 {
		b.WriteString("\n")
	}
	term := false
	for _, st := range s.Statements {
		if st.PSQL != term {
			term = st.PSQL
			if term {
				b.WriteString("SET TERM ^ ;\n\n")
			} else {
				b.WriteString("SET TERM ; ^\n\n")
			}
		}
		if st.Danger != "" {
			b.WriteString("-- ОПАСНО: " + oneLine(st.Danger) + "\n")
		}
		end := ";"
		if st.PSQL {
			end = "^"
		}
		b.WriteString(st.SQL + end + "\n\n")
	}
	if term {
		b.WriteString("SET TERM ; ^\n")
	}
	return b.String()
}

func oneLine(s string) string { return strings.ReplaceAll(s, "\n", " ") }

type builder struct {
	src, dst *meta.Schema
	o        Options
	major    int
	kinds    []meta.Kind
	out      Script
	// What happens to the objects of the other kinds, by kind and name;
	// those that stay as they are are left out.
	changes map[meta.Kind]map[string]change
	// Table models without indices and foreign keys, by name; nil where
	// the table is missing. Source constraints carry target names.
	srcT, dstT map[string]*ddl.Table
	srcFK      map[string][]ddl.ForeignKey
	dstFK      map[string][]ddl.ForeignKey
	readd      map[string]bool        // table NUL foreign key: dropped on the way, to add again
	granted    map[right][]meta.Grant // privileges left in the target after the revokes
}

func (b *builder) on(k meta.Kind) bool { return slices.Contains(b.kinds, k) }

func (b *builder) add(p ddl.Plan) {
	for _, st := range p.Statements {
		b.out.Statements = append(b.out.Statements, Statement{SQL: st.SQL, Danger: st.Danger})
	}
	b.out.Blocked = append(b.out.Blocked, p.Blocked...)
	b.out.Warnings = append(b.out.Warnings, p.Warnings...)
}

func (b *builder) sql(s string) { b.out.Statements = append(b.out.Statements, Statement{SQL: s}) }

func (b *builder) danger(s, why string) {
	b.out.Statements = append(b.out.Statements, Statement{SQL: s, Danger: why})
}

func (b *builder) stmt(st meta.Statement) {
	b.out.Statements = append(b.out.Statements, Statement{SQL: st.SQL, PSQL: st.PSQL})
}

// domains creates and alters domains, or, with drop, drops those only in
// the target: after the tables stopped using them.
func (b *builder) domains(drop bool) {
	for _, name := range union(names(b.src, meta.KindDomain), names(b.dst, meta.KindDomain)) {
		sd, sok := b.src.Domain(name)
		dd, dok := b.dst.Domain(name)
		switch {
		case drop && !sok:
			b.add(ddl.DropDomain(name))
		case drop:
		case !dok:
			b.add(ddl.DiffDomain(nil, b.domain(b.src, sd), b.major))
		case sok:
			b.add(ddl.DiffDomain(b.domain(b.dst, dd), b.domain(b.src, sd), b.major))
			if sd.Type != dd.Type {
				b.keyDomain(name)
			}
		}
	}
}

// keyDomain warns about the key columns on a domain whose type changes:
// the server does not change it under a primary, unique or foreign key.
func (b *builder) keyDomain(domain string) {
	for _, name := range names(b.dst, meta.KindTable) {
		t := b.dstT[name]
		keys := slices.Clone(t.Uniques)
		if t.PrimaryKey != nil {
			keys = append(keys, *t.PrimaryKey)
		}
		for _, fk := range b.dstFK[name] {
			keys = append(keys, ddl.Key{Columns: fk.Columns})
		}
		for _, k := range keys {
			for _, c := range k.Columns {
				if col := column(t, c); col != nil && col.Domain == domain {
					b.out.Warnings = append(b.out.Warnings, "домен "+domain+" меняет тип, а столбец "+name+"."+c+
						" на нём входит в ключ: сервер откажет — снимите ключ на время смены типа")
					return
				}
			}
		}
	}
}

func (b *builder) domain(s *meta.Schema, d *meta.Domain) *ddl.Domain {
	m := ddl.DomainFromMeta(s, d)
	if !b.o.Descriptions {
		m.Description = ""
	}
	return m
}

// tables creates, alters and drops tables, without indices and foreign
// keys.
func (b *builder) tables() {
	for _, name := range union(names(b.src, meta.KindTable), names(b.dst, meta.KindTable)) {
		st, dt := b.srcT[name], b.dstT[name]
		switch {
		case dt == nil:
			b.add(ddl.Diff(nil, st, b.major))
		case st != nil:
			b.add(ddl.Diff(dt, st, b.major))
		}
	}
	for _, name := range names(b.dst, meta.KindTable) {
		if b.srcT[name] == nil {
			b.add(ddl.DropTable(name))
		}
	}
}
