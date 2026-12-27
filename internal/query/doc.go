// Package query runs editor statements: one transaction per SQL editor,
// shared by its query tabs; each tab reads its result page by page from a
// cursor of its own.
package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Errors.
var (
	ErrRejected     = errors.New("not supported in the SQL editor")
	ErrMissingParam = errors.New("missing parameter value")
	ErrNoCursor     = errors.New("no open result")
	ErrNoBlob       = errors.New("no such blob")
	ErrStopped      = errors.New("stopped")
	// ErrCanceled: the statement was stopped, the transaction goes on.
	ErrCanceled = errors.New("statement canceled")
	// ErrRolledBack: the transaction has ended with its connection.
	ErrRolledBack = errors.New("transaction rolled back")
	// ErrBlobNotHeld: the result had too many large BLOBs to hold them all.
	ErrBlobNotHeld = errors.New("the blob is not in memory")
	// ErrTooLarge: rows that must be kept do not fit the memory limit.
	ErrTooLarge = errors.New("the result is too large")
	ErrBusy     = errors.New("the server has not stopped the statement")
	ErrBroken   = errors.New("a failed save could not be undone: the transaction can only be rolled back")
)

// abortPoll is how often Abort looks whether the call has ended.
const abortPoll = 20 * time.Millisecond

// Attacher gives an editor its own server connection.
type Attacher interface {
	Attach(ctx context.Context) (*fb.Attachment, error)
}

// TxState is the state of the editor transaction.
type TxState struct {
	Active  bool      `json:"active"`
	Dirty   bool      `json:"dirty"` // something changed, or it is not known
	DDL     bool      `json:"ddl"`
	Started time.Time `json:"started"`
	// Broken: it holds a part of work that failed and must not be committed.
	Broken bool `json:"broken"`
}

// Doc is the execution state of one SQL editor: its transaction and the
// last result of each query tab, by tab key. Methods are safe for
// concurrent use and run one at a time; Cancel interrupts a running
// Execute or Fetch.
type Doc struct {
	conn Attacher
	ctx  context.Context

	mu  sync.Mutex
	att *fb.Attachment // held while the transaction is open
	tx  *sql.Tx
	// release ends the context of tx, after tx itself.
	release context.CancelFunc
	state   TxState
	curs    map[string]*cursor // by tab key
	names   map[int]tableName  // tables by ID, as the transaction sees them

	runMu  sync.Mutex
	cancel context.CancelFunc // of the running call
	used   time.Time          // end of the last call

	onLost    func(Lost)
	onChanged func()
}

// NewDoc creates the state of an editor. ctx bounds its lifetime.
func NewDoc(ctx context.Context, conn Attacher) *Doc {
	return &Doc{conn: conn, ctx: ctx, curs: map[string]*cursor{}, onLost: func(Lost) {}, onChanged: func() {}}
}

// OnLost sets what to call when the transaction ends with its connection;
// to be set before the first use. f must not call the Doc.
func (d *Doc) OnLost(f func(Lost)) { d.onLost = f }

// OnChanged sets what to call when a query turns out to have changed data,
// such as a procedure that inserts while its rows are read. The rules are
// those of OnLost.
func (d *Doc) OnChanged(f func()) { d.onChanged = f }

// changed marks the transaction as changed by a query. Callers hold d.mu.
func (d *Doc) changed() {
	if d.tx == nil || d.state.Dirty {
		return
	}
	d.state.Dirty = true
	d.onChanged()
}

// State returns the transaction state.
func (d *Doc) State() TxState {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.state
}

// Cancel interrupts the running statement, if any.
func (d *Doc) Cancel() {
	d.runMu.Lock()
	defer d.runMu.Unlock()
	if d.cancel != nil {
		d.cancel()
	}
}

// running registers cancel for Cancel and returns the unregister func.
func (d *Doc) running(cancel context.CancelFunc) func() {
	d.runMu.Lock()
	d.cancel = cancel
	d.runMu.Unlock()
	return func() {
		d.runMu.Lock()
		d.cancel, d.used = nil, time.Now()
		d.runMu.Unlock()
	}
}

// begin starts the transaction if there is none. Callers hold d.mu.
func (d *Doc) begin() error {
	if d.tx != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(d.ctx) // lives as long as the transaction
	defer d.running(cancel)()

	att, err := d.conn.Attach(ctx)
	if err != nil {
		cancel()
		return err
	}
	tx, err := att.BeginTx(ctx)
	if err != nil {
		_ = att.Close()
		cancel()
		return err
	}
	d.att, d.tx, d.release, d.names = att, tx, cancel, map[int]tableName{}
	d.state = TxState{Active: true, Started: time.Now()}
	return nil
}

