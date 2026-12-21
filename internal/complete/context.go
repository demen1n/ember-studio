package complete

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ctxKind is what fits at the cursor.
type ctxKind int

const (
	ctxNone          ctxKind = iota // inside a string or comment
	ctxStart                        // a statement starts: keywords
	ctxKeywords                     // after a relation or alias in FROM
	ctxRelations                    // FROM, JOIN: tables, views, selectable procedures
	ctxTables                       // UPDATE, INTO, TABLE: tables and views
	ctxViews                        // VIEW
	ctxProcedures                   // EXECUTE PROCEDURE, PROCEDURE
	ctxFunctions                    // FUNCTION
	ctxPackages                     // PACKAGE
	ctxGenerators                   // GEN_ID(, NEXT VALUE FOR, SEQUENCE
	ctxExceptions                   // EXCEPTION
	ctxColumns                      // expressions: fields of the statement relations
	ctxExpression                   // expressions without fields (VALUES)
	ctxInsertColumns                // INSERT INTO t (|
	ctxQualified                    // name.|
	ctxPhrase                       // the words after GROUP, LEFT, IS
	ctxVariables                    // :name, INTO of a SELECT in PSQL
	ctxPSQL                         // a PSQL expression: variables, functions
	ctxTypes                        // a parameter or variable type
	ctxDomains                      // TYPE OF
)

// cursorCtx describes the cursor position in a statement.
type cursorCtx struct {
	kind      ctxKind
	prefix    string   // typed part of the word, quote stripped
	from      int      // start of the word in the statement
	qualifier string   // for ctxQualified
	relation  string   // for ctxInsertColumns
	afterTerm bool     // the previous token ends a value: keywords first
	execute   bool     // EXECUTE PROCEDURE: insert input parameters
	colon     bool     // insert variables with ":", as in SQL statements
	inPSQL    bool     // in the body of a PSQL routine
	routine   *routine // the PSQL routine at the cursor, nil outside PSQL
	lower     bool     // insert in lower case
	sc        scope

	follow []string  // keywords likely here, the best first
	join   joinPlace // where in a join the cursor is
	left   column    // for joinValue: the column before "="
	refs   []ref     // relations of the query before the cursor, for join
}

// analyze finds the context at cursor (an offset in stmt).
func analyze(stmt string, cursor int) cursorCtx {
	raw := sqlparse.Lex(stmt)
	for _, t := range raw {
		if insideLiteral(t, cursor) {
			return cursorCtx{kind: ctxNone}
		}
	}
	toks := meaningful(raw)

	c := cursorCtx{from: cursor, sc: scanScope(toks)}
	c.routine = c.sc.routineAt(cursor)
	c.inPSQL = c.routine != nil && c.routine.body >= 0 && cursor >= c.routine.body
	before, next, done := c.atCursor(stmt, toks, cursor)
	if done {
		return c
	}
	c.lower = lowerStyle(c.prefix, toks)
	if k, ok := c.psql(before); ok {
		c.kind = k
		return c
	}
	if c.inPSQL {
		before = psqlStatement(before, c.routine.body)
	}
	c.kind = c.classify(before)
	c.findJoin(before, next)
	return c
}

// atCursor splits toks at the cursor: the tokens before the word being
// typed and the word after it. done is set when the word decides the
// context alone: a :variable, a parameter, inside a number.
func (c *cursorCtx) atCursor(stmt string, toks []sqlparse.Token, cursor int) (before []sqlparse.Token, next string, done bool) {
	for i, t := range toks {
		if t.End < cursor {
			continue
		}
		if t.Start >= cursor {
			return toks[:i], upper(toks, i), false
		}
		// The cursor is inside t or right after it.
		switch {
		case t.Kind == sqlparse.Ident || t.Kind == sqlparse.QuotedIdent:
			c.from = t.Start
			c.prefix = strings.TrimPrefix(stmt[t.Start:cursor], `"`)
			before = toks[:i]
		case t.Kind == sqlparse.NamedParam && c.inPSQL:
			c.from = t.Start + 1
			c.prefix = stmt[t.Start+1 : cursor]
			c.kind = ctxVariables
			c.lower = lowerStyle(c.prefix, toks)
			return nil, "", true
		case t.Kind == sqlparse.NamedParam || t.End > cursor:
			*c = cursorCtx{kind: ctxNone} // a parameter, inside a number
			return nil, "", true
		default:
			before = toks[:i+1]
		}
		return before, upper(toks, i+1), false
	}
	return toks, "", false
}

// insideLiteral reports whether cursor is within a string or comment token.
func insideLiteral(t sqlparse.Token, cursor int) bool {
	if t.Kind != sqlparse.String && t.Kind != sqlparse.Comment && t.Kind != sqlparse.QuotedIdent {
		return false
	}
	if cursor <= t.Start || cursor > t.End {
		return false
	}
	if t.Kind == sqlparse.QuotedIdent {
		return false // completed as a name
	}
	if cursor < t.End {
		return true
	}
	// At the very end: still inside when the token is not closed.
	switch {
	case strings.HasPrefix(t.Text, "--"):
		return true
	case strings.HasPrefix(t.Text, "/*"):
		return !strings.HasSuffix(t.Text, "*/") || len(t.Text) < 4
	default:
		return len(t.Text) < 2 || !strings.HasSuffix(t.Text, "'")
	}
}

func upper(toks []sqlparse.Token, i int) string {
	if i < 0 || i >= len(toks) {
		return ""
	}
	if toks[i].Kind == sqlparse.Punct {
		return toks[i].Text
	}
	return toks[i].Upper()
}

