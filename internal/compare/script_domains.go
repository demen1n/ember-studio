package compare

import (
	"slices"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// prepareDomains finds the domains whose type the script changes. The
// server refuses that while a column of the domain is in a primary, unique
// or foreign key.
func (b *builder) prepareDomains() {
	b.retypes = map[string]bool{}
	if !b.on(meta.KindDomain) {
		return
	}
	for _, name := range names(b.dst, meta.KindDomain) {
		dd, _ := b.dst.Domain(name)
		if sd, ok := b.src.Domain(name); ok && ddl.DomainRetypes(b.domain(b.dst, dd), b.domain(b.src, sd)) {
			b.retypes[name] = true
		}
	}
}

// onRetyped reports whether one of the columns of a target table is on a
// domain whose type changes.
func (b *builder) onRetyped(t *ddl.Table, cols []string) bool {
	return slices.ContainsFunc(cols, func(name string) bool {
		c := column(t, name)
		return c != nil && b.retypes[c.Domain]
	})
}

// dropDomainKeys drops the primary and unique keys over domains whose type
// changes; their foreign keys are dropped by then. The keys leave the
// model of the target too, so that the tables phase adds them back.
func (b *builder) dropDomainKeys() {
	for _, name := range names(b.dst, meta.KindTable) {
		t := b.dstT[name]
		drop := func(k ddl.Key) bool {
			if !b.onRetyped(t, k.Columns) {
				return false
			}
			b.sql("ALTER TABLE " + ddl.Quote(name) + " DROP CONSTRAINT " + ddl.Quote(k.Name))
			return true
		}
		t.Uniques = slices.DeleteFunc(t.Uniques, drop)
		if t.PrimaryKey != nil && drop(*t.PrimaryKey) {
			t.PrimaryKey = nil
		}
	}
}

// inKey reports whether a column of the target on a domain is in a key.
func (b *builder) inKey(domain string) bool {
	on := func(t *ddl.Table, cols []string) bool {
		return slices.ContainsFunc(cols, func(name string) bool {
			c := column(t, name)
			return c != nil && c.Domain == domain
		})
	}
	for name, t := range b.dstT {
		if t.PrimaryKey != nil && on(t, t.PrimaryKey.Columns) ||
			slices.ContainsFunc(t.Uniques, func(k ddl.Key) bool { return on(t, k.Columns) }) ||
			slices.ContainsFunc(b.dstFK[name], func(fk ddl.ForeignKey) bool { return on(t, fk.Columns) }) {
			return true
		}
	}
	return false
}
