package api

import (
	"errors"
	"maps"
	"slices"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/stepper"
)

// DebugProgram is a procedure as the debugger shows it.
type DebugProgram struct {
	Source string `json:"source"`
	// Lines are where a breakpoint may stand, Outputs the columns of SUSPEND.
	Lines   []int    `json:"lines"`
	Outputs []string `json:"outputs"`
	// Params are those to ask for. One with a default that is not a plain
	// value, such as CURRENT_DATE, is left to the server.
	Params []ParamHint `json:"params"`
}

var (
	errNoDebug        = errors.New("отладка не запущена")
	errDebugNotEnded  = errors.New("сервер не прервал оператор вовремя. Повторите позже или отключитесь от базы, тогда соединение будет разорвано")
	errDebugNotSaved  = errors.New("транзакция отладчика не зафиксирована")
	errDebugReadsOnly = errors.New("подключение только для чтения")
)

// DebugOpen reads a procedure for the debugger; nothing runs yet.
func (a *App) DebugOpen(connID, name string) (_ DebugProgram, err error) {
	sp := a.op("debug.open", connID)
	defer func() { sp.End(err, errAttrs) }()
	out, _, err := a.debugProgram(connID, name)
	return out, err
}

func (a *App) debugProgram(connID, name string) (DebugProgram, *stepper.Program, error) {
	s, err := a.withBodies(connID, string(meta.KindProcedure), name)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	r, err := s.Routine(meta.KindProcedure, name)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	src := r.Parts[0].SQL
	p, err := stepper.Load(src)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	out := DebugProgram{Source: src, Lines: p.Lines(), Outputs: p.Outputs(), Params: []ParamHint{}}
	proc, _ := s.Procedure(name)
	for _, in := range proc.Inputs {
		v, has := literal(in)
		if in.Default != "" && !has {
			continue
		}
		out.Params = append(out.Params, ParamHint{
			Param: in.Name, Name: in.Name, Type: paramType(s, in), Default: in.Default, HasValue: has, Value: v,
		})
	}
	return out, p, nil
}

// DebugStarted is a session that waits before the first statement.
type DebugStarted struct {
	Program DebugProgram  `json:"program"`
	State   stepper.State `json:"state"`
}

// DebugStart begins to debug a procedure in the tab docID, in a transaction
// of its own. The session of the tab before it is rolled back. params are the
// values by name, nil for NULL.
func (a *App) DebugStart(connID, docID, name string, params map[string]*string) (_ DebugStarted, err error) {
	sp := a.op("debug.start", connID, "params", len(params))
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return DebugStarted{}, err
	}
	if err := sess.endDebug(docID); err != nil {
		return DebugStarted{}, err
	}
	if err := checkParams(sess.conn.Charset(), params); err != nil {
		return DebugStarted{}, err
	}
	out, p, err := a.debugProgram(connID, name)
	if err != nil {
		return DebugStarted{}, err
	}
	d, err := stepper.Start(sess.ctx, sess.conn, p, params)
	if err != nil {
		return DebugStarted{}, userErr(err)
	}
	sess.mu.Lock()
	sess.debugs[docID] = d
	sess.mu.Unlock()
	return DebugStarted{Program: out, State: d.State()}, nil
}

// DebugRun goes on until the next stop.
func (a *App) DebugRun(connID, docID string, cmd stepper.Command) (out stepper.State, err error) {
	sp := a.op("debug.run", connID, "mode", cmd.Mode)
	defer func() {
		sp.Add("status", out.Status, "suspended", out.Suspended)
		sp.End(err, errAttrs)
	}()
	d, err := a.debugSession(connID, docID)
	if err != nil {
		return stepper.State{}, err
	}
	return d.Run(cmd)
}

// DebugCancel interrupts what DebugRun runs.
func (a *App) DebugCancel(connID, docID string) error {
	d, err := a.debugSession(connID, docID)
	if err != nil {
		return err
	}
	d.Cancel()
	return nil
}

// DebugEnd ends the session of a tab: with a commit, which a procedure that
// has not finished does not get, or with a rollback.
func (a *App) DebugEnd(connID, docID string, commit bool) (err error) {
	sp := a.op("debug.end", connID, "commit", commit)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if errors.Is(err, ErrUnknownConnection) {
		return nil // already disconnected, everything rolled back
	}
	if err != nil {
		return err
	}
	if !commit {
		return sess.endDebug(docID)
	}
	if sess.conn.ReadOnly() {
		return errDebugReadsOnly
	}
	d, err := a.debugSession(connID, docID)
	if err != nil {
		return err
	}
	if err := d.Commit(); err != nil {
		if fb.ConnLost(err) && !commitUnknown(err) {
			return errors.Join(errDebugNotSaved, userErr(err))
		}
		return err
	}
	sess.forgetDebug(docID)
	return nil
}

func (a *App) debugSession(connID, docID string) (*stepper.Session, error) {
	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	d, ok := sess.debugs[docID]
	if !ok {
		return nil, errNoDebug
	}
	return d, nil
}

// endDebug rolls back the session of a tab, if there is one.
func (s *session) endDebug(docID string) error {
	s.mu.Lock()
	d, ok := s.debugs[docID]
	s.mu.Unlock()
	if !ok {
		return nil
	}
	err := d.Abort(stopWait)
	if errors.Is(err, stepper.ErrBusy) {
		return errDebugNotEnded // it stays: the user must see what still runs
	}
	s.forgetDebug(docID)
	return err
}

func (s *session) forgetDebug(docID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.debugs, docID)
}

func (s *session) openDebugs() []*stepper.Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Collect(maps.Values(s.debugs))
}
