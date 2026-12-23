// Package sqlformat lays out queries: a clause a line, long lists and
// conditions an item a line. Only spaces and line breaks change.
package sqlformat

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

const (
	width = 100 // a clause or a parenthesis longer than this is broken
	step  = 2   // indent of a level
)

// Supported reports whether Format lays out a statement: queries and DML.
// DDL and PSQL bodies stay as their authors have them.
func Supported(stmt string) bool {
	for _, t := range sqlparse.Lex(stmt) {
		switch t.Kind {
		case sqlparse.Space, sqlparse.Comment:
			continue
		}
		switch t.Upper() {
		case "SELECT", "WITH", "INSERT", "UPDATE", "DELETE", "MERGE":
			return true
		}
		return false
	}
	return false
}

// Format lays out one statement, without its terminator. A statement that is
// not supported, or whose parentheses do not match, is returned as it is.
func Format(stmt string) string {
	if !Supported(stmt) {
		return stmt
	}
	nodes, ok := parse(stmt)
	if !ok {
		return stmt
	}
	w := &writer{}
	w.query(nodes, 0)
	out := w.b.String()
	if !sameTokens(stmt, out) {
		return stmt // never change what the server gets
	}
	return out
}

// sameTokens reports whether two texts differ in spaces only.
func sameTokens(a, b string) bool {
	x, y := meaningful(a), meaningful(b)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func meaningful(s string) []string {
	var out []string
	for _, t := range sqlparse.Lex(s) {
		if t.Kind != sqlparse.Space {
			out = append(out, trimComment(t))
		}
	}
	return out
}

// trimComment is the text of a token; the spaces that end a line comment,
// a carriage return among them, are not a part of it.
func trimComment(t sqlparse.Token) string {
	if isLineComment(t) {
		return strings.TrimRight(t.Text, " \t\r")
	}
	return t.Text
}

func isLineComment(t sqlparse.Token) bool {
	return t.Kind == sqlparse.Comment && strings.HasPrefix(t.Text, "--")
}
