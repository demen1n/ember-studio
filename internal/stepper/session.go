package stepper

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/query"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Errors.
var (
	ErrOver    = errors.New("отладка уже закончена")
	ErrNotDone = errors.New("выполнение не дошло до конца: изменения можно только откатить")
	ErrBusy    = errors.New("сервер не прервал оператор вовремя")
	errKind    = errors.New("отладчик пока выполняет только процедуры с телом на PSQL и EXECUTE BLOCK")
)

const (
	// aliveWait bounds the check that a cancel has left the attachment.
	aliveWait = 2 * time.Second
	abortPoll = 20 * time.Millisecond
	pingLimit = 2 * time.Minute
	// maxRows of SUSPEND are kept for one answer, the others only counted.
	maxRows = 1000
)

// Session is one run of a program, in a transaction of its own. Methods
// are safe for concurrent use and run one at a time; Cancel interrupts Run.
type Session struct {
	ctx     context.Context // of the transaction
	release context.CancelFunc

	mu    sync.Mutex
	att   *fb.Attachment
	tx    *sql.Tx // nil after End
	m     *machine
	state State

	runMu  sync.Mutex
	cancel context.CancelFunc // of the running call
}

// Start begins a transaction and stops before the first statement. args are
// the texts of the parameters by Param.Arg, nil for NULL; one that is absent gets
// its default. lib has the routines to step into. ctx bounds the life of the
// session.
func Start(ctx context.Context, conn query.Attacher, p *Program, lib Library, args map[string]*string) (_ *Session, err error) {
	names, err := p.scope()
	if err != nil {
		return nil, err
	}
	s := &Session{}
	s.ctx, s.release = context.WithCancel(ctx)
	defer func() {
		if err != nil {
			s.release()
		}
	}()
	if s.att, err = conn.Attach(s.ctx); err != nil {
		return nil, err
	}
	if s.tx, err = s.att.BeginTx(s.ctx); err != nil {
		_ = s.att.Close()
		return nil, err
	}
	srv := &txServer{ctx: s.ctx, tx: s.tx, stmts: map[string]*sql.Stmt{}}
	s.m = &machine{frame: &frame{scope: names, name: p.name(), body: p.routine.Body}, sources: newSources(lib, s.att.Major(), p), srv: srv, suspend: s.suspended}
	if p.IsBlock() {
		// The server has never seen it: a mistake further on is to show
		// before anything runs.
		if err := srv.check(s.ctx, sqlparse.Prepare(p.src).SQL); err != nil {
			_ = s.end(false)
			return nil, errors.New(s.message(err))
		}
	}
	if err := s.m.prepare(s.ctx, args); err != nil {
		_ = s.end(false)
		return nil, errors.New(s.message(err))
	}
	s.m.enter(p.routine.Body)
	s.stop()
	return s, nil
}

// prepare gives the parameters and the variables their first values.
func (m *machine) prepare(ctx context.Context, args map[string]*string) error {
	given := &block{}
	for _, v := range m.vars {
		value, ok := args[v.arg]
		if v.role == RoleIn && ok {
			if value != nil {
				v.value = *value
			}
			given.assigns = append(given.assigns, v)
		}
	}
	if len(given.assigns) > 0 {
		if err := m.evaluate(ctx, given); err != nil {
			return err
		}
	}
	return m.initialize(ctx, given.assigns)
}

