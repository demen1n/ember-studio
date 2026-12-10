package complete

import (
	"strings"

	"github.com/demen1n/fbstudio/internal/fbtypes"
	"github.com/demen1n/fbstudio/internal/sqlparse"
)

// ref is a relation used by a statement, with its alias if any. A derived
// table has an alias and no relation.
type ref struct {
	relation string
	alias    string
}

// scope is what a statement declares, wherever the cursor is.
type scope struct {
	refs         []ref
	triggerTable string // CREATE TRIGGER ... FOR / ON table: for NEW. and OLD.
}

// meaningful drops spaces and comments.
func meaningful(toks []sqlparse.Token) []sqlparse.Token {
	out := make([]sqlparse.Token, 0, len(toks))
	for _, t := range toks {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			out = append(out, t)
		}
	}
	return out
}

// name returns the identifier a token stands for: upper case for regular
// identifiers, as written for quoted ones.
func name(t sqlparse.Token) (string, bool) {
	switch t.Kind {
	case sqlparse.Ident:
		return strings.ToUpper(t.Text), true
	case sqlparse.QuotedIdent:
		s := strings.TrimPrefix(t.Text, `"`)
		s = strings.TrimSuffix(s, `"`)
		return strings.ReplaceAll(s, `""`, `"`), true
	default:
		return "", false
	}
}

// notAlias are words that may follow a relation without being its alias.
var notAlias = map[string]bool{
	"WHERE": true, "JOIN": true, "LEFT": true, "RIGHT": true, "FULL": true, "INNER": true, "OUTER": true,
	"CROSS": true, "NATURAL": true, "ON": true, "USING": true, "GROUP": true, "ORDER": true, "HAVING": true,
	"UNION": true, "PLAN": true, "ROWS": true, "FOR": true, "WITH": true, "SET": true, "VALUES": true,
	"RETURNING": true, "AS": true, "WHEN": true, "MATCHING": true, "DEFAULT": true, "SELECT": true,
	"FIRST": true, "SKIP": true, "OFFSET": true, "FETCH": true, "INTO": true, "LATERAL": true, "WINDOW": true,
	"EXCEPT": true, "INTERSECT": true, "LIMIT": true,
}

// aliasToken reports whether t can be an alias.
func aliasToken(t sqlparse.Token) (string, bool) {
	if t.Kind == sqlparse.QuotedIdent {
		return name(t)
	}
	if t.Kind != sqlparse.Ident {
		return "", false
	}
	u := t.Upper()
	if notAlias[u] || fbtypes.IsReserved(u) {
		return "", false
	}
	return u, true
}

func isPunct(t sqlparse.Token, p string) bool {
	return t.Kind == sqlparse.Punct && t.Text == p
}

// clauseWords switch the clause a token belongs to.
var clauseWords = map[string]bool{
	"SELECT": true, "FROM": true, "JOIN": true, "WHERE": true, "ON": true, "BY": true, "HAVING": true,
	"SET": true, "VALUES": true, "RETURNING": true, "INTO": true, "UPDATE": true, "TABLE": true,
	"MATCHING": true, "USING": true, "WHEN": true, "THEN": true, "ELSE": true, "UNION": true, "PLAN": true,
	"ROWS": true, "PROCEDURE": true, "DELETE": true, "INSERT": true,
}

// scanScope collects the relations of a statement and their aliases.
func scanScope(toks []sqlparse.Token) scope {
	var sc scope
	clauses := []string{""} // per parenthesis depth
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		top := &clauses[len(clauses)-1]
		switch {
		case isPunct(t, "("):
			clauses = append(clauses, "")
		case isPunct(t, ")"):
			if len(clauses) > 1 {
				clauses = clauses[:len(clauses)-1]
			}
			if c := clauses[len(clauses)-1]; c == "FROM" || c == "JOIN" {
				i = sc.readDerived(toks, i+1)
			}
		case isPunct(t, ","):
			if *top == "FROM" {
				i = sc.readRef(toks, i+1, true)
			}
		case t.Kind == sqlparse.Ident:
			u := t.Upper()
			if !clauseWords[u] {
				continue
			}
			*top = u
			switch u {
			case "FROM", "JOIN", "USING":
				i = sc.readRef(toks, i+1, true)
			case "UPDATE", "INTO", "TABLE":
				i = sc.readRef(toks, i+1, false)
			}
		}
	}
	sc.triggerTable = triggerTable(toks)
	return sc
}

// readRef reads "name [(args)] [AS] [alias]" at j and returns the index of
// the last token it used. args are skipped for procedures in FROM.
func (sc *scope) readRef(toks []sqlparse.Token, j int, args bool) int {
	if j >= len(toks) {
		return j - 1
	}
	rel, ok := aliasToken(toks[j])
	if !ok {
		if toks[j].Kind != sqlparse.Ident || clauseWords[toks[j].Upper()] || fbtypes.IsReserved(toks[j].Upper()) {
			return j - 1
		}
		rel, _ = name(toks[j])
	}
	j++
	if args && j < len(toks) && isPunct(toks[j], "(") {
		j = skipParens(toks, j)
	}
	r := ref{relation: rel}
	if j < len(toks) && toks[j].Is("AS") {
		j++
	}
	if j < len(toks) {
		if a, ok := aliasToken(toks[j]); ok {
			r.alias = a
			j++
		}
	}
	sc.refs = append(sc.refs, r)
	return j - 1
}

// readDerived reads the alias after "(SELECT ...)" in FROM.
func (sc *scope) readDerived(toks []sqlparse.Token, j int) int {
	if j < len(toks) && toks[j].Is("AS") {
		j++
	}
	if j < len(toks) {
		if a, ok := aliasToken(toks[j]); ok {
			sc.refs = append(sc.refs, ref{alias: a})
			return j
		}
	}
	return j - 1
}

// skipParens returns the index after the parenthesis group opening at j.
func skipParens(toks []sqlparse.Token, j int) int {
	depth := 0
	for ; j < len(toks); j++ {
		switch {
		case isPunct(toks[j], "("):
			depth++
		case isPunct(toks[j], ")"):
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return j
}

// triggerTable finds the table of a CREATE TRIGGER header: "FOR t" or "ON t".
func triggerTable(toks []sqlparse.Token) string {
	start := -1
	for i := 0; i < len(toks) && i < 5; i++ {
		if toks[i].Is("TRIGGER") {
			start = i + 2
			break
		}
	}
	if start < 0 {
		return ""
	}
	for i := start; i+1 < len(toks); i++ {
		if toks[i].Is("AS") || toks[i].Is("BEGIN") {
			return ""
		}
		if toks[i].Is("FOR") || toks[i].Is("ON") {
			n, _ := name(toks[i+1])
			return n
		}
	}
	return ""
}

// relationFor resolves an alias or a relation name used in the statement.
func (sc scope) relationFor(q string) (string, bool) {
	for _, r := range sc.refs {
		if r.alias == q {
			return r.relation, true
		}
	}
	for _, r := range sc.refs {
		if r.relation == q {
			return r.relation, true
		}
	}
	return "", false
}
