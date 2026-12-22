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
)

// Attacher gives an editor its own server connection.
type Attacher interface {
	Attach(ctx context.Context) (*fb.Attachment, error)
}

// TxState is the state of the editor transaction.
type TxState struct {
	Active  bool      `json:"active"`
	Dirty   bool      `json:"dirty"` // DML or DDL ran
	DDL     bool      `json:"ddl"`
	Started time.Time `json:"started"`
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
}

// NewDoc creates the state of an editor. ctx bounds its lifetime.
func NewDoc(ctx context.Context, conn Attacher) *Doc {
	return &Doc{conn: conn, ctx: ctx, curs: map[string]*cursor{}}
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
		d.cancel = nil
		d.runMu.Unlock()
	}
}

// beginTries covers the idle connections of the pool (database/sql keeps
// two), all lost while the editor was idle, and a new one.
const beginTries = 3

// begin starts the transaction if there is none. A connection lost while
// idle is replaced: nothing ran on it yet. Callers hold d.mu.
func (d *Doc) begin() error {
	if d.tx != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(d.ctx) // lives as long as the transaction
	defer d.running(cancel)()

	var err error
	for range beginTries {
		if err = d.beginOnce(ctx); err == nil {
			d.release = cancel
			return nil
		}
		if ctx.Err() != nil || !fb.ConnLost(err) {
			break
		}
	}
	cancel()
	return err
}

func (d *Doc) beginOnce(ctx context.Context) error {
	att, err := d.conn.Attach(ctx)
	if err != nil {
		return err
	}
	tx, err := att.BeginTx(ctx)
	if err != nil {
		_ = att.Close()
		return err
	}
	d.att, d.tx, d.names = att, tx, map[int]tableName{}
	d.state = TxState{Active: true, Started: time.Now()}
	return nil
}

// Commit commits the transaction and reports whether it ran DDL.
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

// Close rolls back and releases the editor state.
func (d *Doc) Close() error {
	return d.Rollback()
}

// end finishes the transaction; the results of all tabs are closed.
// Callers hold d.mu.
func (d *Doc) end(commit bool) (ddl bool, err error) {
	d.closeCursors()
	if d.tx == nil {
		return false, nil
	}
	tx, att, state := d.tx, d.att, d.state
	d.tx, d.att, d.state = nil, nil, TxState{}
	defer d.release()
	defer att.Close() //nolint:errcheck // returning a connection to the pool

	if commit {
		err = tx.Commit()
	} else {
		err = tx.Rollback()
		if fb.ConnLost(err) { // the server has rolled it back
			return false, nil
		}
	}
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		return false, fmt.Errorf("end transaction: %w", err)
	}
	return commit && state.DDL, nil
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

	plan, err := d.att.Plan(ctx, prep.SQL, detailed)
	if err != nil {
		return "", d.failed(err)
	}
	return plan, nil
}
