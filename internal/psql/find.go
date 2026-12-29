package psql

import "github.com/demen1n/ember-studio/internal/sqlparse"

// FindRoutine finds a routine of a package in the source of its header or
// body: the span of its name. defined is false for a declaration without a
// body, which a definition anywhere in src goes before.
//
// It looks at the tokens only and so works for a source that Parse refuses.
func FindRoutine(src string, kind Kind, name string) (at Span, defined, ok bool) {
	toks := newParser(src).toks
	depth := 0 // of BEGIN and CASE; the routines of the package are at 1
	for i, t := range toks {
		switch {
		case isAny(t, "BEGIN", "CASE"):
			depth++
		case is(t, "END"):
			depth--
		}
		if depth != 1 || !startsRoutine(toks, i, kind) {
			continue
		}
		n, isName := toks[i+1].Name()
		if !isName || n != name {
			continue
		}
		found := Span{Start: toks[i+1].Start, End: toks[i+1].End}
		if hasBody(toks[i+2:]) {
			return found, true, true
		}
		if !ok {
			at, ok = found, true
		}
	}
	return at, false, ok
}

// startsRoutine reports whether a routine of a kind starts at token i, not
// a subroutine: that one follows DECLARE.
func startsRoutine(toks []sqlparse.Token, i int, kind Kind) bool {
	word := "PROCEDURE"
	if kind == Function {
		word = "FUNCTION"
	}
	return is(toks[i], word) && i > 0 && !is(toks[i-1], "DECLARE") && i+1 < len(toks)
}

// hasBody tells a definition from a declaration by what follows the name.
func hasBody(toks []sqlparse.Token) bool {
	parens := 0
	for _, t := range toks {
		switch {
		case is(t, "("):
			parens++
		case is(t, ")"):
			parens--
		case parens > 0: // CAST(x AS INTEGER) in a default
		case is(t, ";"):
			return false
		case isAny(t, "AS", "EXTERNAL"):
			return true
		}
	}
	return false
}
