package complete

import (
	"math"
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

// variable is a parameter or a local variable of a PSQL routine.
type variable struct {
	name, typ, kind string
	at              int // offset of the name in the statement
}

// routine is a PSQL block, a routine being created, a subroutine
// (DECLARE PROCEDURE, FUNCTION) or a routine of a package. Its variables
// are seen from its header and body only, not from nested subroutines.
type routine struct {
	name  string // "" for EXECUTE BLOCK
	kind  string // KindProcedure or KindFunction for subroutines and package routines
	local bool   // a subroutine or a package routine: called by its bare name
	sig   string // the header after the name, for hover
	vars  []variable
	at    int // offset of the name, or of the statement for a block
	start int // offset of the header
	body  int // offset after AS, -1 while there is none
	end   int // offset after the closing END; past the text while open
}

// inputs are the input parameters of a routine, in order.
func (r *routine) inputs() []variable {
	var out []variable
	for _, v := range r.vars {
		if v.kind == varInput {
			out = append(out, v)
		}
	}
	return out
}

// routineParser reads the routines of one statement.
type routineParser struct {
	toks []sqlparse.Token
	out  []routine
}

// scanRoutines finds the routines of EXECUTE BLOCK, CREATE PROCEDURE,
// FUNCTION, TRIGGER and PACKAGE [BODY] (and the ALTER, RECREATE and
// CREATE OR ALTER forms), with the subroutines inside.
func scanRoutines(toks []sqlparse.Token) []routine {
	p := &routineParser{toks: toks}
	if len(toks) >= 2 && toks[0].Is("EXECUTE") && toks[1].Is("BLOCK") {
		p.routine(-1, 2, "", false)
		return p.out
	}
	i := createEnd(toks)
	if i < 0 || i+1 >= len(toks) {
		return nil
	}
	switch toks[i].Upper() {
	case "PROCEDURE", "FUNCTION", "TRIGGER":
		p.routine(i+1, i+2, "", false)
	case "PACKAGE":
		j := i + 2
		if toks[i+1].Is("BODY") {
			j++
		}
		p.pkg(j)
	}
	return p.out
}

// createEnd returns the index after CREATE, ALTER, RECREATE or CREATE OR
// ALTER, -1 for other statements.
func createEnd(toks []sqlparse.Token) int {
	switch {
	case len(toks) > 2 && toks[0].Is("CREATE") && toks[1].Is("OR") && toks[2].Is("ALTER"):
		return 3
	case len(toks) > 0 && (toks[0].Is("CREATE") || toks[0].Is("ALTER") || toks[0].Is("RECREATE")):
		return 1
	}
	return -1
}

// pkg reads "AS BEGIN routine... END" after the package name at i-1.
func (p *routineParser) pkg(i int) {
	t := p.toks
	for i < len(t) && !t[i].Is("BEGIN") {
		i++
	}
	for i++; i+1 < len(t) && !t[i].Is("END"); {
		if t[i].Is("PROCEDURE") || t[i].Is("FUNCTION") {
			i = p.routine(i+1, i+2, kindOf(t[i]), true)
			continue
		}
		i++
	}
}

func kindOf(t sqlparse.Token) string {
	if t.Is("FUNCTION") {
		return KindFunction
	}
	return KindProcedure
}

// routine reads a routine whose name is at nameAt (-1 for a block) and
// whose header starts at i. It returns the index after the routine.
func (p *routineParser) routine(nameAt, i int, kind string, local bool) int {
	t := p.toks
	r := routine{kind: kind, local: local, body: -1, end: math.MaxInt}
	r.start = t[0].Start
	if nameAt >= 0 && nameAt < len(t) {
		r.name, _ = name(t[nameAt])
		r.at, r.start = t[nameAt].Start, t[nameAt].Start
	}
	j := p.header(&r, nameAt, i)
	idx := len(p.out)
	p.out = append(p.out, r)
	if j < len(t) && t[j].Is("AS") {
		r.body = t[j].End
		j = p.declarations(&r, j+1)
	} else if j < len(t) { // ";" of a forward declaration
		r.end = t[j].End
		j++
	}
	p.out[idx] = r
	return j
}

// header reads the parameter lists up to AS or ";" and returns its index.
func (p *routineParser) header(r *routine, nameAt, i int) int {
	t := p.toks
	from := i
	for ; i < len(t); i++ {
		switch {
		case t[i].Is("AS") || isPunct(t[i], ";"):
			r.sig = joinTokens(t[from:i])
			return i
		case isPunct(t[i], "("):
			end := skipParens(t, i)
			prev := t[i-1]
			if prev.Is("BLOCK") || prev.Is("RETURNS") || i-1 == nameAt {
				kind := varInput
				if prev.Is("RETURNS") {
					kind = varOutput
				}
				r.vars = append(r.vars, params(t[i+1:max(end-1, i+1)], kind)...)
			}
			i = end - 1
		}
	}
	r.sig = joinTokens(t[from:])
	return i
}

// declarations reads DECLARE ... up to BEGIN and the body to its END.
// It returns the index after the END.
func (p *routineParser) declarations(r *routine, i int) int {
	t := p.toks
	for i < len(t) {
		switch {
		case t[i].Is("BEGIN"):
			end := matchEnd(t, i)
			if end <= len(t) && end > i && t[end-1].Is("END") {
				r.end = t[end-1].End
			}
			return end
		case t[i].Is("DECLARE") && i+2 < len(t) && (t[i+1].Is("PROCEDURE") || t[i+1].Is("FUNCTION")):
			i = p.routine(i+2, i+3, kindOf(t[i+1]), true)
		case t[i].Is("DECLARE"):
			var v variable
			v, i = declared(t, i+1)
			if v.name != "" {
				r.vars = append(r.vars, v)
			}
		default:
			i++
		}
	}
	return i
}

// declared reads "[VARIABLE] name type ...;" or "name CURSOR FOR (...);"
// at i and returns the index after it.
func declared(t []sqlparse.Token, i int) (variable, int) {
	if i < len(t) && t[i].Is("VARIABLE") {
		i++
	}
	if i >= len(t) {
		return variable{}, i
	}
	n, ok := name(t[i])
	end := i + 1
	for end < len(t) && !isPunct(t[end], ";") && !t[end].Is("BEGIN") && !t[end].Is("DECLARE") {
		if isPunct(t[end], "(") {
			end = skipParens(t, end)
			continue
		}
		end++
	}
	if !ok {
		return variable{}, end
	}
	v := variable{name: n, typ: typeText(t[i+1 : end]), kind: varLocal, at: t[i].Start}
	if i+1 < len(t) && t[i+1].Is("CURSOR") {
		v.typ, v.kind = "", varCursor
	}
	if end < len(t) && isPunct(t[end], ";") {
		end++
	}
	return v, end
}

// matchEnd returns the index after the END that closes the BEGIN at i;
// len(t) if it is not closed yet. CASE ... END nests the same way.
func matchEnd(t []sqlparse.Token, i int) int {
	depth := 0
	for ; i < len(t); i++ {
		switch {
		case t[i].Is("BEGIN") || t[i].Is("CASE"):
			depth++
		case t[i].Is("END"):
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(t)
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
			out = append(out, variable{name: n, typ: typeText(item[1:]), kind: kind, at: item[0].Start})
		}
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
	end := len(toks)
	for i, t := range toks {
		if isPunct(t, "=") || t.Is("DEFAULT") || t.Is("NOT") || t.Is("COLLATE") {
			end = i
			break
		}
	}
	return strings.ToUpper(joinTokens(toks[:end]))
}

// joinTokens prints tokens with single spaces, none inside VARCHAR(10)
// or T.F.
func joinTokens(toks []sqlparse.Token) string {
	var sb strings.Builder
	for i, t := range toks {
		if i > 0 && !tight(toks[i-1], t) {
			sb.WriteByte(' ')
		}
		sb.WriteString(t.Text)
	}
	return sb.String()
}

// tight reports tokens written without a space between: VARCHAR(10), T.F.
func tight(a, b sqlparse.Token) bool {
	return isPunct(b, "(") || isPunct(b, ")") || isPunct(b, ",") || isPunct(b, ".") ||
		isPunct(a, "(") || isPunct(a, ".")
}

// routineAt returns the innermost routine whose header or body holds
// offset, nil outside PSQL.
func (sc scope) routineAt(offset int) *routine {
	var best *routine
	for i := range sc.routines {
		r := &sc.routines[i]
		if r.start <= offset && offset < r.end && (best == nil || r.start > best.start) {
			best = r
		}
	}
	return best
}

// locals are the subroutines and package routines of the statement.
func (sc scope) locals() []*routine {
	var out []*routine
	for i := range sc.routines {
		if sc.routines[i].local {
			out = append(out, &sc.routines[i])
		}
	}
	return out
}
