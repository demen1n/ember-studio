package stepper

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/demen1n/ember-studio/internal/psql"
)

// server runs blocks in the transaction of the debugger.
type server interface {
	query(ctx context.Context, sql string, args []any) (rows, error)
}

// rows are what a block returns; next gives nil after the last one.
type rows interface {
	next(ctx context.Context) ([]any, error)
	types() []string
	close()
}

var (
	errNoRow    = errors.New("блок не вернул значений")
	errNoLoop   = errors.New("нет цикла для LEAVE или CONTINUE")
	errLostLoop = errors.New("чтение строк цикла прервано, продолжить его нельзя")
)

// level is what goes on around the current statement: a block, or a loop.
type level struct {
	block *psql.Block
	next  int // of its statements

	loop  psql.Statement
	label string
	rows  *ahead // of a FOR
	// reader is the procedure whose rows the loop or the SELECT INTO reads,
	// found is how many the query has taken.
	reader *frame
	found  int64
}

// machine is the state of a program between two statements.
type machine struct {
	*frame           // the routine under way
	callers []*frame // the program itself first
	sources *sources
	srv     server
	suspend func([]*variable) // takes the row of a SUSPEND of the program
	// returned is the value of the function that ended last.
	returned *variable
	// assigned are the variables of the last block, to name them in errors.
	assigned []*variable
}

// enter goes to a statement: into a block, to its first one.
func (m *frame) enter(st psql.Statement) {
	if b, ok := st.(*psql.Block); ok {
		m.stack = append(m.stack, &level{block: b})
		m.advance()
		return
	}
	m.cur = st
}

// advance goes to what follows the statement that is over.
func (m *frame) advance() {
	for len(m.stack) > 0 {
		top := m.stack[len(m.stack)-1]
		if top.loop != nil { // the next turn
			m.cur = top.loop
			return
		}
		if top.next < len(top.block.Statements) {
			top.next++
			m.enter(top.block.Statements[top.next-1])
			return
		}
		m.pop()
	}
	m.cur = nil
}

func (m *frame) pop() {
	top := m.stack[len(m.stack)-1]
	if top.rows != nil {
		top.rows.close()
	}
	if top.reader != nil {
		top.reader.finish()
	}
	m.stack = m.stack[:len(m.stack)-1]
}

// finish ends the routine and releases its loops.
func (m *frame) finish() {
	for len(m.stack) > 0 {
		m.pop()
	}
	m.cur = nil
}

// levels are those of all the routines under way.
func (m *machine) levels() []*level {
	out := slices.Clone(m.stack)
	for _, f := range m.callers {
		out = append(out, f.stack...)
	}
	return out
}

// abandon releases the loops of all the routines.
func (m *machine) abandon() {
	m.finish()
	for _, f := range m.callers {
		f.finish()
	}
}

// handled tells that WHEN of a block around may catch an error here.
func (m *machine) handled() bool {
	return slices.ContainsFunc(m.levels(), func(l *level) bool {
		return l.block != nil && len(l.block.Handlers) > 0
	})
}

// step runs the current statement and goes to the next, or with into goes
// into the first call of it that has not been made yet. After an error the
// current statement stays, and the variables too.
func (m *machine) step(ctx context.Context, into bool) error {
	if !m.called {
		if err := m.perform(ctx, into); err != nil {
			return err
		}
	}
	if err := m.unwind(ctx); err != nil {
		return err
	}
	if m.cur == nil && m.result != nil {
		m.suspend([]*variable{m.result}) // the program is a function
	}
	return nil
}

func (m *machine) perform(ctx context.Context, into bool) error {
	if into {
		if c, _ := m.nextCall(); c != nil {
			return m.call(ctx, c)
		}
	}
	f := m.frame
	err := m.execute(ctx)
	if r, ok := errors.AsType[*refused](err); ok {
		// What cannot run as a whole may still go step by step.
		if c, _ := m.nextCall(); c != nil {
			return m.call(ctx, c)
		}
		return r
	}
	if err == nil {
		f.done = nil
	}
	return err
}

func (m *machine) execute(ctx context.Context) error {
	switch st := m.cur.(type) {
	case *psql.If:
		yes, err := m.test(ctx, st.Cond)
		if err != nil {
			return err
		}
		switch {
		case yes:
			m.enter(st.Then)
		case st.Else != nil:
			m.enter(st.Else)
		default:
			m.advance()
		}
	case *psql.While:
		return m.while(ctx, st)
	case *psql.ForSelect:
		return m.turn(ctx, st, st.Label, st.Body)
	case *psql.ForExecute:
		return m.turn(ctx, st, st.Label, st.Body)
	case *psql.Leave, *psql.Continue, *psql.Suspend, *psql.Exit, *psql.Return:
		return m.jump(ctx, st)
	default:
		if _, ok := st.(*psql.Call); ok && slices.ContainsFunc(m.done, func(d doneCall) bool { return d.Start == st.Range().Start }) {
			m.advance() // nobody needs its value
			return nil
		}
		if err := m.run(ctx, st); err != nil {
			return err
		}
		m.advance()
	}
	return nil
}

// jump runs a statement that leads elsewhere than to the next one.
func (m *machine) jump(ctx context.Context, st psql.Statement) error {
	switch st := st.(type) {
	case *psql.Leave:
		return m.leave(st.Label, false)
	case *psql.Continue:
		return m.leave(st.Label, true)
	case *psql.Suspend:
		if m.reads {
			return m.yield(ctx)
		}
		if len(m.callers) > 0 { // EXECUTE PROCEDURE takes one row
			m.finish()
			return nil
		}
		m.suspend(m.role(RoleOut))
		m.advance()
	case *psql.Return:
		return m.returns(ctx, st)
	case *psql.Exit:
		m.finish()
	}
	return nil
}

