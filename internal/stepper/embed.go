package stepper

import (
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// The server runs the statements of a package outside of it. There a public
// routine needs the name of its package, and a private one is not to be seen
// at all: its text goes into the block as a local subroutine.

// refused is why the debugger cannot run a statement.
type refused struct{ text string }

func (r *refused) Error() string { return r.text }

// member is a private routine of a package.
type member struct {
	kind psql.Kind
	name string
}

// adapt makes a piece of a package body run outside of the package. need are
// the private routines it calls. local are names that hide those of the package.
func (p *pack) adapt(code string, local func(psql.Kind, string) bool) (_ string, need []member) {
	if p == nil {
		return code, nil
	}
	var out strings.Builder
	toks := significant(code)
	at := 0
	for i, t := range toks {
		name, ok := t.Name()
		if !ok || i > 0 && toks[i-1].Text == "." {
			continue
		}
		if own, kind := p.qualified(toks[i:]); own != "" { // PKG.PRIVATE
			out.WriteString(code[at:t.Start])
			at = toks[i+2].Start
			need = append(need, member{kind, own})
			continue
		}
		kind, ok := p.called(toks, i, name)
		if !ok || local(kind, name) {
			continue
		}
		if p.private(kind, name) {
			need = append(need, member{kind, name})
			continue
		}
		out.WriteString(code[at:t.Start] + p.sql + ".")
		at = t.Start
	}
	out.WriteString(code[at:])
	return out.String(), need
}

// qualified recognizes a private routine with the name of its package.
func (p *pack) qualified(toks []sqlparse.Token) (string, psql.Kind) {
	if len(toks) < 3 || nameOf(toks[0]) != p.name || toks[1].Text != "." {
		return "", 0
	}
	name, _ := toks[2].Name()
	for _, k := range []psql.Kind{psql.Function, psql.Procedure} {
		if p.private(k, name) {
			return name, k
		}
	}
	return "", 0
}

// called tells whether a name in a text is a call of a routine of the package.
func (p *pack) called(toks []sqlparse.Token, i int, name string) (psql.Kind, bool) {
	var prev sqlparse.Token
	if i > 0 {
		prev = toks[i-1]
	}
	parens := i+1 < len(toks) && toks[i+1].Text == "("
	from := prev.Is("FROM") || prev.Is("JOIN")
	switch {
	case from && !parens && p.table(name): // it goes before a procedure
		return 0, false
	case from, prev.Is("PROCEDURE"):
		return psql.Procedure, p.has(psql.Procedure, name)
	case !parens || prev.Is("INTO"): // INSERT INTO T (...)
		return 0, false
	case p.has(psql.Function, name):
		return psql.Function, true
	default: // FROM A, P(...)
		return psql.Procedure, p.has(psql.Procedure, name)
	}
}

// text is a private routine as a local subroutine.
type text struct {
	head string // with the defaults
	body string // from AS on
	bare string // the whole without the defaults
	need []member
}

// embed returns declarations of private routines and of those they call, each
// after what it calls. Those that call each other need headers ahead, which
// Firebird 3 does not have.
func (p *pack) embed(need []member) (headers, bodies []string, err error) {
	texts := map[member]*text{}
	var order []member
	open := map[member]bool{}
	circle := false
	var visit func(m member) error
	visit = func(m member) error {
		if texts[m] != nil {
			circle = circle || open[m]
			return nil
		}
		t, err := p.text(m)
		if err != nil {
			return err
		}
		texts[m], open[m] = t, true
		for _, n := range t.need {
			if n == m {
				continue // it sees itself
			}
			if err := visit(n); err != nil {
				return err
			}
		}
		open[m] = false
		order = append(order, m)
		return nil
	}
	for _, m := range need {
		if err := visit(m); err != nil {
			return nil, nil, err
		}
	}
	if circle && !p.ahead {
		return nil, nil, &refused{fmt.Sprintf("Приватные подпрограммы пакета %s вызывают друг друга по кругу. На Firebird 3 отладчик не может выполнить их целиком.", p.name)}
	}
	for _, m := range order {
		t := texts[m]
		if circle {
			headers = append(headers, t.head+";")
			bodies = append(bodies, t.bare)
			continue
		}
		bodies = append(bodies, t.head+" "+t.body)
	}
	return headers, bodies, nil
}

func (p *pack) text(m member) (*text, error) {
	r := p.body.find(m.kind, m.name, true)
	if r == nil || r.Body == nil {
		return nil, &refused{fmt.Sprintf("Приватную %s.%s отладчик выполнить не может: у неё нет тела на PSQL.", p.name, m.name)}
	}
	for _, d := range r.Declarations {
		if _, ok := d.(*psql.Routine); ok {
			return nil, &refused{fmt.Sprintf("В приватной %s.%s есть свои подпрограммы: целиком отладчик её выполнить не может, в неё можно только зайти.", p.name, m.name)}
		}
	}
	t := &text{}
	t.head, t.body, t.bare = p.parts(r)
	if d := p.body.find(m.kind, m.name, false); d != nil {
		t.head = strings.TrimSuffix(d.Of(p.body.src), ";")
	}
	t.head, t.bare = "DECLARE "+t.head, "DECLARE "+t.bare
	for _, s := range []*string{&t.head, &t.body, &t.bare} {
		var more []member
		*s, more = p.adapt(*s, func(psql.Kind, string) bool { return false })
		t.need = append(t.need, more...)
	}
	return t, nil
}

// parts splits a routine into its header and the body. bare is the whole
// without defaults, which only the first declaration may have.
func (p *pack) parts(r *psql.Routine) (head, body, bare string) {
	src := p.body.src
	toks := significant(r.Of(src))
	depth, end := 0, len(r.Of(src))
	for _, t := range toks {
		switch {
		case t.Text == "(":
			depth++
		case t.Text == ")":
			depth--
		case depth == 0 && t.Is("AS"):
			end = min(end, t.Start)
		}
	}
	head, body = strings.TrimSpace(r.Of(src)[:end]), r.Of(src)[end:]
	bare = r.Of(src)
	for _, in := range slices.Backward(r.In) {
		if in.Default.Empty() {
			continue
		}
		from, to := 0, in.Default.End-r.Start
		for _, t := range toks { // "=" or DEFAULT
			if t.Start < in.Default.Start-r.Start {
				from = t.Start
			}
		}
		bare = bare[:from] + bare[to:]
	}
	return head, body, bare
}
