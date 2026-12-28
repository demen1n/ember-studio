package stepper

import (
	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// site is something like a function call in an expression.
type site struct {
	psql.Span
	name psql.Name
	args []psql.Span
	// maybe tells that the server may not evaluate it, or not just once.
	maybe bool
}

// group is what is open around a token: parentheses or CASE.
type group struct {
	call *site // whose arguments these are
	// base tells that the whole group may be left out, maybe that this holds
	// for what follows.
	base, maybe bool
	lazy        bool // only its first argument is always evaluated
	isCase      bool
	since       int       // where the present condition starts
	arg         psql.Span // the present argument, empty before its first token
}

// lazy functions evaluate what follows the first argument when they need it.
var lazyFunctions = []string{"COALESCE", "IIF", "DECODE"}

// sites finds the calls of an expression in the order the server makes them:
// from left to right, the arguments before the call.
func sites(src string, span psql.Span) []site {
	var out []site
	toks := significant(span.Of(src))
	stack := []*group{{}}
	for i, t := range toks {
		t.Start, t.End = t.Start+span.Start, t.End+span.Start
		top := stack[len(stack)-1]
		switch {
		case t.Text == ")" && len(stack) > 1:
			stack = stack[:len(stack)-1]
			if c := top.call; c != nil {
				top.endArg()
				c.End = t.End
				out = append(out, *c)
			}
			stack[len(stack)-1].extend(t)
			continue
		case t.Is("END") && top.isCase:
			stack = stack[:len(stack)-1]
			stack[len(stack)-1].extend(t)
			continue
		case t.Text == "," && !top.isCase:
			top.endArg()
			top.maybe, top.since = top.base || top.lazy, t.End
			continue
		}
		top.extend(t)
		switch {
		case t.Text == "(":
			g := opened(toks[:i], span.Start, top.maybe)
			g.since = t.End
			stack = append(stack, g)
		case t.Is("CASE"):
			stack = append(stack, &group{base: true, maybe: true, isCase: true})
		default:
			top.condition(t, out)
		}
	}
	return out
}

// condition looks for the words that make calls depend on something: those
// after them, or those in out before them.
func (g *group) condition(t sqlparse.Token, out []site) {
	switch {
	case t.Is("AND"), t.Is("OR"):
		g.maybe, g.since = true, t.End
	case t.Is("SELECT"):
		g.base, g.maybe = true, true
	case t.Is("IN"), t.Is("ANY"), t.Is("SOME"), t.Is("ALL"):
		// What is on the left is evaluated for every value on the right.
		for i := range out {
			out[i].maybe = out[i].maybe || out[i].Start >= g.since
		}
	}
}

// opened is the group of a parenthesis after the tokens before.
func opened(before []sqlparse.Token, base int, maybe bool) *group {
	g := &group{base: maybe, maybe: maybe}
	n := len(before)
	if n == 0 {
		return g
	}
	last := before[n-1]
	if last.Is("IN") || last.Is("NULLIF") {
		g.base, g.maybe = true, true
	}
	for _, f := range lazyFunctions {
		g.lazy = g.lazy || last.Is(f)
	}
	name, ok := last.Name()
	if !ok {
		return g
	}
	c := &site{maybe: maybe, name: psql.Name{Name: name}}
	c.Start, c.End = last.Start+base, last.End+base
	if n >= 3 && before[n-2].Text == "." {
		if c.name.Qualifier, ok = before[n-3].Name(); !ok {
			return g
		}
		c.Start = before[n-3].Start + base
	}
	c.name.Span = c.Span
	g.call = c
	return g
}

// extend adds a token to the present argument.
func (g *group) extend(t sqlparse.Token) {
	if g.arg.Empty() {
		g.arg.Start = t.Start
	}
	g.arg.End = t.End
}

func (g *group) endArg() {
	if g.call != nil && !g.arg.Empty() {
		g.call.args = append(g.call.args, g.arg)
	}
	g.arg = psql.Span{}
}
