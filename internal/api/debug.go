package api

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
	"github.com/demen1n/ember-studio/internal/stepper"
)

// DebugTarget is what to debug: a procedure or a function, of a package if
// Package is not empty, or the text of an EXECUTE BLOCK.
type DebugTarget struct {
	Kind    string `json:"kind"`
	Package string `json:"package"`
	Name    string `json:"name"`
	Block   string `json:"block"`
}

// DebugProgram is a program as the debugger shows it.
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
	errDebugOnlyBlock = errors.New("из редактора SQL отлаживается только EXECUTE BLOCK. Процедуру или функцию можно отладить из дерева объектов")
	errDebugNoBody    = errors.New("в базе нет текста тела пакета")
	errDebugReadsOnly = errors.New("подключение только для чтения")
)

// PlanDebug picks the EXECUTE BLOCK to debug as PlanRun does. When the parser
// cannot read it, Start is the place of the error.
func (a *App) PlanDebug(text string, cursor, selStart, selEnd int) RunPlan {
	plan := a.PlanRun(text, cursor, selStart, selEnd)
	if plan.Error != "" {
		return plan
	}
	if c := sqlparse.Classify(plan.SQL); c.Verb != "EXECUTE" || !c.PSQL {
		return RunPlan{Error: errDebugOnlyBlock.Error()}
	}
	_, err := stepper.Load(plan.SQL)
	if pe, ok := errors.AsType[*psql.Error](err); ok {
		at := sqlparse.ByteOffset(text, plan.Start) + pe.Offset
		plan.Start = sqlparse.UTF16Offset(text, at)
		plan.Error = fmt.Sprintf("Строка %d: %s", strings.Count(text[:at], "\n")+1, pe.Msg)
		return plan
	}
	if err != nil {
		plan.Error = err.Error()
	}
	return plan
}

// DebugOpen reads a program for the debugger; nothing runs yet.
func (a *App) DebugOpen(connID string, target DebugTarget) (_ DebugProgram, err error) {
	sp := a.op("debug.open", connID)
	defer func() { sp.End(err, errAttrs) }()
	out, _, err := a.debugProgram(connID, target)
	return out, err
}

