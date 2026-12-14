package compare

import (
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Script brings the target in line with the source. Statements run in
// order; Blocked lists changes the server refuses, left out; Warnings are
// what may fail on data. Pending names the chosen kinds the script does
// not cover yet.
type Script struct {
	Statements []ddl.Statement `json:"statements"`
	Blocked    []string        `json:"blocked"`
	Warnings   []string        `json:"warnings"`
	Pending    []meta.Kind     `json:"pending"`
}

// scripted are the kinds the script covers so far.
var scripted = []meta.Kind{meta.KindDomain, meta.KindTable, meta.KindIndex}

// BuildScript builds the script that brings dst in line with src on a
// server of a major version. The order avoids dependencies between
// tables: foreign keys are dropped first and added last, indices are
// dropped before the tables change and created after.
func BuildScript(src, dst *meta.Schema, o Options, major int) Script {
	kinds := o.Kinds
	if len(kinds) == 0 {
		kinds = Kinds
	}
	b := &builder{src: src, dst: dst, o: o, major: major, kinds: kinds}
	b.prepareTables()
	if b.on(meta.KindTable) {
		b.dropForeignKeys()
	}
	if b.on(meta.KindIndex) {
		b.dropIndices()
	}
	if b.on(meta.KindDomain) {
		b.domains(false)
	}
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
	for _, k := range kinds {
		if !slices.Contains(scripted, k) {
			b.out.Pending = append(b.out.Pending, k)
		}
	}
	return b.out
}

// Text renders the script for the script runner: blocked changes and
// warnings as comments on top, dangerous statements with their reason.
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
	for _, st := range s.Statements {
		if st.Danger != "" {
			b.WriteString("-- ОПАСНО: " + oneLine(st.Danger) + "\n")
		}
		b.WriteString(st.SQL + ";\n\n")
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
	// Table models without indices and foreign keys, by name; nil where
	// the table is missing. Source constraints carry target names.
	srcT, dstT map[string]*ddl.Table
	srcFK      map[string][]ddl.ForeignKey
	dstFK      map[string][]ddl.ForeignKey
}

func (b *builder) on(k meta.Kind) bool { return slices.Contains(b.kinds, k) }

func (b *builder) add(p ddl.Plan) {
	b.out.Statements = append(b.out.Statements, p.Statements...)
	b.out.Blocked = append(b.out.Blocked, p.Blocked...)
	b.out.Warnings = append(b.out.Warnings, p.Warnings...)
}

func (b *builder) sql(s string) { b.out.Statements = append(b.out.Statements, ddl.Statement{SQL: s}) }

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
