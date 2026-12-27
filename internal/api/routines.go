package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

const compileTimeout = 2 * time.Minute

// ErrReadOnlyProfile is returned for changes on a read-only connection.
var ErrReadOnlyProfile = errors.New("the connection is read-only")

// OpenRoutine returns the editable source of a procedure, function,
// package, view or trigger from the metadata cache.
func (a *App) OpenRoutine(connID, kind, name string) (_ *meta.Routine, err error) {
	sp := a.op("routine.open", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.withBodies(connID, kind, name)
	if err != nil {
		return nil, err
	}
	return s.Routine(meta.Kind(kind), name)
}

// NewRoutine returns the template of a new object of a kind.
func (a *App) NewRoutine(kind string) (*meta.Routine, error) {
	return meta.Template(meta.Kind(kind))
}

// RoutineCheck tells whether an object changed on the server since it was
// opened. Server is its current source (nil when it was dropped).
type RoutineCheck struct {
	Changed bool          `json:"changed"`
	Server  *meta.Routine `json:"server"`
}

// CheckRoutine compares the server version of an object with the stamp it
// was opened with. On a change the metadata cache is reloaded.
func (a *App) CheckRoutine(connID, kind, name, stamp string) (_ RoutineCheck, err error) {
	sp := a.op("routine.check", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	if name == "" {
		return RoutineCheck{}, nil // a new object
	}
	sess, err := a.session(connID)
	if err != nil {
		return RoutineCheck{}, err
	}
	var now string
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) (err error) {
		now, err = meta.Stamp(ctx, tx, meta.Kind(kind), name)
		return err
	})
	if err != nil {
		return RoutineCheck{}, fmt.Errorf("read the server version: %w", err)
	}
	if now == stamp {
		return RoutineCheck{}, nil
	}

	a.reloadMeta(sess)
	out := RoutineCheck{Changed: true}
	if now != "" {
		out.Server, err = a.OpenRoutine(connID, kind, name)
		if err != nil {
			return RoutineCheck{}, err
		}
	}
	return out, nil
}

// CompileResult is the outcome of CompileRoutine. On an error Part tells
// which source part it is in and Error.Offset is a UTF-16 offset in that
// part (-1 when it is in a trigger header or has no position). On success
// Routine is the new source.
type CompileResult struct {
	Error   *SQLError     `json:"error"`
	Part    int           `json:"part"`
	Routine *meta.Routine `json:"routine"`
	History HistoryResult `json:"history"`
}

// CompileRoutine runs the statements of a routine in a transaction of its
// own and commits it when all of them succeed. The version goes to the
// history in the same transaction; createHistory allows to create its
// table first, as HistoryPlan showed. The metadata cache is reloaded then.
func (a *App) CompileRoutine(connID string, r meta.Routine, createHistory bool) (_ CompileResult, err error) {
	sp := a.op("routine.compile", connID, "kind", r.Kind)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return CompileResult{}, err
	}
	if sess.conn.ReadOnly() {
		return CompileResult{}, ErrReadOnlyProfile
	}
	if r.ReadOnly {
		return CompileResult{}, fmt.Errorf("%w: %s %s", meta.ErrNotEditable, r.Kind, r.Name)
	}
	stmts, heads, name, err := compileStatements(&r)
	if err != nil {
		return CompileResult{}, err
	}

	ctx, cancel := context.WithTimeout(a.ctx, compileTimeout)
	defer cancel()
	att, err := sess.conn.Attach(ctx)
	if err != nil {
		return CompileResult{}, err
	}
	defer func() { _ = att.Close() }()

	all := stmts
	if r.Kind == meta.KindTrigger {
		all = append(slices.Clone(stmts), dropSecurity(sess.keptSecurity(ctx, name), name, stmts[0])...)
	}
	v := newVersionWriter(sess, r.Kind, name, stmts)
	v.prepare(ctx, att, createHistory)
	if part, err := runCompile(ctx, att, ddlChecker{conn: sess.conn, limit: ddlCheckLimit}, all, v.write); err != nil {
		part = min(part, len(stmts)-1) // what follows the source belongs to its last part
		if v.created || commitUnknown(err) {
			a.reloadMeta(sess)
		}
		return CompileResult{Error: partError(err, stmts[part], heads[part], isUTF8(sess.conn.Charset())), Part: part}, nil
	}
	saved := a.versionResult(sess, v)
	sp.Add("history", saved.Saved)

	a.reloadMeta(sess)
	fresh, err := a.OpenRoutine(connID, string(r.Kind), name)
	if err != nil {
		return CompileResult{}, fmt.Errorf("изменения сохранены в базе, но перечитать %s не удалось: %w", name, err)
	}
	return CompileResult{Routine: fresh, History: saved}, nil
}