func (a *App) debugProgram(connID string, target DebugTarget) (DebugProgram, *stepper.Program, error) {
	if target.Block != "" {
		return a.debugBlock(connID, target.Block)
	}
	p, inputs, err := a.debugRoutine(connID, target)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	out := newDebugProgram(p)
	for _, in := range inputs {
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

// debugRoutine loads a stored routine; inputs are its parameters.
func (a *App) debugRoutine(connID string, target DebugTarget) (_ *stepper.Program, inputs []*meta.Param, err error) {
	kind, owner := meta.Kind(target.Kind), target.Name
	if target.Package != "" {
		kind, owner = meta.KindPackage, target.Package
	}
	s, err := a.withBodies(connID, string(kind), owner)
	if err != nil {
		return nil, nil, err
	}
	r, err := s.Routine(kind, owner)
	if err != nil {
		return nil, nil, err
	}
	inputs = routineInputs(s, target)
	if target.Package == "" {
		p, err := stepper.Load(r.Parts[0].SQL)
		return p, inputs, err
	}
	if len(r.Parts) < 2 {
		return nil, nil, errDebugNoBody
	}
	psqlKind := psql.Procedure
	if target.Kind == string(meta.KindFunction) {
		psqlKind = psql.Function
	}
	p, err := stepper.LoadMember(r.Parts[0].SQL, r.Parts[1].SQL, psqlKind, target.Name)
	return p, inputs, err
}

func routineInputs(s *meta.Schema, target DebugTarget) []*meta.Param {
	procedures, functions := s.Procedures, s.Functions
	if target.Package != "" {
		pk, ok := s.Package(target.Package)
		if !ok {
			return nil
		}
		procedures, functions = pk.Procedures, pk.Functions
	}
	if target.Kind == string(meta.KindFunction) {
		for _, f := range functions {
			if f.Name == target.Name {
				return f.Inputs
			}
		}
		return nil
	}
	for _, p := range procedures {
		if p.Name == target.Name {
			return p.Inputs
		}
	}
	return nil
}

func (a *App) debugBlock(connID, src string) (DebugProgram, *stepper.Program, error) {
	sess, err := a.session(connID)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	if err := fb.CheckText(sess.conn.Charset(), src); err != nil {
		return DebugProgram{}, nil, err
	}
	p, err := stepper.Load(src)
	if err != nil {
		return DebugProgram{}, nil, err
	}
	if !p.IsBlock() {
		return DebugProgram{}, nil, errDebugOnlyBlock
	}
	out := newDebugProgram(p)
	seen := map[string]bool{} // a :name may stand for several parameters
	for _, in := range p.Params() {
		if !seen[in.Arg] {
			seen[in.Arg] = true
			out.Params = append(out.Params, ParamHint{Param: in.Arg, Name: in.Name, Type: in.Type})
		}
	}
	return out, p, nil
}

func newDebugProgram(p *stepper.Program) DebugProgram {
	return DebugProgram{Source: p.Text(), Lines: p.Lines(), Outputs: p.Outputs(), Params: []ParamHint{}}
}

// DebugStarted is a session that waits before the first statement.
type DebugStarted struct {
	Program DebugProgram  `json:"program"`
	State   stepper.State `json:"state"`
}

// DebugStart begins to debug a program in the tab docID, in a transaction
// of its own. The session of the tab before it is rolled back. params are the
// values by ParamHint.Param, nil for NULL.
func (a *App) DebugStart(connID, docID string, target DebugTarget, params map[string]*string) (_ DebugStarted, err error) {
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
	out, p, err := a.debugProgram(connID, target)
	if err != nil {
		return DebugStarted{}, err
	}
	d, err := stepper.Start(sess.ctx, sess.conn, p, debugLibrary{a, connID}, params)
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

// DebugSource is the source of a routine the debugger has gone into.
type DebugSource struct {
	Source string `json:"source"`
	Lines  []int  `json:"lines"` // where a breakpoint may stand
}

// DebugUnit returns the source that a frame of the session names.
func (a *App) DebugUnit(connID, docID, unit string) (DebugSource, error) {
	d, err := a.debugSession(connID, docID)
	if err != nil {
		return DebugSource{}, err
	}
	src, lines, ok := d.Source(unit)
	if !ok {
		return DebugSource{}, errNoDebug
	}
	return DebugSource{Source: src, Lines: lines}, nil
}

// debugLibrary finds what a debugged program calls in the database.
type debugLibrary struct {
	app    *App
	connID string
}

func (l debugLibrary) Routine(kind psql.Kind, name string) (string, error) {
	k := meta.KindProcedure
	if kind == psql.Function {
		k = meta.KindFunction
	}
	parts, err := l.parts(k, name)
	if err != nil || len(parts) == 0 {
		return "", err
	}
	return parts[0].SQL, nil
}

func (l debugLibrary) Package(name string) (header, body string, err error) {
	parts, err := l.parts(meta.KindPackage, name)
	if err != nil || len(parts) < 2 {
		return "", "", err
	}
	return parts[0].SQL, parts[1].SQL, nil
}

func (l debugLibrary) HasRelation(name string) bool {
	s, err := l.app.schema(l.connID, false)
	return err == nil && (s.Has(meta.KindTable, name) || s.Has(meta.KindView, name))
}

// parts are the sources of an object, none if there is no such object.
func (l debugLibrary) parts(kind meta.Kind, name string) ([]meta.SourcePart, error) {
	s, err := l.app.schema(l.connID, false)
	if err != nil || !s.Has(kind, name) {
		return nil, err
	}
	if s, err = l.app.withBodies(l.connID, string(kind), name); err != nil {
		return nil, err
	}
	r, err := s.Routine(kind, name)
	if err != nil {
		return nil, err
	}
	return r.Parts, nil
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

// DebugEnd ends the session of a tab: with a commit, which a program that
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
