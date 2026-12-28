package complete

import (
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// typePositions tells which tokens of a statement stand where a data type is
// written: after the name of a parameter, a variable or a column, in CAST and
// after TYPE OF. The place of a domain name after DOMAIN is one too.
func typePositions(toks []sqlparse.Token) []bool {
	out := make([]bool, len(toks))
	table := isTableDDL(toks)
	var open []paren
	for i, t := range toks {
		if i > 0 {
			out[i] = typeAfter(toks, i, open)
		}
		switch {
		case isPunct(t, "("):
			open = append(open, parenAt(toks, i, table && len(open) == 0))
		case isPunct(t, ")") && len(open) > 0:
			open = open[:len(open)-1]
		}
	}
	return out
}

// paren is what an open parenthesis holds, as far as types go.
type paren int

const (
	parenOther paren = iota
	parenList        // "name type, name type": parameters or columns
	parenCast        // CAST(x AS type)
)

func parenAt(toks []sqlparse.Token, i int, columns bool) paren {
	switch {
	case columns:
		return parenList
	case i > 0 && toks[i-1].Is("CAST"):
		return parenCast
	case i > 0 && (toks[i-1].Is("RETURNS") || toks[i-1].Is("BLOCK")):
		return parenList
	case i > 1 && (toks[i-2].Is("PROCEDURE") || toks[i-2].Is("FUNCTION")):
		return parenList
	}
	return parenOther
}

// typeAfter reports whether a type follows the tokens before i.
func typeAfter(toks []sqlparse.Token, i int, open []paren) bool {
	in := parenOther
	if len(open) > 0 {
		in = open[len(open)-1]
	}
	p := toks[i-1]
	switch {
	case p.Is("DOMAIN"), p.Is("RETURNS"):
		return true
	case p.Is("AS"):
		return in == parenCast
	case i < 2:
		return false
	case p.Is("OF"):
		return toks[i-2].Is("TYPE")
	case p.Is("TYPE") && toks[0].Is("ALTER"):
		return true // ALTER COLUMN x TYPE d
	}
	if w, ok := name(p); !ok || p.Kind == sqlparse.Ident && fbtypes.IsReserved(w) {
		return false
	}
	pp := toks[i-2]
	switch {
	case pp.Is("DECLARE"), pp.Is("VARIABLE"):
		return true
	case pp.Is("ADD"):
		return toks[0].Is("ALTER")
	}
	return in == parenList && (isPunct(pp, "(") || isPunct(pp, ","))
}

// isTableDDL reports whether a statement creates a table: its first
// parenthesis is the list of columns.
func isTableDDL(toks []sqlparse.Token) bool {
	if len(toks) == 0 || !toks[0].Is("CREATE") && !toks[0].Is("RECREATE") {
		return false
	}
	for _, t := range toks[1:min(len(toks), 4)] { // GLOBAL TEMPORARY TABLE
		if t.Is("TABLE") {
			return true
		}
	}
	return false
}
