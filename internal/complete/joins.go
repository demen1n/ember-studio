package complete

import (
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// link is a foreign key seen from one of its two tables: own columns equal
// the columns of the other table.
type link struct {
	other       string // the other table
	own, others []string
	constraint  string
	parent      bool // the other table is the referenced one
}

// addLinks remembers the foreign keys of a table for both their sides.
func (x *Index) addLinks(t *meta.Table) {
	for _, c := range t.Constraints {
		if c.Kind != meta.ForeignKey || c.RefTable == "" || len(c.Fields) == 0 || len(c.Fields) != len(c.RefFields) {
			continue
		}
		x.links[t.Name] = append(x.links[t.Name],
			link{other: c.RefTable, own: c.Fields, others: c.RefFields, constraint: c.Name, parent: true})
		x.links[c.RefTable] = append(x.links[c.RefTable],
			link{other: t.Name, own: c.RefFields, others: c.Fields, constraint: c.Name})
	}
}

// visibleRefs returns the relations of the FROM clause the cursor is in or
// after, up to the cursor: not those of subqueries or of other queries of
// the statement.
func visibleRefs(before []sqlparse.Token) []ref {
	start := fromBefore(before)
	if start < 0 {
		return nil
	}
	var flat []sqlparse.Token // without what is inside closed parentheses
	var open []int            // where the groups begin in flat
	for _, t := range before[start:] {
		switch {
		case isPunct(t, "("):
			open = append(open, len(flat))
		case isPunct(t, ")") && len(open) > 0:
			flat = flat[:open[len(open)-1]+1]
			open = open[:len(open)-1]
		}
		flat = append(flat, t)
	}
	return scanScope(flat).refs
}

// fromBefore finds the FROM (of MERGE: the INTO) of the query the end of
// before belongs to, -1 if none.
func fromBefore(before []sqlparse.Token) int {
	depth := 0
	for i, t := range slices.Backward(before) {
		switch {
		case isPunct(t, ")"):
			depth++
		case isPunct(t, "("):
			depth = max(depth-1, 0)
		case depth > 0:
		case t.Is("FROM") && upper(before, i-1) != "DISTINCT": // not IS DISTINCT FROM
			return i
		case t.Is("INTO") && upper(before, i-1) == "MERGE":
			return i
		case t.Is("SELECT"), t.Is("UNION"):
			return -1
		}
	}
	return -1
}

func (r ref) qualifier() string {
	if r.alias != "" {
		return r.alias
	}
	return r.relation
}

// condition is an equality of foreign key columns between two relations.
type condition struct {
	left, right ref
	link        link // seen from left
}

// conditions lists the foreign keys that join r with any of the others.
func (x *Index) conditions(r ref, others []ref) []condition {
	var out []condition
	for _, o := range others {
		for _, l := range x.links[r.relation] {
			if l.other == o.relation {
				out = append(out, condition{left: r, right: o, link: l})
			}
		}
	}
	return out
}

// joinCondition prints "h.id = a.id_house"; bareFirst leaves the first
// column without its qualifier, which is typed already.
func (b *builder) joinCondition(c condition, bareFirst bool) string {
	left, right := b.ident(c.left.qualifier())+".", b.ident(c.right.qualifier())+"."
	parts := make([]string, len(c.link.own))
	for i := range c.link.own {
		parts[i] = left + b.ident(c.link.own[i]) + " = " + right + b.ident(c.link.others[i])
	}
	s := strings.Join(parts, " "+b.keyword("AND")+" ")
	if bareFirst {
		s = strings.TrimPrefix(s, left)
	}
	return s
}

// addJoin adds text matched by name, before everything else.
func (b *builder) addJoin(name, text string, l link) {
	b.linked = true
	b.cands = append(b.cands, cand{
		Item: Item{Label: text, Kind: KindJoin, Detail: l.constraint, Insert: text},
		name: name, group: gJoin,
	})
}

// joins offers what follows from the foreign keys of the query: tables to
// join, conditions after ON, the other side of an equality.
func (b *builder) joins() {
	refs := b.c.refs
	if len(refs) == 0 {
		return
	}
	last, earlier := refs[len(refs)-1], refs[:len(refs)-1]
	switch b.c.join {
	case joinTable:
		b.joinTables(refs)
	case joinOn:
		for _, c := range b.x.conditions(last, earlier) {
			text := b.keyword("ON") + " " + b.joinCondition(c, false)
			b.addJoin("ON", text, c.link) // not matched by what may be an alias being typed
		}
	case joinCondition:
		for _, c := range b.x.conditions(last, earlier) {
			text := b.joinCondition(c, false)
			b.addJoin(text, text, c.link)
		}
	case joinColumn:
		i := findRef(refs, b.c.qualifier)
		if i < 0 {
			return
		}
		for _, c := range b.x.conditions(refs[i], slices.Concat(refs[:i], refs[i+1:])) {
			text := b.joinCondition(c, true)
			b.addJoin(text, text, c.link)
		}
	case joinValue:
		b.joinValues(refs)
	case joinNone:
	}
}

// joinValues offers the columns linked with the one left of "=".
func (b *builder) joinValues(refs []ref) {
	i := findRef(refs, b.c.left.qualifier)
	if i < 0 {
		return
	}
	for _, c := range b.x.conditions(refs[i], slices.Concat(refs[:i], refs[i+1:])) {
		at := slices.Index(c.link.own, b.c.left.column)
		if at < 0 {
			continue
		}
		column := b.ident(c.link.others[at])
		switch b.c.qualifier {
		case "":
			column = b.ident(c.right.qualifier()) + "." + column
		case c.right.qualifier():
		default:
			continue
		}
		b.addJoin(column, column, c.link)
	}
}

// joinTables offers the tables linked with those of the query, together
// with an alias and the condition. The alias is a placeholder to change.
func (b *builder) joinTables(refs []ref) {
	for _, r := range refs {
		for _, l := range b.x.links[r.relation] {
			joined := ref{relation: l.other, alias: newAlias(l.other, refs)}
			back := link{other: r.relation, own: l.others, others: l.own, constraint: l.constraint}
			table, on := b.ident(l.other), " "+b.keyword("ON")+" "
			label := table + " " + b.ident(joined.alias) + on + b.joinCondition(condition{joined, r, back}, false)

			// "$1" stands for the alias in the condition.
			parts := make([]string, len(back.own))
			for i := range back.own {
				parts[i] = "$1." + escapeSnippet(b.ident(back.own[i])+" = "+b.ident(r.qualifier())+"."+b.ident(back.others[i]))
			}
			snippet := escapeSnippet(table) + " ${1:" + escapeSnippet(b.ident(joined.alias)) + "}" + on +
				strings.Join(parts, " "+b.keyword("AND")+" ")

			group := gJoin // referenced tables before the referencing: there are fewer
			if !l.parent {
				group = gJoinChild
			}
			b.linked = true
			b.cands = append(b.cands, cand{
				Item: Item{Label: label, Kind: KindJoin, Detail: l.constraint, Insert: snippet, Snippet: true},
				name: l.other, group: group,
			})
		}
	}
}

func findRef(refs []ref, qualifier string) int {
	return slices.IndexFunc(refs, func(r ref) bool { return r.qualifier() == qualifier })
}

// newAlias makes a short alias that the query does not use: the initials
// of the last part of the name, "H" for DIR$HOUSE, "OL" for ORDER_LINE.
func newAlias(table string, refs []ref) string {
	part := table[strings.LastIndexByte(strings.TrimRight(table, "$"), '$')+1:]
	var sb strings.Builder
	for _, w := range strings.FieldsFunc(strings.ToUpper(part), func(r rune) bool { return r == '_' || r == ' ' || r == '$' }) {
		if w[0] >= 'A' && w[0] <= 'Z' {
			sb.WriteByte(w[0])
		}
	}
	base := sb.String()
	if base == "" {
		base = "T"
	}
	free := func(a string) bool {
		return !notAlias[a] && !fbtypes.IsReserved(a) && !slices.ContainsFunc(refs, func(r ref) bool {
			return r.alias == a || r.relation == a
		})
	}
	alias := base
	for n := 2; !free(alias); n++ {
		alias = base + strconv.Itoa(n)
	}
	return alias
}

// joinPlace is where in a join the cursor is.
type joinPlace int

const (
	joinNone      joinPlace = iota
	joinTable               // JOIN |
	joinOn                  // JOIN t a |
	joinCondition           // ON |
	joinColumn              // ON a.|
	joinValue               // a.x = | or a.x = b.|
)

// column is a qualified column.
type column struct{ qualifier, column string }

// findJoin sets the place in a join and the relations around it. next is
// the token after the cursor, "" at the end.
func (c *cursorCtx) findJoin(before []sqlparse.Token, next string) {
	head := before
	switch c.kind {
	case ctxRelations:
		c.join = tablePlace(before, next)
	case ctxKeywords:
		c.join = onPlace(before, next)
	case ctxColumns:
		c.join = c.expressionPlace(head, next, joinCondition)
	case ctxQualified:
		head = before[:len(before)-2] // without the qualifier and the dot
		c.join = c.expressionPlace(head, next, joinColumn)
	default:
		return
	}
	if c.join != joinNone {
		c.refs = visibleRefs(head)
	}
}

// endsHere reports whether nothing of the same clause follows the cursor.
func endsHere(next string) bool {
	return next == "" || next == ";" || next == ")" || next != "ON" && (clauseWords[next] || notAlias[next])
}

func tablePlace(before []sqlparse.Token, next string) joinPlace {
	n := len(before)
	if upper(before, n-1) == "JOIN" && endsHere(next) && !unconditional(upper(before, n-2)) {
		return joinTable
	}
	return joinNone
}

func onPlace(before []sqlparse.Token, next string) joinPlace {
	clause, _ := clauseAt(before)
	if clause != "JOIN" || next == "ON" || next == "USING" ||
		upper(before, len(before)-1) == "AS" || unconditionalJoin(before) {
		return joinNone
	}
	return joinOn
}

// expressionPlace looks at what is before an expression: first is the place
// at the beginning of a join condition. It sets left for joinValue.
func (c *cursorCtx) expressionPlace(head []sqlparse.Token, next string, first joinPlace) joinPlace {
	n := len(head)
	p := upper(head, n-1)
	if p == "ON" || p == "(" && upper(head, n-2) == "ON" {
		if endsHere(next) {
			return first
		}
		return joinNone
	}
	if p != "=" || n < 4 || !isPunct(head[n-3], ".") {
		return joinNone
	}
	q, okQ := name(head[n-4])
	f, okF := name(head[n-2])
	if !okQ || !okF {
		return joinNone
	}
	c.left = column{q, f}
	return joinValue
}

// unconditional reports the kinds of JOIN that have no ON.
func unconditional(beforeJoin string) bool { return beforeJoin == "CROSS" || beforeJoin == "NATURAL" }

// unconditionalJoin reports whether the last JOIN has no ON.
func unconditionalJoin(before []sqlparse.Token) bool {
	for i, t := range slices.Backward(before) {
		if t.Is("JOIN") {
			prev := upper(before, i-1)
			if prev == "LEFT" || prev == "RIGHT" || prev == "FULL" || prev == "INNER" || prev == "OUTER" {
				prev = upper(before, i-2)
			}
			return unconditional(prev)
		}
	}
	return false
}

// aliasExpected reports the place right after a joined table without an
// alias: opening the list there would get in the way of typing one.
func (c *cursorCtx) aliasExpected() bool {
	return c.join == joinOn && len(c.refs) > 0 && c.refs[len(c.refs)-1].alias == ""
}