// JoinTrigger makes one statement of a trigger edited in the form.
func (a *App) JoinTrigger(form meta.TriggerForm, body string) (string, error) {
	head, err := meta.TriggerHeader(form)
	return head + body, err
}

// SplitTrigger is the reverse: it reads the form from the statement. A
// header that the form cannot hold is an error.
func (a *App) SplitTrigger(text string) (history.Source, error) {
	return history.Split(text)
}

// runCompile executes the statements in one transaction and calls record
// in it before the commit; part is the index of the failed statement. A
// commit without an answer is looked up by check.
func runCompile(ctx context.Context, att *fb.Attachment, check ddlChecker, stmts []string,
	record func(context.Context, *sql.Tx),
) (part int, err error) {
	tx, err := att.BeginDDL(ctx)
	if err != nil {
		return 0, err
	}
	for i, st := range stmts {
		if _, err := tx.ExecContext(ctx, st); err != nil {
			_ = tx.Rollback()
			return i, err
		}
	}
	commit := check.prepare(ctx, tx, stmts)
	record(ctx, tx)
	if err := commit(); err != nil {
		return len(stmts) - 1, err
	}
	return 0, nil
}

// compileStatements builds the statements of a routine. heads are what
// precedes the editor text in each statement: the header of a trigger
// edited in the form.
func compileStatements(r *meta.Routine) (stmts []string, heads []string, name string, err error) {
	if len(r.Parts) == 0 {
		return nil, nil, "", errors.New("nothing to compile")
	}
	if r.Trigger != nil {
		head, err := meta.TriggerHeader(*r.Trigger)
		if err != nil {
			return nil, nil, "", err
		}
		return []string{head + r.Parts[0].SQL}, []string{head}, r.Trigger.Name, nil
	}
	name, ok := createdName(r.Parts[0].SQL)
	if !ok {
		return nil, nil, "", fmt.Errorf("no %s name in the statement", r.Kind)
	}
	for _, p := range r.Parts {
		stmts = append(stmts, p.SQL)
		heads = append(heads, "")
	}
	return stmts, heads, name, nil
}

// keptSecurity is SQL SECURITY of a trigger as the cache knows it.
func (s *session) keptSecurity(ctx context.Context, trigger string) meta.Security {
	sc := s.meta.Current(ctx)
	if sc == nil {
		return ""
	}
	for _, t := range sc.Triggers {
		if t.Name == trigger {
			return t.Security
		}
	}
	return ""
}

// dropSecurity removes SQL SECURITY from a trigger when its new source has
// none: CREATE OR ALTER TRIGGER would silently keep the old one, unlike that
// of a procedure. ALTER TRIGGER names only what it changes: nothing to do.
func dropSecurity(old meta.Security, name, source string) []string {
	if old == "" {
		return nil
	}
	first := true
	for _, t := range sqlparse.Lex(source) {
		if t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment {
			continue
		}
		if first && !t.Is("CREATE") || t.Is("SECURITY") {
			return nil
		}
		if t.Is("AS") {
			break
		}
		first = false
	}
	return []string{"ALTER TRIGGER " + fbtypes.QuoteIdent(name) + " DROP SQL SECURITY"}
}

// createdName finds the object name of CREATE [OR ALTER] PROCEDURE X,
// RECREATE FUNCTION X, ALTER PACKAGE [BODY] X, CREATE VIEW X and the like.
func createdName(sql string) (string, bool) {
	var toks []sqlparse.Token
	for _, t := range sqlparse.Lex(sql) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			toks = append(toks, t)
		}
	}
	for i, t := range toks {
		if !t.Is("PROCEDURE") && !t.Is("FUNCTION") && !t.Is("PACKAGE") && !t.Is("TRIGGER") && !t.Is("VIEW") {
			continue
		}
		if i+1 < len(toks) && toks[i+1].Is("BODY") {
			i++
		}
		if i+1 < len(toks) {
			return toks[i+1].Name()
		}
	}
	return "", false
}

// partError converts a compile error; the position is moved past head,
// the generated part of the statement.
func partError(err error, stmt, head string, utf8Conn bool) *SQLError {
	e := sqlError(err, stmt, utf8Conn)
	if e.Offset >= 0 {
		e.Offset -= sqlparse.UTF16Offset(head, len(head))
		if e.Offset < 0 {
			e.Offset = -1
		}
	}
	return e
}

// Dependencies tells what uses an object and what it uses.
func (a *App) Dependencies(connID, kind, name string) (out meta.Dependencies, err error) {
	sp := a.op("meta.deps", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return meta.Dependencies{}, err
	}
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) (err error) {
		out, err = s.Dependencies(ctx, tx, meta.Kind(kind), name)
		return err
	})
	return out, err
}
