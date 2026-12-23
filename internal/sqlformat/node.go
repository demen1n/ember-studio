package sqlformat

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// node is a token, or with an end a group: parentheses or CASE ... END.
type node struct {
	tok      sqlparse.Token
	spaced   bool // spaces before it in the source
	ownLine  bool // it began a line in the source
	children []node
	end      *node
}

func (n node) is(kw string) bool { return n.end == nil && n.tok.Is(kw) }

func (n node) comment() bool { return n.tok.Kind == sqlparse.Comment }

func (n node) punct(p string) bool {
	return n.end == nil && n.tok.Kind == sqlparse.Punct && n.tok.Text == p
}

// parse builds the tree of a statement; false when a group is not closed.
func parse(stmt string) ([]node, bool) {
	p := parser{}
	spaced, ownLine := false, false
	for _, t := range sqlparse.Lex(stmt) {
		if t.Kind == sqlparse.Space {
			spaced = true
			ownLine = strings.Contains(t.Text, "\n")
			continue
		}
		if !p.add(node{tok: t, spaced: spaced, ownLine: ownLine}) {
			return nil, false
		}
		spaced, ownLine = false, false
	}
	return p.top, len(p.open) == 0
}

type parser struct {
	top  []node
	open []node // groups not closed yet
}

func (p *parser) add(n node) bool {
	closes := ""
	switch {
	case n.punct("("), n.is("CASE") && !p.afterDot():
		p.open = append(p.open, n)
		return true
	case n.punct(")"):
		closes = "("
	case n.is("END") && !p.afterDot():
		closes = "CASE"
	}
	if closes == "" {
		p.put(n)
		return true
	}
	if len(p.open) == 0 {
		return false
	}
	g := p.open[len(p.open)-1]
	if !strings.EqualFold(g.tok.Text, closes) {
		return false
	}
	p.open = p.open[:len(p.open)-1]
	g.end = &n
	p.put(g)
	return true
}

func (p *parser) put(n node) {
	if len(p.open) == 0 {
		p.top = append(p.top, n)
		return
	}
	g := &p.open[len(p.open)-1]
	g.children = append(g.children, n)
}

// afterDot tells a column such as T.END from the keyword.
func (p *parser) afterDot() bool {
	list := p.top
	if len(p.open) > 0 {
		list = p.open[len(p.open)-1].children
	}
	return len(list) > 0 && list[len(list)-1].punct(".")
}

// isQuery reports whether the nodes in parentheses are a query.
func isQuery(nodes []node) bool {
	for _, n := range nodes {
		if !n.comment() {
			return n.is("SELECT") || n.is("WITH")
		}
	}
	return false
}
