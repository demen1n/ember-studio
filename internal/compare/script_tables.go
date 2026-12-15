package compare

import (
	"slices"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// prepareTables builds the table models of both schemas. Indices and
// foreign keys come out of them: the script handles them in phases of
// their own. Constraints the server named in the source take the names of
// the same constraints in the target, or none, for the server to name.
func (b *builder) prepareTables() {
	b.srcT, b.dstT = map[string]*ddl.Table{}, map[string]*ddl.Table{}
	b.srcFK, b.dstFK = map[string][]ddl.ForeignKey{}, map[string][]ddl.ForeignKey{}
	for _, name := range names(b.dst, meta.KindTable) {
		t, _ := b.dst.Table(name)
		m := b.model(b.dst, t)
		b.dstFK[name], m.ForeignKeys = m.ForeignKeys, nil
		b.dstT[name] = m
	}
	for _, name := range names(b.src, meta.KindTable) {
		t, _ := b.src.Table(name)
		m := b.model(b.src, t)
		target := b.dstT[name]
		adoptNames(m, target, b.dstFK[name])
		if target != nil && b.o.SafeTypes {
			b.keepColumnTypes(name, m, target)
		}
		if target != nil && b.o.IgnorePositions {
			m.Columns = inOrderOf(m.Columns, target.Columns)
		}
		b.srcFK[name], m.ForeignKeys = m.ForeignKeys, nil
		b.srcT[name] = m
	}
}

func (b *builder) model(s *meta.Schema, t *meta.Table) *ddl.Table {
	m := ddl.FromMeta(s, t)
	m.Indices = nil
	for i := range m.Columns {
		c := &m.Columns[i]
		if c.Domain != "" && c.Computed == "" {
			c.Type = ddl.TypeSpec{} // the domain gives it, and the domain script changes it
		}
		if !b.o.Descriptions {
			c.Description = ""
		}
	}
	if !b.o.Descriptions {
		m.Description = ""
	}
	return m
}

// adoptNames gives the server-named constraints of a source table the
// names of the same constraints in the target table; unmatched ones lose
// their name.
func adoptNames(m, target *ddl.Table, targetFK []ddl.ForeignKey) {
	var t ddl.Table
	if target != nil {
		t = *target
	}
	if k := m.PrimaryKey; k != nil && meta.IsGeneratedName(k.Name) {
		k.Name = ""
		if t.PrimaryKey != nil && slices.Equal(t.PrimaryKey.Columns, k.Columns) {
			k.Name = t.PrimaryKey.Name
		}
	}
	for i := range m.Uniques {
		k := &m.Uniques[i]
		if meta.IsGeneratedName(k.Name) {
			k.Name = nameOf(t.Uniques, func(x ddl.Key) bool { return slices.Equal(x.Columns, k.Columns) }, func(x ddl.Key) string { return x.Name })
		}
	}
	for i := range m.Checks {
		c := &m.Checks[i]
		if meta.IsGeneratedName(c.Name) {
			c.Name = nameOf(t.Checks, func(x ddl.Check) bool { return x.Condition == c.Condition }, func(x ddl.Check) string { return x.Name })
		}
	}
	for i := range m.ForeignKeys {
		fk := &m.ForeignKeys[i]
		if meta.IsGeneratedName(fk.Name) {
			fk.Name = nameOf(targetFK, func(x ddl.ForeignKey) bool { return sameFK(x, *fk) }, func(x ddl.ForeignKey) string { return x.Name })
		}
	}
}

// nameOf returns the name of the first element that matches, "" if none.
func nameOf[T any](list []T, match func(T) bool, name func(T) string) string {
	if i := slices.IndexFunc(list, match); i >= 0 {
		return name(list[i])
	}
	return ""
}

// sameFK compares foreign keys but for their names.
func sameFK(a, b ddl.ForeignKey) bool {
	return slices.Equal(a.Columns, b.Columns) && a.RefTable == b.RefTable &&
		slices.Equal(a.RefColumns, b.RefColumns) && a.OnUpdate == b.OnUpdate && a.OnDelete == b.OnDelete
}

// inOrderOf orders columns as the target has them; new ones go last.
func inOrderOf(cols, target []ddl.Column) []ddl.Column {
	pos := func(c ddl.Column) int {
		if i := slices.IndexFunc(target, func(t ddl.Column) bool { return t.Name == c.Name }); i >= 0 {
			return i
		}
		return len(target)
	}
	out := slices.Clone(cols)
	slices.SortStableFunc(out, func(a, b ddl.Column) int { return pos(a) - pos(b) })
	return out
}

// dropForeignKeys drops the foreign keys of the target that the source
// does not have, or has otherwise, and those that stand in the way of the
// tables: over a column whose type changes or onto a key that changes.
// Those of dropped tables go first too: such tables may reference each
// other.
func (b *builder) dropForeignKeys() {
	b.readd = map[string]bool{}
	for _, name := range names(b.dst, meta.KindTable) {
		for _, fk := range b.dstFK[name] {
			if b.srcT[name] == nil && fk.RefTable == name && !b.onRetyped(b.dstT[name], slices.Concat(fk.Columns, fk.RefColumns)) {
				continue // goes with the table
			}
			kept := slices.ContainsFunc(b.srcFK[name], func(s ddl.ForeignKey) bool { return s.Name == fk.Name && sameFK(s, fk) })
			if kept && !b.blocks(name, fk) {
				continue
			}
			b.sql("ALTER TABLE " + ddl.Quote(name) + " DROP CONSTRAINT " + ddl.Quote(fk.Name))
			if kept {
				b.readd[name+"\x00"+fk.Name] = true
			}
		}
	}
}

// blocks reports whether a foreign key of the target, the same in the
// source, keeps the tables from changing: the server neither changes the
// type of its columns nor drops the key it references.
func (b *builder) blocks(table string, fk ddl.ForeignKey) bool {
	if b.retyped(table, fk.Columns) || b.retyped(fk.RefTable, fk.RefColumns) {
		return true
	}
	dt, st := b.dstT[fk.RefTable], b.srcT[fk.RefTable]
	if dt == nil || st == nil {
		return false
	}
	return keyName(dt, fk.RefColumns) != keyName(st, fk.RefColumns)
}

// retyped reports whether the type of one of the columns of a table
// changes, its own or that of its domain; a column the source lacks counts
// too.
func (b *builder) retyped(table string, cols []string) bool {
	dt, st := b.dstT[table], b.srcT[table]
	if dt == nil {
		return false
	}
	if b.onRetyped(dt, cols) {
		return true
	}
	if st == nil {
		return false
	}
	return slices.ContainsFunc(cols, func(name string) bool {
		o, n := column(dt, name), column(st, name)
		return o != nil && (n == nil || ddl.TypeChanges(o, n))
	})
}

func column(t *ddl.Table, name string) *ddl.Column {
	if i := slices.IndexFunc(t.Columns, func(c ddl.Column) bool { return c.Name == name }); i >= 0 {
		return &t.Columns[i]
	}
	return nil
}

// keyName names the primary or unique key of a table over the columns,
// with its kind; "" when there is none.
func keyName(t *ddl.Table, cols []string) string {
	if k := t.PrimaryKey; k != nil && slices.Equal(k.Columns, cols) {
		return "PRIMARY KEY " + k.Name
	}
	if i := slices.IndexFunc(t.Uniques, func(k ddl.Key) bool { return slices.Equal(k.Columns, cols) }); i >= 0 {
		return "UNIQUE " + t.Uniques[i].Name
	}
	return ""
}

// addForeignKeys adds the foreign keys the target lacks and those dropped
// on the way, once every table exists.
func (b *builder) addForeignKeys() {
	for _, name := range names(b.src, meta.KindTable) {
		for i, fk := range b.srcFK[name] {
			same := fk.Name != "" && slices.ContainsFunc(b.dstFK[name], func(d ddl.ForeignKey) bool { return d.Name == fk.Name && sameFK(d, fk) })
			if same && !b.readd[name+"\x00"+fk.Name] {
				continue
			}
			b.sql("ALTER TABLE " + ddl.Quote(name) + " ADD " + ddl.ForeignKeySQL(&b.srcFK[name][i]))
		}
	}
}

// index finds an index of a table that is not part of a constraint.
func (b *builder) index(s *meta.Schema, name string) (table string, ix *ddl.Index) {
	for _, x := range s.Indices {
		if x.Name != name {
			continue
		}
		t, ok := s.Table(x.Table)
		if !ok {
			return "", nil
		}
		for _, m := range ddl.FromMeta(s, t).Indices {
			if m.Name == name {
				if !b.o.Descriptions {
					m.Description = ""
				}
				return x.Table, &m
			}
		}
	}
	return "", nil
}

// sameIndex compares what needs a new index; activity and the
// description change in place.
func sameIndex(a, b *ddl.Index) bool {
	return a.Unique == b.Unique && a.Descending == b.Descending && slices.Equal(a.Columns, b.Columns) &&
		a.Expression == b.Expression && a.Condition == b.Condition
}

// dropIndices drops target indices the source lacks or has otherwise;
// those of dropped tables go with them.
func (b *builder) dropIndices() {
	for _, name := range names(b.dst, meta.KindIndex) {
		dt, dix := b.index(b.dst, name)
		if dix == nil || !b.src.Has(meta.KindTable, dt) && b.on(meta.KindTable) {
			continue
		}
		st, six := b.index(b.src, name)
		if six == nil || st != dt || !sameIndex(six, dix) {
			b.sql("DROP INDEX " + ddl.Quote(name))
		}
	}
}

// createIndices creates the indices the target lacks, re-creates changed
// ones and switches activity and descriptions in place.
func (b *builder) createIndices() {
	for _, name := range names(b.src, meta.KindIndex) {
		st, six := b.index(b.src, name)
		if six == nil {
			continue
		}
		dt, dix := b.index(b.dst, name)
		if dix == nil || st != dt || !sameIndex(six, dix) {
			for _, s := range ddl.CreateIndex(st, six) {
				b.sql(s)
			}
			if six.Description != "" {
				b.sql(ddl.Comment("INDEX", ddl.Quote(name), six.Description))
			}
			continue
		}
		if six.Active != dix.Active {
			state := " INACTIVE"
			if six.Active {
				state = " ACTIVE"
			}
			b.sql("ALTER INDEX " + ddl.Quote(name) + state)
		}
		if six.Description != dix.Description {
			b.sql(ddl.Comment("INDEX", ddl.Quote(name), six.Description))
		}
	}
}
