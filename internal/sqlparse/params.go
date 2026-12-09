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
// BLOCK, CREATE PROCEDURE ...) :name refers to variables, so only ? counts.
func Prepare(stmt string) Prepared {
	psql := Classify(stmt).PSQL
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

	for _, t := range Lex(stmt) {
		switch {
		case t.Kind == Placeholder:
			pos++
			param(strconv.Itoa(pos))
			b.WriteString(t.Text)
		case t.Kind == NamedParam && !psql:
			param(strings.ToUpper(t.Text[1:]))
			b.WriteString("?" + strings.Repeat(" ", len(t.Text)-1))
		default:
			b.WriteString(t.Text)
		}
	}
	p.SQL = b.String()
	return p
}