// initialize gives the first values to all but the parameters given.
func (m *machine) initialize(ctx context.Context, given []*variable) error {
	var plain, initial []*variable
	for _, v := range m.vars {
		switch {
		case slices.Contains(given, v):
		case v.deflt != "":
			initial = append(initial, v)
		case v.role == RoleIn:
			return fmt.Errorf("нет значения параметра %s", v.name)
		case v.domain:
			plain = append(plain, v)
		}
	}
	for _, v := range plain {
		if err := m.domainDefault(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range initial {
		b, err := m.block(v.sql+" = "+v.deflt+"\n;", nil)
		if err != nil {
			return err
		}
		b.assigns = []*variable{v}
		b.touches = slices.DeleteFunc(b.touches, func(t *variable) bool { return t == v })
		if err := m.evaluate(ctx, b); err != nil {
			return err
		}
	}
	return nil
}

// domainDefault gives a variable the default of its domain, as the server
// does. A NOT NULL one without a default has no value until it is assigned.
func (m *machine) domainDefault(ctx context.Context, v *variable) error {
	rs, err := m.srv.query(ctx, fmt.Sprintf(`EXECUTE BLOCK RETURNS (%[1]s0 %[2]s)
AS
DECLARE %[3]s %[4]s;
BEGIN
BEGIN
%[1]s0 = %[3]s;
WHEN ANY DO %[1]s0 = NULL;
END
SUSPEND;
END`, outName, v.plain, v.sql, v.full), nil)
	if err != nil {
		return err
	}
	defer rs.close()
	row, err := rs.next(ctx)
	if err != nil {
		return err
	}
	if row == nil {
		return errNoRow
	}
	v.set(row[0], rs.types()[0])
	return nil
}

// State returns where the session stands.
func (s *Session) State() State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state
}

// Run goes on. An error is about the call; those of the server are in State.
func (s *Session) Run(cmd Command) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tx == nil || s.state.Status != Paused {
		return s.state, ErrOver
	}
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	defer s.running(cancel)()

	s.state = State{Status: Paused, Suspended: s.state.Suspended, Late: s.state.Late}
	s.m.returned = nil
	for _, f := range append(s.m.callers[:len(s.m.callers):len(s.m.callers)], s.m.frame) {
		for _, v := range f.vars {
			v.changed = false
		}
	}
	s.advance(ctx, cmd)
	s.stop()
	return s.state, nil
}

// advance runs statements until one of the reasons to stop.
func (s *Session) advance(ctx context.Context, cmd Command) {
	agreed := cmd.Lasting
	depth := len(s.m.callers)
	if cmd.Mode == Into {
		if c, why := s.m.nextCall(); c == nil {
			s.state.Note = why
		}
	}
	for {
		if s.m.refusal(s.m.cur) != "" || lasting(s.m.cur) != "" && !agreed {
			return // stop tells about it
		}
		agreed = false
		s.m.returned = nil
		if err := s.m.step(ctx, cmd.Mode == Into || s.awaited(cmd.Breakpoints)); err != nil {
			s.failed(err)
			return
		}
		if s.m.cur == nil {
			s.state.Status = Finished
			return
		}
		if ctx.Err() != nil {
			s.state.Interrupted = true
			return
		}
		if s.over(cmd, len(s.m.callers)-depth) {
			return
		}
	}
}

// over tells that a command is done. deeper is how many calls more there are
// than at its start.
func (s *Session) over(cmd Command, deeper int) bool {
	halfway := s.m.halfway()
	here := Breakpoint{Unit: s.m.unit.id, Line: position(s.m.src, s.m.cur.Range().Start).Line}
	if !halfway && slices.Contains(cmd.Breakpoints, here) {
		return true
	}
	switch cmd.Mode {
	case Into:
		return true
	case Step:
		return deeper < 0 || deeper == 0 && !halfway
	case Out:
		return deeper < 0
	default:
		return false
	}
}

// awaited tells that there are breakpoints outside of the current routine:
// calls may lead to them, so none is left to the server.
func (s *Session) awaited(points []Breakpoint) bool {
	var own []int
	return slices.ContainsFunc(points, func(b Breakpoint) bool {
		if b.Unit != s.m.unit.id {
			return true
		}
		if own == nil {
			own = s.m.lines(s.m.body)
		}
		return !slices.Contains(own, b.Line)
	})
}

// Source returns the text of a unit the session has gone into, and the lines
// where a breakpoint may stand.
func (s *Session) Source(id string) (src string, lines []int, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.m.sources.units[id]
	if !ok {
		return "", nil, false
	}
	return u.src, u.lines(), true
}

// failed takes an error of a statement. One that was only canceled may run
// again, if the server has answered.
func (s *Session) failed(err error) {
	if fb.Canceled(err) && !fb.ConnLost(err) && s.alive() {
		s.state.Interrupted = true
		return
	}
	if r, ok := errors.AsType[*refused](err); ok {
		s.state.Refusal = r.text
		return
	}
	s.state.Status = Failed
	s.state.Error = s.message(err)
	_, server := fb.AsServerError(err)
	s.state.Handled = server && !fb.ConnLost(err) && s.m.handled()
}

func (s *Session) alive() bool {
	ctx, cancel := context.WithTimeout(s.ctx, aliveWait)
	defer cancel()
	return s.att.Ping(ctx) == nil
}

