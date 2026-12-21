package complete

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Kinds of PSQL variables, shown as the detail of an item.
const (
	varInput  = "параметр"
	varOutput = "выходной параметр"
	varLocal  = "переменная"
	varCursor = "курсор"
)

// variable is a parameter or a local variable of a PSQL block or routine.
type variable struct {
	name, typ, kind string
}

// psqlHeader returns the index of the first token after the routine name
// of EXECUTE BLOCK, CREATE PROCEDURE, FUNCTION or TRIGGER (and the ALTER,
// RECREATE and CREATE OR ALTER forms), and the index of the name, -1 for
// a block. ok is false for other statements, packages included: their
// routines are inside the body.
func psqlHeader(toks []sqlparse.Token) (start, nameAt int, ok bool) {
	if len(toks) >= 2 && toks[0].Is("EXECUTE") && toks[1].Is("BLOCK") {
		return 2, -1, true
	}
	i := 0
	switch {
	case len(toks) > 2 && toks[0].Is("CREATE") && toks[1].Is("OR") && toks[2].Is("ALTER"):
		i = 3
	case len(toks) > 0 && (toks[0].Is("CREATE") || toks[0].Is("ALTER") || toks[0].Is("RECREATE")):
		i = 1
	default:
		return 0, 0, false
	}
	if i+1 >= len(toks) {
		return 0, 0, false
	}
	switch toks[i].Upper() {
	case "PROCEDURE", "FUNCTION", "TRIGGER":
		return i + 2, i + 1, true
	}
	return 0, 0, false
}

// scanPSQL collects the variables of a PSQL statement and the offset where
// its body starts, after the AS of the header; -1 when it has no body.
func scanPSQL(toks []sqlparse.Token) ([]variable, int) {
	start, nameAt, ok := psqlHeader(toks)
	if !ok {
		return nil, -1
	}
	var vars []variable
	for i := start; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.Is("AS"):
			return append(vars, declared(toks[i+1:])...), t.End
		case isPunct(t, "("):
			end := skipParens(toks, i)
			prev := toks[i-1]
			if prev.Is("BLOCK") || prev.Is("RETURNS") || i-1 == nameAt {
				kind := varInput
				if prev.Is("RETURNS") {
					kind = varOutput
				}
				vars = append(vars, params(toks[i+1:max(end-1, i+1)], kind)...)
			}
			i = end - 1
		}
	}
	return vars, -1
}

// params reads "name type [= value | DEFAULT value | NOT NULL ...], ..."
// between the parentheses of a parameter list.
func params(toks []sqlparse.Token, kind string) []variable {
	var out []variable
	for _, item := range splitTop(toks) {
		if len(item) == 0 {
			continue
		}
		if n, ok := name(item[0]); ok {
			out = append(out, variable{name: n, typ: typeText(item[1:]), kind: kind})
		}
	}
	return out
}

// declared reads DECLARE [VARIABLE] name type ...; and DECLARE name CURSOR
// of a body. Subroutines (DECLARE PROCEDURE, FUNCTION) are skipped.
func declared(toks []sqlparse.Token) []variable {
	var out []variable
	for i := 0; i+1 < len(toks); i++ {
		if !toks[i].Is("DECLARE") {
			continue
		}
		j := i + 1
		if toks[j].Is("VARIABLE") {
			j++
		} else if toks[j].Is("PROCEDURE") || toks[j].Is("FUNCTION") {
			continue
		}
		if j >= len(toks) {
			break
		}
		n, ok := name(toks[j])
		if !ok {
			continue
		}
		end := j + 1
		for end < len(toks) && !isPunct(toks[end], ";") {
			if isPunct(toks[end], "(") {
				end = skipParens(toks, end)
				continue
			}
			end++
		}
		v := variable{name: n, typ: typeText(toks[j+1 : end]), kind: varLocal}
		if j+1 < len(toks) && toks[j+1].Is("CURSOR") {
			v.typ, v.kind = "", varCursor
		}
		out = append(out, v)
		i = end
	}
	return out
}

// splitTop splits tokens at the commas outside parentheses.
func splitTop(toks []sqlparse.Token) [][]sqlparse.Token {
	var out [][]sqlparse.Token
	depth, from := 0, 0
	for i, t := range toks {
		switch {
		case isPunct(t, "("):
			depth++
		case isPunct(t, ")"):
			depth--
		case depth == 0 && isPunct(t, ","):
			out = append(out, toks[from:i])
			from = i + 1
		}
	}
	return append(out, toks[from:])
}

// typeText prints the type of a declaration: the tokens up to a default
// value, NOT NULL or COLLATE.
func typeText(toks []sqlparse.Token) string {
	var sb strings.Builder
	for i, t := range toks {
		if isPunct(t, "=") || t.Is("DEFAULT") || t.Is("NOT") || t.Is("COLLATE") {
			break
		}
		if i > 0 && !tight(toks[i-1], t) {
			sb.WriteByte(' ')
		}
		sb.WriteString(t.Text)
	}
	return strings.ToUpper(sb.String())
}

// tight reports tokens written without a space between: VARCHAR(10), T.F.
func tight(a, b sqlparse.Token) bool {
	return isPunct(b, "(") || isPunct(b, ")") || isPunct(b, ",") || isPunct(b, ".") ||
		isPunct(a, "(") || isPunct(a, ".")
}

// inBody reports whether an offset is in the body of a PSQL statement.
func (sc scope) inBody(offset int) bool {
	return sc.body >= 0 && offset >= sc.body
}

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
// header: of EXECUTE BLOCK, RETURNS or a routine name.
func paramList(before []sqlparse.Token, open int) bool {
	prev := before[open-1]
	if prev.Is("BLOCK") || prev.Is("RETURNS") {
		return true
	}
	start, nameAt, ok := psqlHeader(before)
	return ok && start == open && nameAt == open-1
}

// psql picks the contexts of PSQL declarations and variables, which go
// before the SQL ones. ok is false where SQL rules decide.
func (c *cursorCtx) psql(toks, before []sqlparse.Token, cursor int) (ctxKind, bool) {
	n := len(before)
	p, pp := upper(before, n-1), upper(before, n-2)
	body := c.sc.inBody(cursor)
	if p == ":" && !body {
		return ctxNone, true // a parameter of the query
	}
	if _, _, ok := psqlHeader(toks); !ok {
		return 0, false
	}
	if k, ok := c.declaration(before, p, pp, !body); ok {
		return k, true
	}
	if body && (p == ":" || (p == "INTO" || p == ",") && selectInto(psqlStatement(before, c.sc.body))) {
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

// variables offers the parameters and variables of the PSQL statement,
// with ":" in SQL statements.
func (b *builder) variables(group int) {
	for _, v := range b.c.sc.vars {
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
	b.functions(gSecond)
	b.packages(gThird)
	b.builtins(gFourth)
	b.keywords(kw, b.c.follow)
}
