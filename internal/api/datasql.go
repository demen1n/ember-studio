package api

import (
	"slices"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// selectShape is a SELECT over one table: the table and, for each item of
// the select list, the column it reads ("" for an expression); "*" items
// stand for every column of the table.
type selectShape struct {
	table string
	items []string
}

// stopWords may follow FROM table [alias] in a simple select.
var stopWords = []string{"WHERE", "ORDER", "ROWS", "PLAN", "FOR", "OFFSET", "FETCH"}

// notSimple anywhere at the top level makes a select span more than rows
// of one table.
var notSimple = []string{"JOIN", "UNION", "GROUP", "HAVING", "DISTINCT", "INTERSECT", "EXCEPT"}

// parseSelect recognizes SELECT [FIRST n] [SKIP n] list FROM table [alias]
// [WHERE ...] [ORDER BY ...]; ok is false for anything else.
func parseSelect(sql string) (selectShape, bool) {
	toks := words(sql)
	if len(toks) < 4 || !toks[0].Is("SELECT") {
		return selectShape{}, false
	}
	from := topFrom(toks)
	if from < 0 || from+1 >= len(toks) {
		return selectShape{}, false
	}
	table, ok := toks[from+1].Name()
	if !ok {
		return selectShape{}, false
	}
	alias, rest := aliasAt(toks, from+2)
	if rest < len(toks) && !slices.ContainsFunc(stopWords, toks[rest].Is) {
		return selectShape{}, false // a second table, a procedure call...
	}
	items, ok := selectItems(toks[1:from], table, alias)
	return selectShape{table: table, items: items}, ok
}

// topFrom finds FROM of the outer select, -1 when there is none or the
// select is not over rows of one table.
func topFrom(toks []sqlparse.Token) int {
	depth, from := 0, -1
	for i, t := range toks {
		switch {
		case t.Text == "(":
			depth++
		case t.Text == ")":
			depth--
		case depth == 0 && slices.ContainsFunc(notSimple, t.Is):
			return -1
		case depth == 0 && t.Is("FROM") && from < 0:
			from = i
		}
	}
	return from
}

// aliasAt reads an optional [AS] alias at i and returns it with the index
// after it.
func aliasAt(toks []sqlparse.Token, i int) (string, int) {
	if i < len(toks) && toks[i].Is("AS") {
		i++
	}
	if i < len(toks) && !slices.ContainsFunc(stopWords, toks[i].Is) {
		if n, ok := toks[i].Name(); ok {
			return n, i + 1
		}
	}
	return "", i
}

// selectItems maps the select list; FIRST and SKIP are skipped.
func selectItems(toks []sqlparse.Token, table, alias string) ([]string, bool) {
	for len(toks) >= 2 && (toks[0].Is("FIRST") || toks[0].Is("SKIP")) {
		toks = toks[2:]
	}
	parts := splitTop(toks)
	items := make([]string, 0, len(parts))
	for _, item := range parts {
		items = append(items, itemColumn(item, table, alias))
	}
	return items, len(items) > 0
}

// itemColumn is the column one select item reads: col, q.col, *, q.* with
// an optional alias; "" for an expression.
func itemColumn(item []sqlparse.Token, table, alias string) string {
	if n := len(item); n >= 2 && item[n-2].Is("AS") {
		item = item[:n-2]
	} else if n >= 2 && item[n-2].Text != "." {
		if _, ok := item[n-1].Name(); ok {
			item = item[:n-1] // col alias
		}
	}
	if len(item) == 3 && item[1].Text == "." {
		q, _ := item[0].Name()
		if q != table && q != alias {
			return ""
		}
		item = item[2:]
	}
	if len(item) != 1 {
		return ""
	}
	if item[0].Text == "*" {
		return "*"
	}
	n, _ := item[0].Name()
	return n
}

func splitTop(toks []sqlparse.Token) [][]sqlparse.Token {
	var out [][]sqlparse.Token
	depth, start := 0, 0
	for i, t := range toks {
		switch t.Text {
		case "(":
			depth++
		case ")":
			depth--
		case ",":
			if depth == 0 {
				out = append(out, toks[start:i])
				start = i + 1
			}
		}
	}
	return append(out, toks[start:])
}

// words lexes a statement without spaces, comments and the terminator.
func words(sql string) []sqlparse.Token {
	var out []sqlparse.Token
	for _, t := range sqlparse.Lex(sql) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			out = append(out, t)
		}
	}
	if n := len(out); n > 0 && out[n-1].Text == ";" {
		out = out[:n-1]
	}
	return out
}

// ResultSource tells whether the rows of a query result can be edited: a
// select over one table that reads its whole primary key.
func (a *App) ResultSource(connID, sql string) (_ DataSource, err error) {
	sp := a.op("data.source", connID, sqlAttrs(sql)...)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return DataSource{}, err
	}
	shape, ok := parseSelect(sql)
	if !ok {
		return DataSource{ReadOnly: "правка доступна для SELECT из одной таблицы"}, nil
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return DataSource{}, err
	}
	t, ok := s.Table(shape.table)
	if !ok {
		return DataSource{ReadOnly: shape.table + " — не таблица"}, nil
	}
	var fields []string
	for _, it := range shape.items {
		if it != "*" {
			fields = append(fields, it)
			continue
		}
		for _, f := range t.Fields {
			fields = append(fields, f.Name)
		}
	}
	src := dataSource(t, fields, sess.conn.ReadOnly())
	src.SQL = sql
	return src, nil
}
