package stepper

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/psql"
)

// maxCalls is how deep the debugger goes; the server has about the same limit.
const maxCalls = 750

// frame is a routine under way.
type frame struct {
	*scope
	name  string
	body  *psql.Block
	stack []*level
	// cur is the statement to run next, nil after the last one.
	cur      psql.Statement
	rowCount int64
	wrote    bool      // what rowCount counts are rows changed
	result   *variable // of a function
	reads    bool      // a query takes its rows

	// site is the place in the caller where the function was called.
	site psql.Span
	// done are the calls of cur whose values are known already.
	done []doneCall
	// called tells that the procedure of cur has run; outs are its results.
	called bool
	outs   []*variable
}

type doneCall struct {
	psql.Span
	value *variable
}

// call is a call to step into.
type call struct {
	*callee
	site psql.Span
	args []psql.Span
	rows *rowSource // of a query that reads the procedure
}

// halfway tells that a part of the current statement has run.
func (f *frame) halfway() bool { return f.called || len(f.done) > 0 }

// text is a part of the source with the known values in place of the calls.
func (f *frame) text(span psql.Span) string {
	var out strings.Builder
	at := span.Start
	for _, d := range f.outermost() {
		if d.Start < at || d.End > span.End {
			continue
		}
		out.WriteString(f.src[at:d.Start] + d.value.sql)
		at = d.End
	}
	out.WriteString(f.src[at:span.End])
	return out.String()
}

// outermost are the calls done, in order, without the arguments of others.
func (f *frame) outermost() []doneCall {
	out := slices.Clone(f.done)
	slices.SortFunc(out, func(a, b doneCall) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return b.End - a.End
	})
	end := 0
	return slices.DeleteFunc(out, func(d doneCall) bool {
		inside := d.End <= end
		end = max(end, d.End)
		return inside
	})
}

func (f *frame) isDone(span psql.Span) bool {
	return slices.ContainsFunc(f.done, func(d doneCall) bool { return d.Start <= span.Start && span.End <= d.End })
}

// values are the expressions of a statement, in the order of evaluation,
// whose calls the debugger may make itself. Queries are none: the server
// calls their functions for every row.
func values(st psql.Statement) []psql.Span {
	switch st := st.(type) {
	case *psql.Assign:
		return []psql.Span{st.Value}
	case *psql.Return:
		return []psql.Span{st.Value}
	case *psql.If:
		return []psql.Span{st.Cond}
	case *psql.While:
		return []psql.Span{st.Cond}
	case *psql.ExecuteProcedure:
		return st.Args
	case *psql.Call:
		return []psql.Span{st.Span}
	}
	return nil
}

// nextCall finds the call to step into. Without one, why may tell what is in
// the way.
func (m *machine) nextCall() (_ *call, why string) {
	for _, span := range values(m.cur) {
		c, reason := m.callIn(span)
		if c != nil {
			return c, ""
		}
		if reason != "" {
			why = reason
			break // the calls after it have to wait for it
		}
	}
	st, ok := m.cur.(*psql.ExecuteProcedure)
	if !ok {
		if c, reason := m.cursorCall(); c != nil || reason != "" {
			return c, reason
		}
		return nil, why
	}
	to, reason := m.sources.resolve(m.scope, psql.Procedure, st.Name)
	if to == nil {
		if reason != "" {
			why = reason
		}
		return nil, why
	}
	return &call{callee: to, args: st.Args}, ""
}

// callIn finds the first call of an expression that is surely made. One the
// server has to make keeps the debugger from those after it, but not from the
// call it is an argument of.
func (m *machine) callIn(span psql.Span) (_ *call, why string) {
	barrier := span.End
	for _, s := range sites(m.src, span) {
		if m.isDone(s.Span) || s.Start > barrier {
			continue
		}
		to, reason := m.sources.resolve(m.scope, psql.Function, s.name)
		if to == nil && reason == "" {
			continue // of the server itself
		}
		if to != nil && !s.maybe {
			return &call{callee: to, site: s.Span, args: s.args}, ""
		}
		if reason == "" {
			reason = fmt.Sprintf("Вызов %s стоит в условной части выражения: выполнится он или нет, решает сервер, поэтому зайти в него нельзя.", to.name)
		}
		barrier, why = min(barrier, s.Start), reason
	}
	return nil, why
}

func newFrame(c *callee) *frame {
	f := &frame{scope: newScope(c.unit, c.routine, c.outer), name: c.name, body: c.routine.Body}
	if r := c.routine.Returns; r != nil {
		f.result = newVariable(c.unit.src, RoleLocal, r)
		f.result.name, f.result.sql = resultName, "DBG$RET"
	}
	params := f.role(RoleIn)
	for i, d := range c.defaults {
		if i < len(params) && params[i].deflt == "" {
			params[i].deflt = d
		}
	}
	return f
}

