package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
)

// compileProgressEvery limits how often a run tells how far it is.
const compileProgressEvery = 200 * time.Millisecond

// ObjectRef names an object.
type ObjectRef struct {
	Kind meta.Kind `json:"kind"`
	Name string    `json:"name"`
}

// CompileOutcome is how the compilation of an object went. Error is empty
// for a success; Skipped tells that nothing was tried, Error why.
type CompileOutcome struct {
	ObjectRef
	Error   string `json:"error"`
	Skipped bool   `json:"skipped"`
}

// CompileReport has the objects a run got to, all of them unless Stopped:
// it says why the run ended early.
type CompileReport struct {
	Outcomes []CompileOutcome `json:"outcomes"`
	Stopped  string           `json:"stopped"`
}

// CompileProgress is the payload of EventCompileProgress.
type CompileProgress struct {
	RunID string `json:"runId"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

var (
	errSourceChanged  = errors.New("объект изменён на сервере, пока шла работа: повторите")
	errCompileStopped = errors.New("остановлено")
)

// CompiledObjects lists the procedures, functions, packages and triggers
// with the marks of the server.
func (a *App) CompiledObjects(connID string) (out []meta.Compiled, err error) {
	sp := a.op("meta.compiled", connID)
	defer func() { sp.End(err, errAttrs) }()
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) (err error) {
		out, err = meta.CompiledObjects(ctx, tx)
		return err
	})
	return out, err
}

// RecompileScript is what RecompileObjects runs, one statement for an
// object; those that cannot be compiled are left out.
func (a *App) RecompileScript(connID string, objects []ObjectRef) (_ []string, err error) {
	sp := a.op("meta.recompile.script", connID, "objects", len(objects))
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, metaTimeout)
	defer cancel()
	s, err := sess.meta.Full(ctx)
	if err != nil {
		return nil, userErr(err)
	}
	out := []string{}
	for _, o := range objects {
		if text, _, err := s.Recompile(o.Kind, o.Name); err == nil {
			out = append(out, text)
		}
	}
	return out, nil
}

// RecompileObjects compiles objects again from the source in the database,
// each in a transaction of its own. With check the transactions are rolled
// back: it only finds out what does not compile. runID names the run for
// CancelRecompile and in EventCompileProgress.
func (a *App) RecompileObjects(runID, connID string, objects []ObjectRef, check bool) (_ CompileReport, err error) {
	sp := a.op("meta.recompile", connID, "objects", len(objects), "check", check)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return CompileReport{}, err
	}
	if sess.conn.ReadOnly() {
		return CompileReport{}, ErrReadOnlyProfile
	}
	ctx, done := a.startCompare(runID)
	defer done()
	s, err := sess.meta.Full(ctx)
	if err != nil {
		return CompileReport{}, userErr(err)
	}
	att, err := sess.conn.Attach(ctx)
	if err != nil {
		return CompileReport{}, userErr(err)
	}
	defer func() { _ = att.Close() }()

	c := recompiler{sess: sess, att: att, schema: s, check: check}
	rep := CompileReport{Outcomes: []CompileOutcome{}}
	told := time.Now()
	for i, o := range objects {
		if time.Since(told) >= compileProgressEvery {
			told = time.Now()
			a.ui.Emit(EventCompileProgress, CompileProgress{RunID: runID, Done: i, Total: len(objects)})
		}
		out, err := c.compile(ctx, o)
		if err != nil {
			rep.Stopped = err.Error()
			break
		}
		rep.Outcomes = append(rep.Outcomes, out)
	}
	sp.Add("done", len(rep.Outcomes))
	return rep, nil
}

// CancelRecompile stops a run; what it got to stays compiled.
func (a *App) CancelRecompile(runID string) {
	a.cancelRun(runID)
}

// recompiler compiles the objects of a schema one by one.
type recompiler struct {
	sess   *session
	att    *fb.Attachment
	schema *meta.Schema
	check  bool
}

// compile compiles one object. An error means that the run cannot go on.
func (c *recompiler) compile(ctx context.Context, o ObjectRef) (CompileOutcome, error) {
	out := CompileOutcome{ObjectRef: o}
	text, stamp, err := c.schema.Recompile(o.Kind, o.Name)
	if err != nil {
		out.Error, out.Skipped = err.Error(), true
		return out, nil
	}
	err = c.exec(ctx, o, text, stamp)
	switch {
	case err == nil:
		return out, nil
	case ctx.Err() != nil:
		return out, errCompileStopped
	case fb.ConnLost(err):
		return out, fmt.Errorf("%s: %w", o.Name, userErr(err))
	}
	out.Error = sqlError(err, text, isUTF8(c.sess.conn.Charset())).Message
	return out, nil
}

func (c *recompiler) exec(ctx context.Context, o ObjectRef, text, stamp string) error {
	ctx, cancel := context.WithTimeout(ctx, compileTimeout)
	defer cancel()
	tx, err := c.att.BeginDDL(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // nothing after a commit
	now, err := meta.Stamp(ctx, tx, o.Kind, o.Name)
	if err != nil {
		return err
	}
	if now != stamp {
		return errSourceChanged
	}
	if _, err := tx.ExecContext(ctx, text); err != nil || c.check {
		return err
	}
	return ddlChecker{conn: c.sess.conn, limit: ddlCheckLimit}.prepare(ctx, tx, []string{text})()
}
