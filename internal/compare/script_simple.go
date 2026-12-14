package compare

import (
	"fmt"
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

// alterGenerator changes the increment of a sequence. The server changes
// its START WITH only by re-creating it, which loses the current value.
func (b *builder) alterGenerator(name string) {
	s, _ := b.src.Generator(name)
	d, _ := b.dst.Generator(name)
	if s.Increment != d.Increment {
		b.sql("ALTER SEQUENCE " + ddl.Quote(name) + " INCREMENT BY " + strconv.FormatInt(s.Increment, 10))
	}
	if s.Start != d.Start {
		b.out.Blocked = append(b.out.Blocked, fmt.Sprintf(
			"последовательность %s: START WITH %d вместо %d меняется только пересозданием, а оно сбрасывает текущее значение",
			name, s.Start, d.Start))
	}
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
