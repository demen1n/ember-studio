package ddl

import "slices"

// Restore is for a change of orig into edited that stopped half way, with now
// on the server: it builds the script that brings back the constraints and
// indices that were dropped only to be created again. lost has their names.
// What the user removed on purpose stays removed.
func Restore(orig, edited, now *Table, major int) (p Plan, lost []string) {
	r := &restorer{orig: orig, edited: edited, now: now}
	to := *now
	if o, n := orig.PrimaryKey, edited.PrimaryKey; o != nil && n != nil && now.PrimaryKey == nil {
		to.PrimaryKey = &Key{Name: o.Name, Columns: r.names(o.Columns)}
		lost = append(lost, o.Name)
	}
	for _, o := range missing(orig.Uniques, edited.Uniques, now.Uniques, keyName) {
		o.Columns = r.names(o.Columns)
		to.Uniques = append(slices.Clip(to.Uniques), o)
		lost = append(lost, o.Name)
	}
	for _, o := range missing(orig.Checks, edited.Checks, now.Checks, checkName) {
		to.Checks = append(slices.Clip(to.Checks), pickText(r, o, edited.Checks, checkName))
		lost = append(lost, o.Name)
	}
	for _, o := range missing(orig.ForeignKeys, edited.ForeignKeys, now.ForeignKeys, fkName) {
		o.Columns = r.names(o.Columns)
		if o.RefTable == orig.Name {
			o.RefColumns = r.names(o.RefColumns)
		}
		to.ForeignKeys = append(slices.Clip(to.ForeignKeys), o)
		lost = append(lost, o.Name)
	}
	for _, o := range missing(orig.Indices, edited.Indices, now.Indices, indexName) {
		if o.Expression != "" || o.Condition != "" {
			o = pickText(r, o, edited.Indices, indexName)
		}
		o.Columns = r.names(o.Columns)
		to.Indices = append(slices.Clip(to.Indices), o)
		lost = append(lost, o.Name)
	}
	return Diff(now, &to, major), lost
}

func keyName(k Key) string       { return k.Name }
func checkName(c Check) string   { return c.Name }
func fkName(f ForeignKey) string { return f.Name }
func indexName(i Index) string   { return i.Name }

// missing returns the objects of orig that edited keeps and now lacks.
func missing[T any](orig, edited, now []T, name func(T) string) []T {
	var out []T
	for _, o := range orig {
		same := func(x T) bool { return name(x) == name(o) }
		if slices.ContainsFunc(edited, same) && !slices.ContainsFunc(now, same) {
			out = append(out, o)
		}
	}
	return out
}

type restorer struct{ orig, edited, now *Table }

// names maps the columns of orig to what they are called now: a rename may
// have been made or not.
func (r *restorer) names(cols []string) []string {
	out := slices.Clone(cols)
	for i, c := range cols {
		for _, e := range r.edited.Columns {
			if e.OrigName == c && e.Name != c && r.has(e.Name) && !r.has(c) {
				out[i] = e.Name
			}
		}
	}
	return out
}

func (r *restorer) has(col string) bool {
	return slices.ContainsFunc(r.now.Columns, func(c Column) bool { return c.Name == col })
}

// renamed reports whether a column has its new name already.
func (r *restorer) renamed() bool {
	return slices.ContainsFunc(r.orig.Columns, func(c Column) bool { return r.names([]string{c.Name})[0] != c.Name })
}

// pickText returns the original of an object with an expression, or, when the
// columns are renamed already, the edited one: the text names columns.
func pickText[T any](r *restorer, o T, edited []T, name func(T) string) T {
	if r.renamed() {
		return edited[slices.IndexFunc(edited, func(x T) bool { return name(x) == name(o) })]
	}
	return o
}
