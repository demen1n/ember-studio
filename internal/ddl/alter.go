package ddl

import "strconv"

// alterColumn changes a column in place.
func (d *differ) alterColumn(o, n *Column) {
	alter := "ALTER TABLE " + d.t + " ALTER COLUMN "
	if o.Name != n.Name {
		d.p.add(alter + q(o.Name) + " TO " + q(n.Name))
	}
	col := alter + q(n.Name)

	if o.Computed != "" || n.Computed != "" {
		switch {
		case o.Computed == "" || n.Computed == "":
			d.p.block(n.Name + ": вычисляемый столбец нельзя сделать обычным и наоборот — удалите и добавьте столбец")
		case o.Computed != n.Computed:
			d.p.add(col + " COMPUTED BY (" + n.Computed + ")")
		}
		d.describe(o, n)
		return
	}

	d.alterType(o, n, col)
	if o.Default != n.Default {
		if n.Default == "" {
			d.p.add(col + " DROP DEFAULT")
		} else {
			d.p.add(col + " SET DEFAULT " + n.Default)
		}
	}
	if notNull(o) != notNull(n) && (o.Identity == nil) == (n.Identity == nil) {
		if notNull(n) {
			d.p.add(col + " SET NOT NULL")
			d.p.warn(n.Name + ": SET NOT NULL не пройдёт, если в столбце уже есть NULL")
		} else {
			d.p.add(col + " DROP NOT NULL")
		}
	}
	d.alterIdentity(o, n, col)
	d.describe(o, n)
}

func (d *differ) alterType(o, n *Column, col string) {
	if o.Domain == n.Domain && o.Type == n.Type && o.Collation == n.Collation {
		return
	}
	if o.Collation != n.Collation {
		d.p.block(n.Name + ": Firebird не меняет COLLATE существующего столбца — добавьте новый столбец и перенесите данные")
		return
	}
	if n.Domain != "" {
		d.p.add(col + " TYPE " + q(n.Domain))
		return
	}
	sql := col + " TYPE " + n.Type.SQL()
	if o.Domain != "" {
		d.p.add(sql)
		return
	}
	block, danger := typeChange(o.Type, n.Type)
	switch {
	case block != "":
		d.p.block(n.Name + ": " + block)
	case danger != "":
		d.p.danger(sql, n.Name+": "+danger)
	default:
		d.p.add(sql)
	}
}

func (d *differ) alterIdentity(o, n *Column, col string) {
	oi, ni := o.Identity, n.Identity
	switch {
	case oi == nil && ni == nil:
	case oi == nil:
		d.p.block(n.Name + ": существующий столбец нельзя сделать IDENTITY — добавьте новый столбец")
	case ni == nil:
		if d.major < 4 {
			d.p.block(n.Name + ": DROP IDENTITY доступен с Firebird 4")
			return
		}
		d.p.add(col + " DROP IDENTITY")
	default:
		if oi.Always != ni.Always {
			mode := "BY DEFAULT"
			if ni.Always {
				mode = "ALWAYS"
			}
			d.p.add(col + " SET GENERATED " + mode)
		}
		if inc(oi.Increment) != inc(ni.Increment) {
			d.p.add(col + " SET INCREMENT BY " + strconv.FormatInt(inc(ni.Increment), 10))
		}
		if oi.Start != ni.Start {
			d.p.block(n.Name + ": начальное значение IDENTITY задаётся при создании столбца — используйте «перезапустить с»")
		}
		if ni.Restart != nil {
			d.p.add(col + " RESTART WITH " + strconv.FormatInt(*ni.Restart, 10))
		}
	}
}

// notNull: an identity column is NOT NULL whatever the flag says.
func notNull(c *Column) bool { return c.NotNull || c.Identity != nil }

func inc(n int64) int64 {
	if n == 0 {
		return 1
	}
	return n
}

func (d *differ) describe(o, n *Column) {
	if o.Description != n.Description {
		d.p.add(comment("COLUMN", d.t+"."+q(n.Name), n.Description))
	}
}
