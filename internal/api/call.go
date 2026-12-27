package api

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Call is the text of a procedure call for an SQL editor.
type Call struct {
	SQL string `json:"sql"`
	// Asks tells that running it asks for parameters first.
	Asks bool `json:"asks"`
}

// ProcedureCall returns the statement that runs a procedure: a query of a
// selectable one, EXECUTE PROCEDURE otherwise.
func (a *App) ProcedureCall(connID, name string) (_ Call, err error) {
	sp := a.op("routine.call", connID)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return Call{}, err
	}
	p, ok := s.Procedure(name)
	if !ok {
		return Call{}, fmt.Errorf("%w: %s %s", meta.ErrNotFound, meta.KindProcedure, name)
	}
	return procedureCall(s, p), nil
}

// procedureCall puts every parameter on a line of its own, with its type in
// a comment. A default that the parameters dialog cannot hold, such as
// CURRENT_DATE, stands in the call itself.
func procedureCall(s *meta.Schema, p *meta.Procedure) Call {
	var (
		b    strings.Builder
		asks bool
	)
	b.WriteString("EXECUTE PROCEDURE ")
	if p.Kind == meta.ProcedureSelectable {
		b.Reset()
		b.WriteString("SELECT * FROM ")
	}
	b.WriteString(fbtypes.QuoteIdent(p.Name))
	if len(p.Inputs) == 0 {
		return Call{SQL: b.String()}
	}

	b.WriteString("(\n")
	for i, prm := range p.Inputs {
		arg, note := argument(prm, i), paramType(s, prm)
		if _, ok := literal(prm); prm.Default != "" && !ok {
			arg = withoutComments(prm.Default)
		} else {
			asks = true
		}
		if prm.Default != "" {
			note += " = " + prm.Default
		}
		if arg != ":"+prm.Name {
			note = prm.Name + " " + note
		}
		comma := ","
		if i == len(p.Inputs)-1 {
			comma = ""
		}
		fmt.Fprintf(&b, "  %s%s -- %s\n", arg, comma, strings.Join(strings.Fields(note), " "))
	}
	b.WriteString(")")
	return Call{SQL: b.String(), Asks: asks}
}

// argument is the :name of a parameter. A name that needs quotes gives way
// to its number: no other name begins with an underscore.
func argument(p *meta.Param, i int) string {
	if fbtypes.QuoteIdent(p.Name) != p.Name {
		return ":_" + strconv.Itoa(i+1)
	}
	return ":" + p.Name
}

// paramType is the type of a parameter as shown to the user, with the
// domain it comes from.
func paramType(s *meta.Schema, p *meta.Param) string {
	out := s.TypeSQL(p.Type)
	if p.Domain != "" {
		out += " (" + fbtypes.QuoteIdent(p.Domain) + ")"
	}
	if p.NotNull {
		out += " NOT NULL"
	}
	return out
}

// literal is the default of a parameter as a value for the parameters
// dialog, nil for NULL. ok is false when there is none or it is not a plain
// value: CURRENT_DATE, or 'NOW' of a DATE.
func literal(p *meta.Param) (value *string, ok bool) {
	toks := significant(p.Default)
	sign := ""
	if len(toks) == 2 && toks[0].Text == "-" && toks[1].Kind == sqlparse.Number {
		sign, toks = "-", toks[1:]
	}
	if len(toks) != 1 {
		return nil, false
	}
	t := toks[0]
	switch {
	case t.Is("NULL"):
		return nil, true
	case t.Is("TRUE"), t.Is("FALSE"):
		v := t.Upper()
		return &v, true
	case t.Kind == sqlparse.Number && !strings.HasPrefix(strings.ToLower(t.Text), "0x"):
		v := sign + t.Text
		return &v, true
	case t.Kind == sqlparse.String && t.Text[0] == '\'' && p.Type.IsText():
		v := strings.TrimSuffix(t.Text[1:], "'")
		v = strings.ReplaceAll(v, "''", "'")
		return &v, true
	default:
		return nil, false
	}
}

