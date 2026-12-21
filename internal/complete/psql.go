package complete

import (
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// psqlStatement trims before to the PSQL statement the cursor is in: after
// the last ";", BEGIN, DO, or THEN and ELSE of an IF, outside parentheses.
// Tokens before the body are dropped too.
func psqlStatement(before []sqlparse.Token, body int) []sqlparse.Token {
	depth := 0
	for i := len(before) - 1; i >= 0; i-- {
		t := before[i]
		switch {
		case t.Start < body:
			return before[i+1:]
		case isPunct(t, ")"):
			depth++
		case isPunct(t, "("):
			if depth > 0 {
				depth--
			}
		case depth > 0:
		case isPunct(t, ";"), t.Is("BEGIN"), t.Is("DO"):
			return before[i+1:]
		case (t.Is("THEN") || t.Is("ELSE")) && !inCase(before[:i]):
			return before[i+1:]
		}
	}
	return before
}

// inCase reports whether a CASE is open at the end of toks, within the
// PSQL statement.
func inCase(toks []sqlparse.Token) bool {
	ends := 0
	for i := len(toks) - 1; i >= 0; i-- {
		t := toks[i]
		switch {
		case t.Is("END"):
			ends++
		case t.Is("CASE"):
			if ends == 0 {
				return true
			}
			ends--
		case isPunct(t, ";"), t.Is("BEGIN"), t.Is("DO"):
			return false
		}
	}
	return false
}

// selectInto reports whether the clause the cursor is in is the INTO of a
// SELECT, EXECUTE STATEMENT or RETURNING: variables, not a table.
func selectInto(before []sqlparse.Token) bool {
	i := clauseIndex(before)
	if i < 0 || !before[i].Is("INTO") {
		return false
	}
	return i == 0 || !before[i-1].Is("INSERT") && !before[i-1].Is("MERGE")
}

// typeAt tells whether a data type fits at the cursor: after the name of a
// parameter in a header list or of a DECLARE, or after RETURNS of a
// function header.
func (c *cursorCtx) typeAt(before []sqlparse.Token, header bool) bool {
	n := len(before)
	if n == 0 {
		return false
	}
	if header && before[n-1].Is("RETURNS") {
		return true
	}
	if n < 2 {
		return false
	}
	if _, ok := name(before[n-1]); !ok || before[n-1].Kind == sqlparse.Punct {
		return false
	}
	pp := before[n-2]
	if pp.Is("VARIABLE") || pp.Is("DECLARE") && !before[n-1].Is("VARIABLE") {
		return true
	}
	if !header || !isPunct(pp, "(") && !isPunct(pp, ",") {
		return false
	}
	_, open := clauseAt(before)
	return open >= 1 && paramList(before, open)
}

// paramList reports whether the "(" at open starts a parameter list of a
// header: of EXECUTE BLOCK, RETURNS or a routine name. It is asked only
// with the cursor in a header, where no EXECUTE PROCEDURE p( can be.
func paramList(before []sqlparse.Token, open int) bool {
	prev := before[open-1]
	if prev.Is("BLOCK") || prev.Is("RETURNS") {
		return true
	}
	return open >= 2 && (before[open-2].Is("PROCEDURE") || before[open-2].Is("FUNCTION"))
}

// psql picks the contexts of PSQL declarations and variables, which go
// before the SQL ones. ok is false where SQL rules decide.
func (c *cursorCtx) psql(before []sqlparse.Token) (ctxKind, bool) {
	n := len(before)
	p, pp := upper(before, n-1), upper(before, n-2)
	if p == ":" && !c.inPSQL {
		return ctxNone, true // a parameter of the query
	}
	if c.routine == nil {
		return 0, false
	}
	if k, ok := c.declaration(before, p, pp, !c.inPSQL); ok {
		return k, true
	}
	if c.inPSQL && (p == ":" || (p == "INTO" || p == ",") && selectInto(psqlStatement(before, c.routine.body))) {
		return ctxVariables, true
	}
	return 0, false
}

// declaration picks the contexts of parameter and variable declarations.
func (c *cursorCtx) declaration(before []sqlparse.Token, p, pp string, header bool) (ctxKind, bool) {
	switch {
	case p == "OF" && pp == "TYPE":
		return ctxDomains, true
	case p == "COLUMN" && pp == "OF":
		return ctxTables, true
	case c.typeAt(before, header):
		return ctxTypes, true
	case p == "VARIABLE" && pp == "DECLARE":
		return ctxNone, true // the name of a new variable
	}
	return 0, false
}

// typeWords are the keywords that start a data type.
var typeWords = map[string]bool{
	"INTEGER": true, "SMALLINT": true, "BIGINT": true, "INT128": true, "NUMERIC": true, "DECIMAL": true,
	"DECFLOAT": true, "FLOAT": true, "DOUBLE PRECISION": true, "DATE": true, "TIME": true, "TIMESTAMP": true,
	"CHAR": true, "VARCHAR": true, "BINARY": true, "VARBINARY": true, "BLOB SUB_TYPE TEXT": true,
	"BLOB SUB_TYPE BINARY": true, "BOOLEAN": true, "TYPE OF": true, "TYPE OF COLUMN": true,
}

// types offers domains first, then the built-in types.
func (b *builder) types() {
	b.domains(gFirst)
	for i, k := range keywords {
		if typeWords[k.text] && k.since <= b.x.major {
			b.addKeyword(gSecond, i, k.text)
		}
	}
}

func (b *builder) domains(group int) {
	for _, d := range b.x.domains {
		b.add(group, d.Name, KindDomain, d.Type.SQL())
	}
}

// variables offers the parameters and variables of the routine at the
// cursor, with ":" in SQL statements.
func (b *builder) variables(group int) {
	if b.c.routine == nil {
		return
	}
	for _, v := range b.c.routine.vars {
		label := b.ident(v.name)
		ins := label
		if b.c.colon {
			ins = ":" + label
		}
		detail := v.kind
		if v.typ != "" {
			detail = v.typ + " · " + v.kind
		}
		b.cands = append(b.cands, cand{Item: Item{Label: label, Kind: KindVariable, Detail: detail, Insert: ins}, name: v.name, group: group})
	}
}

// psqlExpression offers what fits in a PSQL expression: variables first.
func (b *builder) psqlExpression() {
	kw := gLast
	if b.c.afterTerm {
		kw = gKeyword
	}
	b.variables(gFirst)
	b.locals(gSecond, KindFunction)
	b.functions(gSecond)
	b.packages(gThird)
	b.builtins(gFourth)
	b.keywords(kw, b.c.follow)
}

// locals offers the subroutines and package routines of a kind, with
// their input parameters as snippet placeholders.
func (b *builder) locals(group int, kind string) {
	for _, r := range b.c.sc.locals() {
		if r.kind != kind {
			continue
		}
		in := r.inputs()
		args := make([]string, len(in))
		for i, v := range in {
			args[i] = "${" + strconv.Itoa(i+1) + ":" + escapeSnippet(b.ident(v.name)) + "}"
		}
		ins := escapeSnippet(b.ident(r.name))
		if len(in) > 0 {
			ins += "(" + strings.Join(args, ", ") + ")"
		}
		b.cands = append(b.cands, cand{
			Item: Item{Label: b.ident(r.name), Kind: r.kind, Detail: r.sig, Insert: ins, Snippet: len(in) > 0},
			name: r.name, group: group,
		})
	}
}
