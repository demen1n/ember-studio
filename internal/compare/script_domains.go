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
	b.retypes, b.keepTypes = map[string]bool{}, map[string]bool{}
	if !b.on(meta.KindDomain) {
		return
	}
	for _, name := range names(b.dst, meta.KindDomain) {
		dd, _ := b.dst.Domain(name)
		sd, ok := b.src.Domain(name)
		if !ok {
			continue
		}
		from, to := b.domain(b.dst, dd), b.domain(b.src, sd)
		if !ddl.DomainRetypes(from, to) {
			continue
		}
		if why := ddl.TypeLoss(from.Type, to.Type); b.o.SafeTypes && why != "" {
			b.keepTypes[name] = true
			b.unsafe("домен "+name, why)
			continue
		}
		b.retypes[name] = true
	}
}

// unsafe reports a type change left out by Options.SafeTypes.
func (b *builder) unsafe(what, why string) {
	b.out.Blocked = append(b.out.Blocked, what+": тип не меняется, разрешены только безопасные изменения ("+why+")")
}

// keepColumnTypes gives the columns of a source table the types of the
// target where a change may lose data, for Options.SafeTypes.
func (b *builder) keepColumnTypes(name string, m, target *ddl.Table) {
	st, _ := b.src.Table(name)
	dt, _ := b.dst.Table(name)
	// With the types of domains, which the models leave out.
	from, to := ddl.FromMeta(b.dst, dt), ddl.FromMeta(b.src, st)
	for i := range m.Columns {
		n := &m.Columns[i]
		o := column(target, n.Name)
		if o == nil || !ddl.TypeChanges(o, n) {
			continue
		}
		if why := ddl.TypeLoss(column(from, n.Name).Type, column(to, n.Name).Type); why != "" {
			n.Domain, n.Type, n.Collation = o.Domain, o.Type, o.Collation
			if b.on(meta.KindTable) {
				b.unsafe("столбец "+name+"."+n.Name, why)
			}
		}
	}
}

// stillUsed reports whether a column keeps a domain that the source lacks.
func (b *builder) stillUsed(domain string) bool {
	for _, t := range b.srcT {
		if slices.ContainsFunc(t.Columns, func(c ddl.Column) bool { return c.Domain == domain }) {
			return true
		}
	}
	return false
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