// call goes into a routine: evaluates the arguments and stops before its first
// statement.
func (m *machine) call(ctx context.Context, c *call) error {
	if len(m.callers) >= maxCalls {
		return &refused{fmt.Sprintf("Глубина вызовов достигла %d.", maxCalls)}
	}
	f := newFrame(c.callee)
	f.site = c.site
	params := f.role(RoleIn)
	if len(c.args) > len(params) {
		return &refused{fmt.Sprintf("Число параметров вызова %s не сходится с его текстом.", c.name)}
	}
	given := params[:len(c.args)]
	if err := m.pass(ctx, c.args, given); err != nil {
		return err
	}
	f.reads = c.rows != nil
	if f.reads {
		m.read(f)
		m.rowCount, m.wrote = 0, false
	}
	m.resume(f)
	if err := m.initialize(ctx, given); err != nil {
		m.leaveCall()
		if f.reads {
			m.pop()
		}
		return err
	}
	m.enter(c.routine.Body)
	return nil
}

// pass evaluates arguments where the call stands and gives them to params.
func (m *machine) pass(ctx context.Context, args []psql.Span, params []*variable) error {
	if len(args) == 0 {
		return nil
	}
	var code strings.Builder
	temps := make([]*variable, len(args))
	for i, a := range args {
		temps[i] = params[i].copyAs(fmt.Sprintf("DBG$A%d", i))
		temps[i].name = params[i].name // for errors
		fmt.Fprintf(&code, "%s = %s\n;", temps[i].sql, m.text(a))
	}
	b, err := m.block(code.String(), nil)
	if err != nil {
		return err
	}
	b.assigns = temps
	if err := m.evaluate(ctx, b); err != nil {
		return err
	}
	for i, t := range temps {
		params[i].value, params[i].dbType = t.value, t.dbType
	}
	return nil
}

// copyAs is a variable of the same type and value under a name of the debugger.
func (v *variable) copyAs(name string) *variable {
	c := *v
	c.name, c.sql, c.deflt = name, name, ""
	return &c
}

func (m *machine) leaveCall() {
	last := len(m.callers) - 1
	m.frame, m.callers = m.callers[last], m.callers[:last]
}

// unwind leaves the routines that are over and finishes the calls of
// procedures. A function leaves its value to the statement that called it.
func (m *machine) unwind(ctx context.Context) error {
	for {
		switch {
		case m.called:
			if err := m.deliver(ctx); err != nil {
				return err
			}
			m.called, m.outs, m.done = false, nil, nil
			m.advance()
		case m.cur == nil && len(m.callers) > 0:
			m.back()
		default:
			return nil
		}
	}
}

func (m *machine) back() {
	f := m.frame
	m.leaveCall()
	if f.reads {
		m.ended()
		return
	}
	if f.result == nil {
		m.called, m.outs = true, f.role(RoleOut)
		return
	}
	v := f.result.copyAs(fmt.Sprintf("DBG$R%d", len(m.done)))
	m.done = append(m.done, doneCall{f.site, v})
	m.returned = f.result.copyAs(f.name)
}

// ended goes on after a query whose procedure has no more rows.
func (m *machine) ended() {
	m.pop()
	m.advance()
}

// deliver gives the results of a procedure to the variables after
// RETURNING_VALUES.
func (m *machine) deliver(ctx context.Context) error {
	st, ok := m.cur.(*psql.ExecuteProcedure)
	if !ok || len(st.Into) == 0 {
		return nil
	}
	if len(st.Into) != len(m.outs) {
		return &refused{"Число переменных после RETURNING_VALUES не сходится с текстом процедуры."}
	}
	var code strings.Builder
	var temps []*variable
	for i, n := range st.Into {
		to := m.named([]psql.Name{n})
		if len(to) == 0 {
			return &refused{fmt.Sprintf("Отладчик не знает переменную %s.", n.Of(m.src))}
		}
		t := m.outs[i].copyAs(fmt.Sprintf("DBG$A%d", i))
		temps = append(temps, t)
		fmt.Fprintf(&code, "%s = %s;\n", to[0].sql, t.sql)
	}
	b := &block{code: code.String(), reads: temps, assigns: m.named(st.Into)}
	return m.evaluate(ctx, b)
}

// returns evaluates RETURN and ends the function.
func (m *machine) returns(ctx context.Context, st *psql.Return) error {
	b, err := m.block(m.result.sql+" = "+m.text(st.Value)+"\n;", nil)
	if err != nil {
		return err
	}
	b.assigns = []*variable{m.result}
	if err := m.evaluate(ctx, b); err != nil {
		return err
	}
	m.finish()
	return nil
}