// classify picks the context from the tokens before the word.
func (c *cursorCtx) classify(before []sqlparse.Token) ctxKind {
	n := len(before)
	if n >= 2 && isPunct(before[n-1], ".") {
		if q, ok := name(before[n-2]); ok {
			c.qualifier = q
			return ctxQualified
		}
	}
	if c.follow = phrase(before); c.follow != nil {
		return ctxPhrase
	}
	p, pp, ppp := upper(before, n-1), upper(before, n-2), upper(before, n-3)
	if k, ok := byKeyword(p, pp, ppp); ok {
		c.execute = p == "PROCEDURE" && pp == "EXECUTE"
		return k
	}
	if p == "(" && pp != "" && (ppp == "INTO" || ppp == "TABLE") {
		c.relation, _ = name(before[n-2])
		return ctxInsertColumns
	}

	return c.byClause(before, p)
}

// byClause picks the context from the clause the cursor is in.
func (c *cursorCtx) byClause(before []sqlparse.Token, p string) ctxKind {
	n := len(before)
	clause, open := clauseAt(before)
	if p == "," && open >= 0 && insertList(before, open) != "" {
		c.relation = insertList(before, open)
		return ctxInsertColumns
	}
	c.afterTerm = n > 0 && isTerm(before[n-1])
	c.follow = expressionStart
	if c.afterTerm {
		c.follow = follow(before, clause)
	}
	c.colon = c.inPSQL && clause != ""
	switch clause {
	case "":
		if c.inPSQL && n > 0 {
			return ctxPSQL
		}
		return ctxStart
	case "FROM", "JOIN":
		if p == "," || p == clause {
			return ctxRelations
		}
		return ctxKeywords
	case "UPDATE", "INTO", "TABLE", "PROCEDURE", "DELETE", "INSERT":
		return ctxKeywords
	case "VALUES":
		return ctxExpression
	default:
		return ctxColumns
	}
}

// byKeyword handles contexts fixed by the last words.
func byKeyword(p, pp, ppp string) (ctxKind, bool) {
	switch p {
	case "FROM", "JOIN":
		return ctxRelations, true
	case "UPDATE", "INTO":
		return ctxTables, true
	case "TABLE":
		return ctxTables, true
	case "VIEW":
		return ctxViews, true
	case "PROCEDURE":
		return ctxProcedures, true
	case "FUNCTION":
		return ctxFunctions, true
	case "PACKAGE", "BODY":
		return ctxPackages, true
	case "SEQUENCE", "GENERATOR":
		return ctxGenerators, true
	case "EXCEPTION":
		return ctxExceptions, true
	case "(":
		if pp == "GEN_ID" {
			return ctxGenerators, true
		}
	case "FOR":
		if pp == "VALUE" && ppp == "NEXT" {
			return ctxGenerators, true
		}
	}
	return 0, false
}

// clauseAt walks back to the clause keyword the cursor belongs to,
// skipping closed parenthesis groups. open is the index of the innermost
// unclosed "(" passed on the way, -1 if none.
func clauseAt(before []sqlparse.Token) (clause string, open int) {
	i, open := clauseScan(before)
	if i < 0 {
		return "", open
	}
	return before[i].Upper(), open
}

// clauseIndex is the index of the clause keyword, -1 if none.
func clauseIndex(before []sqlparse.Token) int {
	i, _ := clauseScan(before)
	return i
}

func clauseScan(before []sqlparse.Token) (at, open int) {
	depth := 0
	open = -1
	for i := len(before) - 1; i >= 0; i-- {
		t := before[i]
		switch {
		case isPunct(t, ")"):
			depth++
		case isPunct(t, "("):
			if depth > 0 {
				depth--
			} else if open < 0 {
				open = i
			}
		case depth == 0 && t.Kind == sqlparse.Ident && clauseWords[t.Upper()]:
			return i, open
		}
	}
	return -1, open
}

// insertList returns the table of "INTO t (" when the "(" at open starts
// its column list.
func insertList(before []sqlparse.Token, open int) string {
	if open < 2 || !before[open-2].Is("INTO") {
		return ""
	}
	n, _ := name(before[open-1])
	return n
}

// isTerm reports tokens that end a value, after which a keyword is likely.
func isTerm(t sqlparse.Token) bool {
	switch t.Kind {
	case sqlparse.Ident:
		return !clauseWords[t.Upper()] && !operatorWords[t.Upper()]
	case sqlparse.QuotedIdent, sqlparse.String, sqlparse.Number, sqlparse.NamedParam, sqlparse.Placeholder:
		return true
	case sqlparse.Punct:
		return t.Text == ")" || t.Text == "*"
	default:
		return false
	}
}

var operatorWords = map[string]bool{
	"AND": true, "OR": true, "NOT": true, "IN": true, "LIKE": true, "IS": true, "BETWEEN": true,
	"DISTINCT": true, "ALL": true, "AS": true, "CASE": true, "CONTAINING": true, "STARTING": true,
}

// lowerStyle tells whether the user writes in lower case: from the typed
// prefix, else from the keywords of the statement.
func lowerStyle(prefix string, toks []sqlparse.Token) bool {
	if strings.ToUpper(prefix) != strings.ToLower(prefix) {
		return prefix == strings.ToLower(prefix)
	}
	lower, upperN := 0, 0
	for _, t := range toks {
		if t.Kind != sqlparse.Ident || !isKeyword(t.Upper()) {
			continue
		}
		switch t.Text {
		case strings.ToLower(t.Text):
			lower++
		case strings.ToUpper(t.Text):
			upperN++
		}
	}
	return lower > upperN
}

func isKeyword(u string) bool {
	return clauseWords[u] || operatorWords[u] || fbtypes.IsReserved(u)
}