// Commit commits the transaction and reports whether it ran DDL, also with
// a *fb.CommitUnknownError: the DDL may be in the database then.
func (d *Doc) Commit() (ddl bool, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.end(true)
}

// Rollback rolls the transaction back.
func (d *Doc) Rollback() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.end(false)
	return err
}

// Break forbids to commit the transaction: a part of a change that failed
// could not be undone.
func (d *Doc) Break() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.state.Broken = d.tx != nil
}

// Close rolls back and releases the editor state.
func (d *Doc) Close() error {
	return d.Rollback()
}

// Abort interrupts the running call, if any, and rolls back. The server may
// not answer, or not end the statement on a cancel: after wait Abort gives up
// with ErrBusy and the transaction stays.
func (d *Doc) Abort(wait time.Duration) error {
	for deadline := time.Now().Add(wait); !d.mu.TryLock(); {
		if time.Now().After(deadline) {
			return ErrBusy
		}
		d.Cancel() // again: the call may have several steps
		time.Sleep(abortPoll)
	}
	defer d.mu.Unlock()
	_, err := d.end(false)
	return err
}

// end finishes the transaction; the results of all tabs are closed.
// Callers hold d.mu.
func (d *Doc) end(commit bool) (ddl bool, err error) {
	if commit && d.state.Broken {
		return false, ErrBroken
	}
	d.closeCursors()
	if d.tx == nil {
		return false, nil
	}
	tx, att, state := d.tx, d.att, d.state
	d.tx, d.att, d.state = nil, nil, TxState{}
	defer d.release()
	defer att.Close() //nolint:errcheck // returning a connection to the pool

	if !commit {
		err = tx.Rollback()
		if fb.ConnLost(err) { // the server has rolled it back
			return false, nil
		}
	} else if err = commitTx(tx, state.Dirty); fb.ConnLost(err) {
		d.reportLost(state, err)
	}
	if _, unknown := errors.AsType[*fb.CommitUnknownError](err); unknown {
		return state.DDL, err
	}
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		return false, fmt.Errorf("end transaction: %w", err)
	}
	return commit && state.DDL, nil
}

// commitTx commits; without changes there is nothing to be unsure about.
func commitTx(tx *sql.Tx, dirty bool) error {
	if dirty {
		return fb.Commit(tx)
	}
	return tx.Commit()
}

// closeCursor closes the result of a tab. Callers hold d.mu.
func (d *Doc) closeCursor(tab string) {
	if c := d.curs[tab]; c != nil {
		c.close()
		delete(d.curs, tab)
	}
}

// closeCursors closes the results of all tabs. Callers hold d.mu.
func (d *Doc) closeCursors() {
	for tab := range d.curs {
		d.closeCursor(tab)
	}
}

// CloseTab closes the result of a closed query tab; the transaction stays.
func (d *Doc) CloseTab(tab string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closeCursor(tab)
}

// Fetch reads up to n more rows of the last result of a tab.
func (d *Doc) Fetch(tab string, n int) (rows [][]any, more bool, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cur := d.curs[tab]
	if cur == nil {
		return nil, false, ErrNoCursor
	}
	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()
	defer d.running(func() {
		cur.cancel()
		cancel()
	})()
	err = d.measure(ctx, cur.work, func() error {
		started := time.Now()
		rows, err = cur.fetch(n)
		cur.work.fetch += time.Since(started)
		return err
	})
	if err != nil {
		d.closeCursor(tab)
		return rows, false, d.failed(err)
	}
	return rows, !cur.done, nil
}

// Blob returns the full value of a BlobRef cell of the last result of a
// tab: a string for text, []byte for binary.
func (d *Doc) Blob(tab string, row, col int) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cur := d.curs[tab]
	if cur == nil {
		return nil, ErrNoCursor
	}
	v, ok := cur.blobs[cell{row, col}]
	if !ok {
		return nil, ErrNoBlob
	}
	if v == nil {
		return nil, ErrBlobNotHeld
	}
	return v, nil
}

// Plan returns the plan of a statement without executing it, prepared in
// the editor transaction (started if needed, so read-only profiles stay
// read-only).
func (d *Doc) Plan(stmt string, detailed bool) (string, error) {
	prep := sqlparse.Prepare(stmt)

	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.begin(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()
	defer d.running(cancel)()

	pctx, done := d.linger(ctx)
	defer done()
	plan, err := d.att.Plan(pctx, prep.SQL, detailed)
	if err != nil {
		return "", d.failed(err)
	}
	return plan, nil
}