// stop fills in the state for the user. Callers hold s.mu.
func (s *Session) stop() {
	st := &s.state
	if st.Status == "" {
		st.Status = Paused
	}
	if st.Status == Paused {
		if s.m.cur == nil { // an empty procedure
			st.Status = Finished
		} else if st.Refusal == "" {
			st.Refusal = s.m.refusal(s.m.cur)
		}
		if s.m.cur != nil && st.Refusal == "" && !s.m.halfway() {
			st.Lasting = lasting(s.m.cur)
		}
	}
	for _, l := range s.m.levels() {
		st.Late = st.Late || l.rows != nil && l.rows.late
	}
	st.Frames = []Frame{s.m.shown()}
	for _, f := range slices.Backward(s.m.callers) {
		st.Frames = append(st.Frames, f.shown())
	}
	if v := s.m.returned; v != nil {
		shown := v.shown()
		st.Returned = &shown
	}
	if st.Rows == nil {
		st.Rows = [][]any{}
	}
}

// suspended takes a row of SUSPEND.
func (s *Session) suspended(vars []*variable) {
	s.state.Suspended++
	if len(s.state.Rows) >= maxRows {
		return
	}
	row := make([]any, len(vars))
	for i, v := range vars {
		row[i] = query.Cell(v.value, v.dbType)
	}
	s.state.Rows = append(s.state.Rows, row)
}

var (
	// The server counts lines in the generated block, not in the procedure.
	blockLine = regexp.MustCompile(`(?m)^\s*At block line: \d+, col: \d+\s*$\n?`)
	generated = regexp.MustCompile(`DBG\$[OC](\d+)`)
)

// message is the text of an error in terms of the procedure.
func (s *Session) message(err error) string {
	if fb.ConnLost(err) {
		return "Соединение с сервером потеряно, транзакция отладчика откачена."
	}
	text := err.Error()
	if se, ok := fb.AsServerError(err); ok {
		text = se.Message
	}
	text = blockLine.ReplaceAllString(text, "")
	text = generated.ReplaceAllStringFunc(text, func(name string) string {
		i, err := strconv.Atoi(name[len(outName):])
		if err != nil || i >= len(s.m.assigned) {
			return name
		}
		return s.m.assigned[i].name
	})
	return strings.TrimSpace(text)
}

// Cancel interrupts the running call, if any.
func (s *Session) Cancel() {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Session) running(cancel context.CancelFunc) func() {
	s.runMu.Lock()
	s.cancel = cancel
	s.runMu.Unlock()
	return func() {
		s.runMu.Lock()
		s.cancel = nil
		s.runMu.Unlock()
	}
}

// Commit keeps what the procedure did. It is only for one that has finished:
// on an error the server would have undone all of it.
func (s *Session) Commit() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tx == nil {
		return ErrOver
	}
	if s.state.Status != Finished {
		return ErrNotDone
	}
	return s.end(true)
}

// Abort interrupts what runs and rolls back. When the server does not stop
// the statement within wait, it gives up with ErrBusy.
func (s *Session) Abort(wait time.Duration) error {
	for deadline := time.Now().Add(wait); !s.mu.TryLock(); {
		if time.Now().After(deadline) {
			return ErrBusy
		}
		s.Cancel()
		time.Sleep(abortPoll)
	}
	defer s.mu.Unlock()
	return s.end(false)
}

// end finishes the transaction. Callers hold s.mu, or nobody else has s yet.
func (s *Session) end(commit bool) error {
	if s.tx == nil {
		return nil
	}
	s.m.abandon()
	tx, att := s.tx, s.att
	s.tx = nil
	defer s.release()
	defer att.Close() //nolint:errcheck // returning a connection to the pool
	if commit {
		return fb.Commit(tx)
	}
	if err := tx.Rollback(); err != nil && !fb.ConnLost(err) && !errors.Is(err, sql.ErrTxDone) {
		return fmt.Errorf("roll back: %w", err)
	}
	return nil
}

// KeepAlive uses the connection of a session that waits for the user.
func (s *Session) KeepAlive(ctx context.Context) {
	if !s.mu.TryLock() {
		return
	}
	defer s.mu.Unlock()
	if s.tx == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, pingLimit)
	defer cancel()
	_ = s.att.Ping(ctx) // the next step tells about a loss
}
