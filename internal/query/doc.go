// Package query runs editor statements: one transaction per editor tab,
// results read page by page from an open cursor.
package query

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Errors.
var (
	ErrRejected     = errors.New("not supported in the SQL editor")
	ErrMissingParam = errors.New("missing parameter value")
	ErrNoCursor     = errors.New("no open result")
	ErrNoBlob       = errors.New("no such blob")
)

// Beginner starts editor transactions.
type Beginner interface {
	BeginTx(ctx context.Context) (*sql.Tx, error)
}

// TxState is the state of the editor transaction.
type TxState struct {
	Active  bool      `json:"active"`
	Dirty   bool      `json:"dirty"` // DML or DDL ran
	DDL     bool      `json:"ddl"`
	Started time.Time `json:"started"`
}

// Doc is the execution state of one editor tab: its transaction and the
// last result. Methods are safe for concurrent use; Cancel interrupts a
// running Execute or Fetch.
type Doc struct {
	conn Beginner
	ctx  context.Context

	mu    sync.Mutex
	tx    *sql.Tx
	state TxState
	cur   *cursor

	runMu  sync.Mutex
	cancel context.CancelFunc // of the running call
}

// NewDoc creates the state of an editor tab. ctx bounds its lifetime.
func NewDoc(ctx context.Context, conn Beginner) *Doc {
	return &Doc{conn: conn, ctx: ctx}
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

// begin starts the transaction if there is none. Callers hold d.mu.
func (d *Doc) begin() error {
	if d.tx != nil {
		return nil
	}
	tx, err := d.conn.BeginTx(d.ctx)
	if err != nil {
		return err
	}
	d.tx = tx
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

// Close rolls back and releases the tab state.
func (d *Doc) Close() error {
	return d.Rollback()
}

// end finishes the transaction. Callers hold d.mu.
func (d *Doc) end(commit bool) (ddl bool, err error) {
	d.closeCursor()
	if d.tx == nil {
		return false, nil
	}
	tx, state := d.tx, d.state
	d.tx, d.state = nil, TxState{}

	if commit {
		err = tx.Commit()
	} else {
		err = tx.Rollback()
	}
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		return false, fmt.Errorf("end transaction: %w", err)
	}
	return commit && state.DDL, nil
}

func (d *Doc) closeCursor() {
	if d.cur != nil {
		d.cur.close()
		d.cur = nil
	}
}

// Fetch reads up to n more rows of the last result.
func (d *Doc) Fetch(n int) (rows [][]any, more bool, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cur == nil {
		return nil, false, ErrNoCursor
	}
	defer d.running(d.cur.cancel)()
	rows, err = d.cur.fetch(n)
	if err != nil {
		d.closeCursor()
		return rows, false, d.failed(err)
	}
	return rows, !d.cur.done, nil
}

// Blob returns the full value of a BlobRef cell of the last result: a
// string for text, []byte for binary.
func (d *Doc) Blob(row, col int) (any, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cur == nil {
		return nil, ErrNoCursor
	}
	v, ok := d.cur.blobs[cell{row, col}]
	if !ok {
		return nil, ErrNoBlob
	}
	return v, nil
}