// run has the server run a statement as it is.
func (m *machine) run(ctx context.Context, st psql.Statement) error {
	b, err := m.block(m.text(st.Range()), targets(st))
	if err != nil {
		return err
	}
	switch st := st.(type) {
	case *psql.SQL:
		b.counts = true
		b.keepsNull = st.Verb == "SELECT" || st.Verb == "WITH"
	case *psql.ExecuteStatement:
		b.counts = true
		b.keepsNull = true
	case *psql.Autonomous:
		b.counts, b.whole = true, true
		for _, v := range b.reads {
			b.touch(v)
		}
	}
	err = m.evaluate(ctx, b)
	if _, ok := st.(*psql.SQL); ok && err == nil {
		m.wrote = !b.keepsNull && m.rowCount > 0
	}
	return err
}

// evaluate runs a block of one row and takes the variables from it.
func (m *machine) evaluate(ctx context.Context, b *block) error {
	_, err := m.one(ctx, b)
	return err
}

// test evaluates a condition.
func (m *machine) test(ctx context.Context, cond psql.Span) (bool, error) {
	b, err := m.block(m.text(cond), nil)
	if err != nil {
		return false, err
	}
	b.cond = true
	return m.one(ctx, b)
}

func (m *machine) one(ctx context.Context, b *block) (yes bool, err error) {
	rs, err := m.open(ctx, b)
	if err != nil {
		return false, err
	}
	defer rs.close()
	row, err := rs.next(ctx)
	if err != nil {
		return false, err
	}
	if row == nil {
		return false, errNoRow
	}
	// To the end: closed halfway, the block would not be over.
	if _, err := rs.next(ctx); err != nil {
		return false, err
	}
	if b.cond {
		yes = fmt.Sprint(row[0]) == "1"
		m.take(b, row[1:], rs.types()[1:])
		return yes, nil
	}
	m.take(b, row, rs.types())
	return false, nil
}

func (m *machine) open(ctx context.Context, b *block) (rows, error) {
	m.assigned = b.assigns
	text, args := b.text()
	return m.srv.query(ctx, text, args)
}

// take stores the values a block returned.
func (m *machine) take(b *block, row []any, types []string) {
	vars := b.returned()
	for i, v := range vars {
		v.set(row[i], types[i])
	}
	if b.counts {
		m.rowCount, _ = row[len(vars)].(int64)
	}
}

// block prepares a piece of the source to run.
func (m *machine) block(code string, names []psql.Name) (*block, error) {
	b, err := m.scope.block(code, names)
	if err != nil {
		return nil, err
	}
	for _, t := range significant(b.code) {
		for _, d := range m.done {
			if t.Text == d.value.sql {
				b.read(d.value)
			}
		}
	}
	b.rows = m.rowCount
	return b, nil
}

func (m *machine) while(ctx context.Context, st *psql.While) error {
	yes, err := m.test(ctx, st.Cond)
	if err != nil {
		return err
	}
	again := m.looping(st)
	if !yes {
		if again {
			m.pop()
		}
		m.advance()
		return nil
	}
	if !again {
		m.stack = append(m.stack, &level{loop: st, label: st.Label})
	}
	m.enter(st.Body)
	return nil
}

// looping tells that a loop is at its next turn, not at the start.
func (m *machine) looping(st psql.Statement) bool {
	return len(m.stack) > 0 && m.stack[len(m.stack)-1].loop == st
}

// turn takes the next row of a FOR, opening it at the first one.
func (m *machine) turn(ctx context.Context, st psql.Statement, label string, body psql.Statement) error {
	if m.looping(st) && m.stack[len(m.stack)-1].reader != nil {
		m.resume(m.stack[len(m.stack)-1].reader)
		return nil
	}
	b, err := m.block(m.head(st).Of(m.src), targets(st))
	if err != nil {
		return err
	}
	b.loop, b.counts = true, true
	if !m.looping(st) {
		// The server runs a procedure in turns with the body.
		b.live = m.suspends(body) || m.readsProcedure(st)
		rs, err := m.open(ctx, b)
		if err != nil {
			return err
		}
		a := &ahead{rs: rs, types: rs.types(), live: b.live}
		if err := a.start(ctx); err != nil {
			return err
		}
		m.rowCount, m.wrote = 0, false
		m.stack = append(m.stack, &level{loop: st, label: label, rows: a})
	}
	l := m.stack[len(m.stack)-1]
	row, err := l.rows.next(ctx)
	if err != nil {
		return err
	}
	if row == nil {
		m.pop()
		m.advance()
		return nil
	}
	count := m.rowCount
	m.take(b, row, l.rows.types)
	m.rowCount = count
	m.fetched()
	m.enter(body)
	return nil
}

// leave ends a loop, the innermost one without a label, or its turn.
func (m *machine) leave(label string, again bool) error {
	for len(m.stack) > 0 {
		top := m.stack[len(m.stack)-1]
		if top.loop == nil || label != "" && top.label != label {
			m.pop()
			continue
		}
		if !again {
			m.pop()
		}
		m.advance()
		return nil
	}
	return errNoLoop
}

// role are the parameters or the variables of a scope.
func (s *scope) role(role string) []*variable {
	var out []*variable
	for _, v := range s.vars {
		if v.role == role {
			out = append(out, v)
		}
	}
	return out
}
