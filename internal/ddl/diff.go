package ddl

import (
	"slices"
	"strconv"
	"strings"
)

// Same reports whether two versions of a table give no script between them.
func Same(a, b *Table) bool {
	if a == nil || b == nil {
		return a == b
	}
	p := Diff(a, b, maxMajor)
	return len(p.Statements) == 0 && a.Name == b.Name
}

// maxMajor is the newest Firebird version the generator knows.
const maxMajor = 5

// Diff builds the script that turns table from into table to on a server
// of a major version; with from nil it creates the table.
func Diff(from, to *Table, major int) Plan {
	var p Plan
	validate(to, major, &p)
	if from == nil {
		create(to, &p)
		return p
	}
	if from.Name != to.Name {
		p.block("Firebird не переименовывает таблицы")
		return p
	}
	d := &differ{old: from, new: to, major: major, p: &p, t: q(to.Name), rename: map[string]string{}}
	d.matchColumns()
	d.dropConstraints()
	d.columns()
	d.addConstraints()
	p.Steps = d.needsSteps()
	switch {
	case from.Security == to.Security:
	case to.Security == "":
		p.add("ALTER TABLE " + d.t + " DROP SQL SECURITY")
	default:
		p.add("ALTER TABLE " + d.t + " ALTER SQL SECURITY " + to.Security)
	}
	if from.Description != to.Description {
		p.add(comment("TABLE", d.t, to.Description))
	}
	return p
}

// needsSteps: Firebird does not rename a column while something that names it
// in its text, a check or an expression, is there, and what the transaction
// has dropped goes only with the commit. The text is not parsed: any one
// dropped will do.
func (d *differ) needsSteps() bool {
	renames := false
	for o, n := range d.rename {
		renames = renames || o != n
	}
	if !renames {
		return false
	}
	return slices.ContainsFunc(d.old.Checks, func(o Check) bool { return !slices.Contains(d.new.Checks, o) }) ||
		slices.ContainsFunc(d.old.Indices, func(o Index) bool {
			return (o.Expression != "" || o.Condition != "") &&
				!slices.ContainsFunc(d.new.Indices, func(n Index) bool { return d.sameIndex(o, n) })
		}) ||
		slices.ContainsFunc(d.old.Columns, func(o Column) bool {
			n := d.matched[o.Name]
			return o.Computed != "" && (n == nil || n.Computed != o.Computed)
		})
}

func create(t *Table, p *Plan) {
	lines := make([]string, 0, len(t.Columns)+4)
	for i := range t.Columns {
		lines = append(lines, columnDef(&t.Columns[i]))
	}
	if t.PrimaryKey != nil {
		lines = append(lines, keySQL("PRIMARY KEY", t.PrimaryKey))
	}
	for i := range t.Uniques {
		lines = append(lines, keySQL("UNIQUE", &t.Uniques[i]))
	}
	for i := range t.Checks {
		lines = append(lines, checkSQL(&t.Checks[i]))
	}
	for i := range t.ForeignKeys {
		lines = append(lines, foreignKeySQL(&t.ForeignKeys[i]))
	}
	head := "CREATE TABLE "
	if t.Temporary != "" {
		head = "CREATE GLOBAL TEMPORARY TABLE "
	}
	p.add(head + q(t.Name) + " (\n    " + joinLines(lines) + "\n)" + tableOptions(t))
	for i := range t.Indices {
		for _, s := range createIndex(t.Name, &t.Indices[i]) {
			p.add(s)
		}
	}
	if t.Description != "" {
		p.add(comment("TABLE", q(t.Name), t.Description))
	}
	for _, c := range t.Columns {
		if c.Description != "" {
			p.add(comment("COLUMN", q(t.Name)+"."+q(c.Name), c.Description))
		}
	}
	for _, ix := range t.Indices {
		if ix.Description != "" {
			p.add(comment("INDEX", q(ix.Name), ix.Description))
		}
	}
}

// tableOptions follow the columns; those of a temporary table are a list.
func tableOptions(t *Table) string {
	var opts []string
	if t.Temporary != "" {
		opts = append(opts, "ON COMMIT "+t.Temporary+" ROWS")
	}
	if t.Security != "" {
		opts = append(opts, "SQL SECURITY "+t.Security)
	}
	if len(opts) == 0 {
		return ""
	}
	return " " + strings.Join(opts, ", ")
}

func joinLines(lines []string) string {
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += ",\n    "
		}
		out += l
	}
	return out
}

type differ struct {
	old, new *Table
	major    int
	p        *Plan
	t        string            // quoted table name
	rename   map[string]string // old column name → new name
	matched  map[string]*Column
}

// matchColumns pairs the edited columns with the server ones by OrigName.
func (d *differ) matchColumns() {
	d.matched = map[string]*Column{}
	for i := range d.new.Columns {
		c := &d.new.Columns[i]
		if c.OrigName != "" && d.oldColumn(c.OrigName) != nil {
			d.matched[c.OrigName] = c
			d.rename[c.OrigName] = c.Name
		}
	}
}

func (d *differ) oldColumn(name string) *Column {
	for i := range d.old.Columns {
		if d.old.Columns[i].Name == name {
			return &d.old.Columns[i]
		}
	}
	return nil
}

// renamed maps old column names to the new ones.
func (d *differ) renamed(cols []string) []string {
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = c
		if n, ok := d.rename[c]; ok {
			out[i] = n
		}
	}
	return out
}

func (d *differ) columns() {
	for i := range d.old.Columns {
		o := &d.old.Columns[i]
		if d.matched[o.Name] == nil {
			d.p.danger("ALTER TABLE "+d.t+" DROP "+q(o.Name), "удаляется столбец "+o.Name+" с данными")
		}
	}
	for i := range d.new.Columns {
		n := &d.new.Columns[i]
		if o := d.oldColumnOf(n); o != nil {
			d.alterColumn(o, n)
		}
	}
	for i := range d.new.Columns {
		n := &d.new.Columns[i]
		if d.oldColumnOf(n) == nil {
			d.addColumn(n)
		}
	}
	d.positions()
}

func (d *differ) oldColumnOf(n *Column) *Column {
	if n.OrigName == "" || d.matched[n.OrigName] != n {
		return nil
	}
	return d.oldColumn(n.OrigName)
}

func (d *differ) addColumn(n *Column) {
	d.p.add("ALTER TABLE " + d.t + " ADD " + columnDef(n))
	if n.NotNull && n.Default == "" && n.Identity == nil && n.Computed == "" {
		d.p.warn("новый столбец " + n.Name + " NOT NULL без DEFAULT: в непустой таблице у старых строк в нём будет NULL")
	}
	if n.Description != "" {
		d.p.add(comment("COLUMN", d.t+"."+q(n.Name), n.Description))
	}
}

// positions moves columns where the edited order wants them.
func (d *differ) positions() {
	var cur []string
	for _, o := range d.old.Columns {
		if n := d.matched[o.Name]; n != nil {
			cur = append(cur, n.Name)
		}
	}
	for i := range d.new.Columns {
		if d.oldColumnOf(&d.new.Columns[i]) == nil {
			cur = append(cur, d.new.Columns[i].Name)
		}
	}
	for i, c := range d.new.Columns {
		if cur[i] == c.Name {
			continue
		}
		d.p.add("ALTER TABLE " + d.t + " ALTER COLUMN " + q(c.Name) + " POSITION " + strconv.Itoa(i+1))
		at := slices.Index(cur, c.Name)
		cur = slices.Insert(slices.Delete(cur, at, at+1), i, c.Name)
	}
}
