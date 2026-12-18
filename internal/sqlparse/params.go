package sqlparse

import (
	"strconv"
	"strings"
)

// Prepared is a statement ready for the driver: named parameters are
// replaced by placeholders, padded so that line and column numbers in server
// errors still point into the original text.
type Prepared struct {
	SQL string
	// Params lists the parameter names in order of appearance, without
	// repeats; positional ? are named "1", "2", ...
	Params []string
	// Args maps each placeholder of SQL, in order, to an index in Params.
	Args []int
}

// Prepare finds the parameters of a statement. In PSQL statements (EXECUTE
// BLOCK, CREATE PROCEDURE ...) :name refers to variables, so only ? counts,
// except in the input parameters of EXECUTE BLOCK, where :name is a value
// from the client, as in IBExpert: EXECUTE BLOCK (ID INT = :ID) AS ...
func Prepare(stmt string) Prepared {
	psql := Classify(stmt).PSQL
	toks := Lex(stmt)
	from, to := blockInputs(toks)
	var (
		p     Prepared
		b     strings.Builder
		index = map[string]int{}
		pos   int
	)
	param := func(name string) {
		i, ok := index[name]
		if !ok {
			i = len(p.Params)
			index[name] = i
			p.Params = append(p.Params, name)
		}
		p.Args = append(p.Args, i)
	}

	for i, t := range toks {
		switch {
		case t.Kind == Placeholder:
			pos++
			param(strconv.Itoa(pos))
			b.WriteString(t.Text)
		case t.Kind == NamedParam && (!psql || i > from && i < to):
			param(strings.ToUpper(t.Text[1:]))
			b.WriteString("?" + strings.Repeat(" ", len(t.Text)-1))
		default:
			b.WriteString(t.Text)
		}
	}
	p.SQL = b.String()
	return p
}

// blockInputs returns the indexes of the parentheses around the input
// parameters of EXECUTE BLOCK; 0, 0 if toks are not EXECUTE BLOCK (...).
func blockInputs(toks []Token) (from, to int) {
	var sig []int // indexes of the first significant tokens
	for i, t := range toks {
		if t.Kind == Space || t.Kind == Comment {
			continue
		}
		sig = append(sig, i)
		if len(sig) == 3 {
			break
		}
	}
	if len(sig) < 3 || !toks[sig[0]].Is("EXECUTE") || !toks[sig[1]].Is("BLOCK") ||
		toks[sig[2]].Kind != Punct || toks[sig[2]].Text != "(" {
		return 0, 0
	}
	depth := 0
	for i := sig[2]; i < len(toks); i++ {
		if toks[i].Kind != Punct {
			continue
		}
		switch toks[i].Text {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return sig[2], i
			}
		}
	}
	return 0, 0
}
