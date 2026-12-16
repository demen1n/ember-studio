package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/meta"
)

// HistoryPlan is what a compile does besides the compile itself: the
// preview shows it.
type HistoryPlan struct {
	// Create is set when the database has no history table and SQL begins
	// with the statements that create it.
	Create bool   `json:"create"`
	SQL    string `json:"sql"`
}

// Where a version went.
const (
	savedDatabase = "database"
	savedLocal    = "local" // to this computer
	savedNowhere  = "none"
)

// HistoryResult tells where the version of a compiled object went, and why
// not to the database.
type HistoryResult struct {
	Saved  string `json:"saved"`
	Reason string `json:"reason"`
}

var errNoHistoryTable = errors.New("the database has no table " + history.Table)

// HistoryPlan returns how a compile would keep the version of an object.
func (a *App) HistoryPlan(connID string) (_ HistoryPlan, err error) {
	sp := a.op("history.plan", connID)
	defer func() { sp.End(err, errAttrs) }()

	var setup []meta.Statement
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) error {
		setup, err = history.Setup(ctx, tx)
		return err
	})
	if err != nil {
		return HistoryPlan{}, err
	}
	out := HistoryPlan{Create: len(setup) > 0, SQL: history.InsertSQL + ";"}
	if out.Create {
		out.SQL = strings.TrimSpace(meta.Render(setup)) + "\n\n" + out.SQL
	}
	return out, nil
}

// versionWriter keeps the version of one compile. An error does not stop
// the compile: the version goes to this computer then.
type versionWriter struct {
	sess    *session
	kind    meta.Kind
	name    string
	stmts   []string
	created bool  // the table was created
	err     error // why the database does not have the version
}

func newVersionWriter(sess *session, kind meta.Kind, name string, stmts []string) *versionWriter {
	return &versionWriter{sess: sess, kind: kind, name: name, stmts: stmts}
}

// prepare creates the history table if there is none. It commits: the
// server does not insert into a table of an uncommitted transaction.
func (w *versionWriter) prepare(ctx context.Context, att *fb.Attachment, create bool) {
	w.err = w.createTable(ctx, att, create)
}

func (w *versionWriter) createTable(ctx context.Context, att *fb.Attachment, create bool) error {
	tx, err := att.BeginDDL(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }() // does nothing after a commit

	setup, err := history.Setup(ctx, tx)
	if err != nil || len(setup) == 0 {
		return err
	}
	if !create {
		return errNoHistoryTable
	}
	for _, st := range setup {
		if _, err := tx.ExecContext(ctx, st.SQL); err != nil {
			return fmt.Errorf("create the history table: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create the history table: %w", err)
	}
	w.created = true
	return nil
}

// write adds the version in the transaction of the compile.
func (w *versionWriter) write(ctx context.Context, tx *sql.Tx) {
	if w.err == nil {
		w.err = history.Write(ctx, tx, w.kind, w.name, w.stmts, w.sess.conn.Info().Charset, w.sess.conn.Charset())
	}
}

// versionResult is called after the commit: it keeps the version on this
// computer if the database did not take it.
func (a *App) versionResult(sess *session, w *versionWriter) HistoryResult {
	if w.err == nil {
		return HistoryResult{Saved: savedDatabase}
	}
	a.log.Warn("version not written to the database", append([]any{"conn", sess.view.ID}, errAttrs(w.err)...)...)
	out := HistoryResult{Saved: savedLocal, Reason: sqlError(w.err, "", true).Message}

	if err := a.keepLocally(sess, w); err != nil {
		a.log.Warn("version not kept locally", append([]any{"conn", sess.view.ID}, errAttrs(err)...)...)
		out.Saved = savedNowhere
		out.Reason += "; " + err.Error()
	}
	return out
}

func (a *App) keepLocally(sess *session, w *versionWriter) error {
	p, err := a.profiles.Get(sess.view.ProfileID)
	if err != nil {
		return err
	}
	now := time.Now()
	list := make([]config.Version, len(w.stmts))
	for i, st := range w.stmts {
		list[i] = config.Version{Time: now, User: p.User, Kind: string(w.kind), Name: w.name, Part: i, SQL: st}
	}
	return a.versions.Add(sess.view.ProfileID, list...)
}
