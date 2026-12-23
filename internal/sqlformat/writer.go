package sqlformat

import (
	"strings"
	"unicode/utf8"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// writer puts tokens one after another with the spaces between them.
type writer struct {
	b       strings.Builder
	col     int
	prev    *node // the token before; nil at the start of a line
	unary   bool  // prev is a sign of a number, not an operation
	mustEnd bool  // a line comment: nothing more fits this line
}

func (w *writer) newline(indent int) {
	if w.b.Len() == 0 {
		return
	}
	if w.prev == nil && !w.mustEnd {
		return // the line is empty yet
	}
	w.b.WriteString("\n" + strings.Repeat(" ", indent))
	w.col = indent
	w.mustEnd = false
	w.prev = nil
}

// token writes one token; indent is of the line it begins if it has to.
func (w *writer) token(n node, indent int) {
	n.end = nil // of a group this is its beginning
	before := w.prev
	if w.mustEnd || n.comment() && n.ownLine {
		w.newline(indent)
	}
	if w.prev != nil && w.space(*w.prev, n) {
		w.b.WriteByte(' ')
		w.col++
	}
	text := trimComment(n.tok)
	w.b.WriteString(text)
	if i := strings.LastIndexByte(text, '\n'); i >= 0 {
		w.col = utf8.RuneCountInString(text[i+1:])
	} else {
		w.col += utf8.RuneCountInString(text)
	}
	w.unary = (n.punct("-") || n.punct("+")) && (before == nil || !isValue(*before))
	w.mustEnd = isLineComment(n.tok)
	w.prev = &n
}

// operators have spaces around them.
var operators = map[string]bool{
	"=": true, "<": true, ">": true, "+": true, "-": true, "*": true, "/": true, "||": true, "<=": true, ">=": true,
	"<>": true, "!=": true, "^=": true, "~=": true, "!<": true, "!>": true, "^<": true, "^>": true, "~<": true, "~>": true,
}

// space tells whether to put a space between two tokens of a line. What is
// not known here stays as it was in the source.
func (w *writer) space(a, b node) bool {
	sign := b.tok.Kind == sqlparse.Punct && (b.tok.Text[0] == '-' || b.tok.Text[0] == '+')
	switch {
	case a.comment() || b.comment():
		return true
	case b.punct(","), b.punct(")"), a.punct("("):
		return false
	case w.unary:
		return sign
	case a.punct("."), b.punct("."):
		return b.spaced
	case a.punct(","), isOperator(a), isOperator(b):
		return true
	case b.punct("("):
		return b.spaced || keywords[a.tok.Upper()]
	default:
		return b.spaced || a.punct(")")
	}
}

func isOperator(n node) bool { return n.tok.Kind == sqlparse.Punct && operators[n.tok.Text] }

// isValue reports whether an operand may end with a token: a minus after it
// subtracts.
func isValue(n node) bool {
	switch n.tok.Kind {
	case sqlparse.Punct:
		return n.tok.Text == ")" || n.tok.Text == "]"
	case sqlparse.Ident:
		return !keywords[n.tok.Upper()]
	case sqlparse.Comment:
		return false
	default:
		return true
	}
}

// keywords go before an operand: a parenthesis after them is not that of a
// call, a minus is a sign.
var keywords = func() map[string]bool {
	m := map[string]bool{}
	for _, k := range strings.Fields(`ALL AND ANY AS BETWEEN BY CASE CONTAINING DISTINCT ELSE EXISTS FROM HAVING IN
		INTO IS JOIN LIKE NOT ON OR OVER PLAN RETURNING ROWS SELECT SET SINGULAR SOME THEN TO UNION USING VALUES
		WHEN WHERE WITH MATCHING OFFSET ESCAPE`) {
		m[k] = true
	}
	return m
}()

// flat writes nodes in one line.
func (w *writer) flat(nodes []node, indent int) {
	for _, n := range nodes {
		w.token(n, indent)
		if n.end != nil {
			w.flat(n.children, indent)
			w.token(*n.end, indent)
		}
	}
}

// fits reports whether nodes may stay in the line begun.
func (w *writer) fits(nodes []node) bool {
	if !oneLine(nodes) {
		return false
	}
	try := &writer{prev: w.prev, unary: w.unary, col: w.col}
	try.flat(nodes, 0)
	return try.col <= width
}

// oneLine reports whether nothing among nodes needs a line end.
func oneLine(nodes []node) bool {
	for _, n := range nodes {
		if n.comment() && (n.ownLine || isLineComment(n.tok)) || strings.Contains(n.tok.Text, "\n") {
			return false
		}
		if n.end != nil && !oneLine(append(n.children[:len(n.children):len(n.children)], *n.end)) {
			return false
		}
	}
	return true
}

// query writes a clause a line.
func (w *writer) query(nodes []node, indent int) {
	for _, c := range split(nodes) {
		w.newline(indent)
		w.clause(c, indent)
	}
}

func (w *writer) clause(c clause, indent int) {
	if w.fits(c.nodes) {
		w.flat(c.nodes, indent)
		return
	}
	w.flat(c.nodes[:c.head], indent)
	body := c.nodes[c.head:]
	switch c.layout {
	case list:
		parts := items(body)
		if len(parts) == 1 {
			w.expr(body, indent)
			return
		}
		w.lines(parts, indent+step)
	case terms:
		parts := conditions(body)
		w.expr(parts[0], indent)
		w.lines(parts[1:], indent+step)
	default:
		w.expr(body, indent)
	}
}

// lines writes each part from a new line.
func (w *writer) lines(parts [][]node, indent int) {
	for _, p := range parts {
		w.newline(indent)
		w.expr(p, indent)
	}
}

// expr writes nodes in a line, breaking the groups that do not fit.
func (w *writer) expr(nodes []node, indent int) {
	for _, n := range nodes {
		if n.end == nil || w.fits([]node{n}) {
			w.flat([]node{n}, indent)
			continue
		}
		w.token(n, indent)
		inner := indent + step
		switch {
		case n.tok.Text != "(":
			w.lines(branches(n.children), inner)
		case isQuery(n.children):
			w.newline(inner)
			w.query(n.children, inner)
		default:
			parts := items(n.children)
			if len(parts) == 1 {
				parts = conditions(n.children)
			}
			w.lines(parts, inner)
		}
		w.newline(indent)
		w.token(*n.end, indent)
	}
}

// branches divides the inside of a CASE before WHEN and ELSE.
func branches(nodes []node) [][]node {
	var out [][]node
	from := 0
	for i, n := range nodes {
		if (n.is("WHEN") || n.is("ELSE")) && i > from {
			out = append(out, nodes[from:i])
			from = i
		}
	}
	return append(out, nodes[from:])
}
