package ddl

import "slices"

// dropConstraints drops the constraints and indices that were removed or
// changed; changed ones come back in addConstraints.
func (d *differ) dropConstraints() {
	drop := func(name string) { d.p.add("ALTER TABLE " + d.t + " DROP CONSTRAINT " + q(name)) }
	for _, o := range d.old.ForeignKeys {
		if !slices.ContainsFunc(d.new.ForeignKeys, func(n ForeignKey) bool { return d.sameFK(o, n) }) {
			drop(o.Name)
		}
	}
	for _, o := range d.old.Checks {
		if !slices.ContainsFunc(d.new.Checks, func(n Check) bool { return o.Name == n.Name && o.Condition == n.Condition }) {
			drop(o.Name)
		}
	}
	for _, o := range d.old.Uniques {
		if !slices.ContainsFunc(d.new.Uniques, func(n Key) bool { return d.sameKey(o, n) }) {
			drop(o.Name)
		}
	}
	if o := d.old.PrimaryKey; o != nil && (d.new.PrimaryKey == nil || !d.sameKey(*o, *d.new.PrimaryKey)) {
		drop(o.Name)
	}
	for _, o := range d.old.Indices {
		if !slices.ContainsFunc(d.new.Indices, func(n Index) bool { return d.sameIndex(o, n) }) {
			d.p.add("DROP INDEX " + q(o.Name))
		}
	}
}

// addConstraints adds new and changed constraints and indices.
func (d *differ) addConstraints() {
	add := func(clause string) { d.p.add("ALTER TABLE " + d.t + " ADD " + clause) }
	if n := d.new.PrimaryKey; n != nil && (d.old.PrimaryKey == nil || !d.sameKey(*d.old.PrimaryKey, *n)) {
		add(keySQL("PRIMARY KEY", n))
	}
	for i, n := range d.new.Uniques {
		if !slices.ContainsFunc(d.old.Uniques, func(o Key) bool { return d.sameKey(o, n) }) {
			add(keySQL("UNIQUE", &d.new.Uniques[i]))
		}
	}
	for i, n := range d.new.Checks {
		if !slices.ContainsFunc(d.old.Checks, func(o Check) bool { return o.Name == n.Name && o.Condition == n.Condition }) {
			add(checkSQL(&d.new.Checks[i]))
		}
	}
	for i, n := range d.new.ForeignKeys {
		if !slices.ContainsFunc(d.old.ForeignKeys, func(o ForeignKey) bool { return d.sameFK(o, n) }) {
			add(foreignKeySQL(&d.new.ForeignKeys[i]))
		}
	}
	d.indices()
}

func (d *differ) indices() {
	for i, n := range d.new.Indices {
		at := slices.IndexFunc(d.old.Indices, func(o Index) bool { return d.sameIndex(o, n) })
		if at < 0 {
			for _, s := range createIndex(d.new.Name, &d.new.Indices[i]) {
				d.p.add(s)
			}
			if n.Description != "" {
				d.p.add(comment("INDEX", q(n.Name), n.Description))
			}
			continue
		}
		o := d.old.Indices[at]
		if o.Active != n.Active {
			state := "INACTIVE"
			if n.Active {
				state = "ACTIVE"
			}
			d.p.add("ALTER INDEX " + q(n.Name) + " " + state)
		}
		if o.Description != n.Description {
			d.p.add(comment("INDEX", q(n.Name), n.Description))
		}
	}
}

// sameKey compares keys; a key over a column whose type or name changes is
// re-created: the server changes neither in a column of a key.
func (d *differ) sameKey(o, n Key) bool {
	return o.Name == n.Name && slices.Equal(d.renamed(o.Columns), n.Columns) && !d.touched(o.Columns)
}

func (d *differ) sameFK(o, n ForeignKey) bool {
	self := o.RefTable == d.old.Name && d.touched(o.RefColumns)
	return o.Name == n.Name && slices.Equal(d.renamed(o.Columns), n.Columns) && o.RefTable == n.RefTable &&
		slices.Equal(o.RefColumns, n.RefColumns) && o.OnUpdate == n.OnUpdate && o.OnDelete == n.OnDelete &&
		!d.touched(o.Columns) && !self
}

// touched reports whether the type or the name of one of the old columns
// changes.
func (d *differ) touched(cols []string) bool {
	return slices.ContainsFunc(cols, func(name string) bool {
		n := d.matched[name]
		o := d.oldColumn(name)
		return n != nil && o != nil && (o.Name != n.Name || TypeChanges(o, n))
	})
}

// TypeChanges reports whether turning column o into n changes its type.
func TypeChanges(o, n *Column) bool {
	return o.Computed == "" && n.Computed == "" && (o.Domain != n.Domain || o.Type != n.Type)
}

// sameIndex compares what needs a new index; activity and description are
// changed in place.
func (d *differ) sameIndex(o, n Index) bool {
	return o.Name == n.Name && o.Unique == n.Unique && o.Descending == n.Descending &&
		slices.Equal(d.renamed(o.Columns), n.Columns) && o.Expression == n.Expression && o.Condition == n.Condition
}
