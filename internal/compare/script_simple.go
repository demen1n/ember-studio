package compare

import (
	"strconv"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// simpleKinds depend on nothing: sequences, exceptions, roles.
var simpleKinds = []meta.Kind{meta.KindGenerator, meta.KindException, meta.KindRole}

// createSimple creates and alters sequences, exceptions and roles, before
// the code that uses them.
func (b *builder) createSimple() {
	for _, k := range simpleKinds {
		for _, name := range b.sorted(k, create) {
			b.object(k, name, b.definition(k, name))
		}
		for _, name := range b.sorted(k, comments) {
			b.syncComments(k, name, false)
		}
	}
	for _, name := range b.sorted(meta.KindGenerator, alter) {
		b.alterGenerator(name)
	}
	for _, name := range b.sorted(meta.KindException, alter) {
		e, _ := b.src.Exception(name)
		b.sql("CREATE OR ALTER EXCEPTION " + ddl.Quote(name) + " " + fbtypes.QuoteString(e.Message))
		b.syncComments(meta.KindException, name, false)
	}
}

// alterGenerator changes the increment of a sequence.
func (b *builder) alterGenerator(name string) {
	g, _ := b.src.Generator(name)
	b.sql("ALTER SEQUENCE " + ddl.Quote(name) + " INCREMENT BY " + strconv.FormatInt(g.Increment, 10))
	b.syncComments(meta.KindGenerator, name, false)
}

// dropSimple drops the sequences, exceptions and roles only in the
// target, once no code uses them.
func (b *builder) dropSimple() {
	for _, name := range b.sorted(meta.KindException, drop) {
		b.sql("DROP EXCEPTION " + ddl.Quote(name))
	}
	for _, name := range b.sorted(meta.KindGenerator, drop) {
		b.danger("DROP SEQUENCE "+ddl.Quote(name), "последовательность "+name+" удаляется вместе с текущим значением")
	}
	for _, name := range b.sorted(meta.KindRole, drop) {
		b.danger("DROP ROLE "+ddl.Quote(name), "роль "+name+" удаляется вместе с правами, выданными ей и через неё")
	}
}