// ParamHint tells what a parameter of a statement is.
type ParamHint struct {
	Param   string `json:"param"` // as in RunPlan.Params
	Name    string `json:"name"`  // the parameter of the procedure
	Type    string `json:"type"`
	Default string `json:"default"` // its source, empty if there is none
	// Value is the default to begin with when HasValue; nil is NULL.
	HasValue bool    `json:"hasValue"`
	Value    *string `json:"value"`
}

// ParamHints describes the parameters of a statement that are passed to
// procedures as they are. It answers from the metadata at hand: with none
// yet there are no hints.
func (a *App) ParamHints(connID, stmt string) ([]ParamHint, error) {
	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	s := sess.meta.Current(a.ctx)
	if s == nil {
		return []ParamHint{}, nil
	}
	return paramHints(s, stmt), nil
}

func paramHints(s *meta.Schema, stmt string) []ParamHint {
	out := []ParamHint{}
	if sqlparse.Classify(stmt).PSQL {
		return out // :name is a variable there
	}
	seen := map[string]bool{}
	for _, c := range calls(significant(stmt)) {
		p, ok := s.Procedure(c.name)
		if !ok {
			continue
		}
		for i, arg := range c.args {
			if arg == "" || seen[arg] || i >= len(p.Inputs) {
				continue
			}
			seen[arg] = true
			in := p.Inputs[i]
			v, has := literal(in)
			out = append(out, ParamHint{
				Param: arg, Name: in.Name, Type: paramType(s, in),
				Default: in.Default, HasValue: has, Value: v,
			})
		}
	}
	return out
}

// call is a procedure call in a statement. args are the parameters passed,
// empty for an argument that is anything else.
type call struct {
	name string
	args []string
}

// calls finds FROM P(...), JOIN P(...) and EXECUTE PROCEDURE P, whose
// parentheses may be left out.
func calls(toks []sqlparse.Token) []call {
	var out []call
	names := paramNames(toks)
	for i := 0; i+2 < len(toks); i++ {
		exec := toks[i].Is("PROCEDURE")
		if !exec && !toks[i].Is("FROM") && !toks[i].Is("JOIN") {
			continue
		}
		name, ok := toks[i+1].Name()
		if !ok {
			continue
		}
		switch {
		case toks[i+2].Text == "(":
			out = append(out, call{name, arguments(toks[i+3:], names[i+3:])})
		case exec && toks[i+2].Text != ".":
			out = append(out, call{name, arguments(toks[i+2:], names[i+2:])})
		}
	}
	return out
}

// arguments reads a list up to the parenthesis that closes it.
func arguments(toks []sqlparse.Token, names []string) []string {
	var (
		args  []string
		arg   string
		size  int // tokens in the argument
		depth int
	)
	for i, t := range toks {
		switch t.Text {
		case "(":
			depth++
		case ")":
			depth--
		}
		if depth < 0 {
			break
		}
		if depth == 0 && t.Text == "," {
			args = append(args, arg)
			arg, size = "", 0
			continue
		}
		size++
		arg = ""
		if size == 1 {
			arg = names[i]
		}
	}
	return append(args, arg)
}

// paramNames names the tokens that are parameters as sqlparse.Prepare does.
func paramNames(toks []sqlparse.Token) []string {
	out := make([]string, len(toks))
	pos := 0
	for i, t := range toks {
		switch t.Kind {
		case sqlparse.Placeholder:
			pos++
			out[i] = strconv.Itoa(pos)
		case sqlparse.NamedParam:
			out[i] = strings.ToUpper(t.Text[1:])
		default:
		}
	}
	return out
}

// significant are the tokens without spaces and comments.
func significant(src string) []sqlparse.Token {
	var out []sqlparse.Token
	for _, t := range sqlparse.Lex(src) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			out = append(out, t)
		}
	}
	return out
}

// withoutComments keeps a line comment from hiding what goes after it.
func withoutComments(src string) string {
	var b strings.Builder
	for _, t := range sqlparse.Lex(src) {
		if t.Kind == sqlparse.Comment {
			b.WriteString(" ")
			continue
		}
		b.WriteString(t.Text)
	}
	return strings.TrimSpace(b.String())
}
