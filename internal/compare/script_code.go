package compare

import (
	"maps"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// change says what the script does with an object.
type change int

const (
	keep     change = iota
	create          // only in the source
	drop            // only in the target
	alter           // differs
	comments        // only the descriptions differ
)

// codeKinds are the kinds handled by stubs and CREATE OR ALTER.
var codeKinds = []meta.Kind{meta.KindView, meta.KindProcedure, meta.KindFunction, meta.KindPackage, meta.KindTrigger}

// prepareCode decides what happens to every object of the kinds that are
// not tables, domains or indices.
func (b *builder) prepareCode() {
	b.changes = map[meta.Kind]map[string]change{}
	for _, k := range []meta.Kind{
		meta.KindView, meta.KindProcedure, meta.KindFunction, meta.KindPackage, meta.KindTrigger,
		meta.KindGenerator, meta.KindException, meta.KindRole,
	} {
		if !b.on(k) {
			continue
		}
		m := map[string]change{}
		for _, name := range union(names(b.src, k), names(b.dst, k)) {
			if c := b.changeOf(k, name); c != keep {
				m[name] = c
			}
		}
		b.changes[k] = m
	}
}

func (b *builder) changeOf(k meta.Kind, name string) change {
	switch inSrc, inDst := b.src.Has(k, name), b.dst.Has(k, name); {
	case !inDst:
		return create
	case !inSrc:
		return drop
	}
	bare := meta.DefinitionOptions{}
	s, serr := ddlOf(b.src, k, name, bare)
	d, derr := ddlOf(b.dst, k, name, bare)
	if serr != nil || derr != nil {
		b.out.Blocked = append(b.out.Blocked, string(k)+" "+name+": не удалось построить DDL")
		return keep
	}
	if s != d {
		return alter
	}
	if b.o.Descriptions && !maps.Equal(commentsOf(b.src, k, name), commentsOf(b.dst, k, name)) {
		return comments
	}
	return keep
}

// sorted lists the names of a kind that undergo one of the changes.
func (b *builder) sorted(k meta.Kind, cs ...change) []string {
	var out []string
	for name, c := range b.changes[k] {
		if slices.Contains(cs, c) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// detach frees the target from the code that changes or goes: triggers
// are dropped, views, procedures and functions become stubs that read
// nothing and whose parameters use no domains, package bodies are dropped.
// Then nothing of it holds a table, a column, a domain or another routine.
func (b *builder) detach() {
	for _, name := range b.sorted(meta.KindTrigger, drop, alter) {
		b.sql("DROP TRIGGER " + ddl.Quote(name))
	}
	for _, k := range []meta.Kind{meta.KindView, meta.KindProcedure, meta.KindFunction} {
		for _, name := range b.sorted(k, drop, alter) {
			if st, err := b.dst.Stub(k, name, true); err == nil {
				b.stmt(st)
			}
		}
	}
	for _, name := range b.sorted(meta.KindPackage, drop, alter) {
		if p, ok := b.dst.Package(name); ok && p.Body != "" {
			b.sql("DROP PACKAGE BODY " + ddl.Quote(name))
		}
	}
	for _, name := range b.sorted(meta.KindView, drop) {
		b.sql("DROP VIEW " + ddl.Quote(name))
	}
}

// stubs gives new and changed procedures and functions their source
// headers with empty bodies, before the tables: constraints, computed
// columns and views may call them.
func (b *builder) stubs() {
	for _, k := range []meta.Kind{meta.KindFunction, meta.KindProcedure} {
		for _, name := range b.sorted(k, create, alter) {
			st, err := b.src.Stub(k, name, false)
			if err != nil {
				b.out.Blocked = append(b.out.Blocked, string(k)+" "+name+": устаревшая UDF не переносится")
				continue
			}
			b.stmt(st)
		}
	}
}

// code creates and alters the code of the source once the tables exist:
// package headers, views in the order they read each other, routines,
// package bodies, triggers.
func (b *builder) code() {
	for _, name := range b.sorted(meta.KindPackage, create, alter) {
		header, _, _ := b.src.PackageScript(name)
		b.object(meta.KindPackage, name, header)
	}
	for _, name := range b.src.ViewOrder() {
		if c := b.changes[meta.KindView][name]; c == create || c == alter {
			b.object(meta.KindView, name, b.definition(meta.KindView, name))
		}
	}
	for _, k := range []meta.Kind{meta.KindFunction, meta.KindProcedure} {
		for _, name := range b.sorted(k, create, alter) {
			if f, ok := b.src.Function(name); k == meta.KindFunction && ok && f.Module != "" {
				continue // blocked in stubs
			}
			b.object(k, name, b.definition(k, name))
		}
	}
	for _, name := range b.sorted(meta.KindPackage, create, alter) {
		_, body, _ := b.src.PackageScript(name)
		for _, st := range body {
			b.stmt(st)
		}
	}
	for _, name := range b.sorted(meta.KindTrigger, create, alter) {
		b.object(meta.KindTrigger, name, b.definition(meta.KindTrigger, name))
	}
	for _, k := range codeKinds {
		for _, name := range b.sorted(k, comments) {
			b.syncComments(k, name, false)
		}
	}
}

// dropCode drops the routines and packages only in the target, detached
// before.
func (b *builder) dropCode() {
	for _, name := range b.sorted(meta.KindProcedure, drop) {
		b.sql("DROP PROCEDURE " + ddl.Quote(name))
	}
	for _, name := range b.sorted(meta.KindFunction, drop) {
		if f, ok := b.dst.Function(name); ok && f.Module != "" {
			b.sql("DROP EXTERNAL FUNCTION " + ddl.Quote(name))
			continue
		}
		b.sql("DROP FUNCTION " + ddl.Quote(name))
	}
	for _, name := range b.sorted(meta.KindPackage, drop) {
		b.sql("DROP PACKAGE " + ddl.Quote(name))
	}
}

// definition is the DDL of a source object as CREATE OR ALTER, without
// comments: they follow apart.
func (b *builder) definition(k meta.Kind, name string) []meta.Statement {
	stmts, err := b.src.CreateScript(k, name)
	if err != nil {
		b.out.Blocked = append(b.out.Blocked, string(k)+" "+name+": не удалось построить DDL")
		return nil
	}
	if k == meta.KindView && len(stmts) > 0 {
		stmts[0].SQL = "CREATE OR ALTER VIEW " + strings.TrimPrefix(stmts[0].SQL, "CREATE VIEW ")
	}
	return stmts
}

// object adds the statements of an object but its comments, then the
// comments of the source.
func (b *builder) object(k meta.Kind, name string, stmts []meta.Statement) {
	for _, st := range stmts {
		if !strings.HasPrefix(st.SQL, "COMMENT ON ") {
			b.stmt(st)
		}
	}
	b.syncComments(k, name, true)
}

// syncComments brings the descriptions of an object in line with the
// source: all of them after the object was re-created, else those that
// differ; those only in the target are removed.
func (b *builder) syncComments(k meta.Kind, name string, all bool) {
	if !b.o.Descriptions {
		return
	}
	src, dst := commentsOf(b.src, k, name), commentsOf(b.dst, k, name)
	for _, key := range sortedKeys(src) {
		if all || dst[key] != src[key] {
			b.sql(key + " IS " + src[key])
		}
	}
	for _, key := range sortedKeys(dst) {
		if _, ok := src[key]; !ok {
			b.sql(key + " IS NULL")
		}
	}
}

// commentsOf maps "COMMENT ON <what> <name>" to the quoted description,
// for the COMMENT ON statements of an object's DDL.
func commentsOf(s *meta.Schema, k meta.Kind, name string) map[string]string {
	out := map[string]string{}
	if !s.Has(k, name) {
		return out
	}
	stmts, err := s.Definition(k, name, meta.DefinitionOptions{Comments: true})
	if err != nil {
		return out
	}
	for _, st := range stmts {
		if !strings.HasPrefix(st.SQL, "COMMENT ON ") {
			continue
		}
		if key, value, ok := strings.Cut(st.SQL, " IS "); ok {
			out[key] = value
		}
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
