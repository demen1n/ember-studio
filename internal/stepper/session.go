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
	"github.com/demen1n/ember-studio/internal/psql"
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

// Status tells where a session is.
type Status string

// Statuses.
const (
	Paused   Status = "paused"
	Finished Status = "finished"
	Failed   Status = "failed" // on an error of the server
)

// Mode is how far Run goes.
type Mode string

// Modes.
const (
	Step     Mode = "step"     // one statement
	Continue Mode = "continue" // to a breakpoint or the end
)

// Command is what Run is to do.
type Command struct {
	Mode Mode `json:"mode"`
	// Breakpoints are lines; to run to the cursor, that line is one of them.
	Breakpoints []int `json:"breakpoints"`
	// Lasting agrees to the statement State.Lasting warns about.
	Lasting bool `json:"lasting"`
}

// Variable is a variable as the user sees it.
type Variable struct {
	Name    string `json:"name"`
	Role    string `json:"role"`
	Type    string `json:"type"`
	Value   any    `json:"value"` // a cell, see query.Cell
	Changed bool   `json:"changed"`
}

// State is what the user sees when the debugger stops.
type State struct {
	Status Status `json:"status"`
	// At is the statement to run next, or the one that failed.
	At   *Place     `json:"at"`
	Vars []Variable `json:"vars"`
	// Rows are those of SUSPEND since the last answer, Suspended counts all.
	Rows      [][]any `json:"rows"`
	Suspended int     `json:"suspended"`
	Error     string  `json:"error"` // of the server
	// Handled tells that a WHEN around might have caught the error.
	Handled bool `json:"handled"`
	// Refusal tells why the debugger cannot run the statement At.
	Refusal string `json:"refusal"`
	// Lasting warns that a rollback will not undo the statement At.
	Lasting     string `json:"lasting"`
	Interrupted bool   `json:"interrupted"` // by Cancel
	// Late tells that a loop has too many rows to read them all beforehand:
	// it may see what its body changes, though on the server it does not.
	Late bool `json:"late"`
}

// Program is a procedure or an EXECUTE BLOCK ready to be debugged.
type Program struct {
	src     string
	routine *psql.Routine
}

// Load parses the source of a procedure or an EXECUTE BLOCK.
func Load(src string) (*Program, error) {
	u, err := psql.Parse(src)
	if pe, ok := errors.AsType[*psql.Error](err); ok {
		at := position(src, pe.Offset)
		return nil, fmt.Errorf("строка %d, столбец %d: %w", at.Line, at.Column, err)
	}
	if err != nil {
		return nil, err
	}
	if u.Kind != psql.Procedure && u.Kind != psql.ExecuteBlock || u.Routines[0].Body == nil {
		return nil, errKind
	}
	p := &Program{src: src, routine: u.Routines[0]}
	if _, err := p.scope(); err != nil {
		return nil, err
	}
	return p, nil
}

// IsBlock tells an EXECUTE BLOCK from a procedure.
func (p *Program) IsBlock() bool { return p.routine.Kind == psql.ExecuteBlock }

func (p *Program) scope() (*scope, error) {
	s := newScope(p.src, p.routine)
	if p.IsBlock() {
		if err := bindInputs(s.vars); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// Param is a parameter to give a value to.
type Param struct {
	Arg  string // its key in the arguments of Start
	Name string
	Type string // as the source has it
}

// Params are the parameters in order.
func (p *Program) Params() []Param {
	s, err := p.scope()
	if err != nil { // Load has checked it
		return nil
	}
	var out []Param
	for _, v := range s.vars {
		if v.role == RoleIn {
			out = append(out, Param{Arg: v.arg, Name: v.name, Type: v.full})
		}
	}
	return out
}

// Lines are the lines where a breakpoint may stand.
func (p *Program) Lines() []int { return newScope(p.src, p.routine).lines(p.routine.Body) }

// Outputs are the names of the columns SUSPEND fills.
func (p *Program) Outputs() []string {
	out := make([]string, 0, len(p.routine.Out))
	for _, v := range p.routine.Out {
		out = append(out, v.Name.Name)
	}
	return out
}

// Session is one run of a program, in a transaction of its own. Methods
// are safe for concurrent use and run one at a time; Cancel interrupts Run.
type Session struct {
	ctx     context.Context // of the transaction
	release context.CancelFunc
	body    *psql.Block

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
// its default. ctx bounds the life of the session.
func Start(ctx context.Context, conn query.Attacher, p *Program, args map[string]*string) (_ *Session, err error) {
	names, err := p.scope()
	if err != nil {
		return nil, err
	}
	s := &Session{body: p.routine.Body}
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
	s.m = &machine{scope: names, srv: srv, suspend: s.suspended}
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
	s.m.enter(s.body)
	s.stop()
	return s, nil
}

// prepare gives the parameters and the variables their first values.
func (m *machine) prepare(ctx context.Context, args map[string]*string) error {
	given, plain := &block{}, &block{}
	var initial []*variable
	for _, v := range m.vars {
		value, ok := args[v.arg]
		switch {
		case v.role == RoleIn && ok:
			if value != nil {
				v.value = *value
			}
			given.assigns = append(given.assigns, v)
		case v.deflt != "":
			initial = append(initial, v)
		case v.role == RoleIn:
			return fmt.Errorf("нет значения параметра %s", v.name)
		case v.domain:
			plain.assigns = append(plain.assigns, v)
		}
	}
	if len(given.assigns) > 0 {
		if err := m.evaluate(ctx, given); err != nil {
			return err
		}
	}
	for _, v := range plain.assigns {
		if err := m.domainDefault(ctx, v); err != nil {
			return err
		}
	}
	for _, v := range initial {
		b := m.block(v.sql+" = "+v.deflt+"\n;", nil)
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
	for _, v := range s.m.vars {
		v.changed = false
	}
	s.advance(ctx, cmd)
	s.stop()
	return s.state, nil
}

// advance runs statements until one of the reasons to stop.
func (s *Session) advance(ctx context.Context, cmd Command) {
	agreed := cmd.Lasting
	for {
		if s.m.refusal(s.m.cur) != "" || lasting(s.m.cur) != "" && !agreed {
			return // stop tells about it
		}
		agreed = false
		if err := s.m.step(ctx); err != nil {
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
		line := position(s.m.src, s.m.cur.Range().Start).Line
		if cmd.Mode != Continue || slices.Contains(cmd.Breakpoints, line) {
			return
		}
	}
}

// failed takes an error of a statement. One that was only canceled may run
// again, if the server has answered.
func (s *Session) failed(err error) {
	if fb.Canceled(err) && !fb.ConnLost(err) && s.alive() {
		s.state.Interrupted = true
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
	if s.m.cur != nil {
		st.At = place(s.m.src, s.m.head(s.m.cur))
	}
	if st.Status == Paused {
		if s.m.cur == nil { // an empty procedure
			st.Status = Finished
		} else if st.Refusal = s.m.refusal(s.m.cur); st.Refusal == "" {
			st.Lasting = lasting(s.m.cur)
		}
	}
	for _, l := range s.m.stack {
		st.Late = st.Late || l.rows != nil && l.rows.late
	}
	st.Vars = make([]Variable, 0, len(s.m.vars))
	for _, v := range s.m.vars {
		st.Vars = append(st.Vars, Variable{
			Name: v.name, Role: v.role, Type: v.typ, Value: query.Cell(v.value, v.dbType), Changed: v.changed,
		})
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
	s.m.finish()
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
