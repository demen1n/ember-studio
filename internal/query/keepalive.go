package query

import (
	"context"
	"errors"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
)

// Lost describes a transaction that ended because its connection was lost.
type Lost struct {
	Dirty bool          // it had changes
	Idle  time.Duration // since the last call of the editor
	// Unknown is set when it was lost during a COMMIT: the changes may be in
	// the database.
	Unknown bool
	Err     error
}

// pingLimit is long: giving up on a slow server loses the transaction. A
// dead network fails sooner by itself.
const pingLimit = 2 * time.Minute

// KeepAlive asks the server something small over the connection of an open
// transaction, so that it is not taken for abandoned. Without a transaction,
// or while a statement runs, it does nothing.
func (d *Doc) KeepAlive(ctx context.Context) {
	if !d.mu.TryLock() {
		return
	}
	defer d.mu.Unlock()
	if d.tx == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, pingLimit)
	defer cancel()
	if err := d.att.Ping(ctx); err != nil {
		_ = d.failed(err)
	}
}

// reportLost tells about a lost transaction, except when somebody stopped
// the call or closes the editor. Callers hold d.mu.
func (d *Doc) reportLost(state TxState, err error) {
	if d.ctx.Err() != nil || errors.Is(err, context.Canceled) {
		return
	}
	d.runMu.Lock()
	used := d.used
	d.runMu.Unlock()
	_, unknown := errors.AsType[*fb.CommitUnknownError](err)
	d.onLost(Lost{Dirty: state.Dirty, Idle: time.Since(used), Unknown: unknown, Err: err})
}

// EndIdle rolls back a transaction without changes that no call has used
// for at least the given time, and tells whether it did.
func (d *Doc) EndIdle(after time.Duration) bool {
	if !d.mu.TryLock() {
		return false
	}
	defer d.mu.Unlock()
	d.runMu.Lock()
	idle := time.Since(d.used)
	d.runMu.Unlock()
	if d.tx == nil || d.state.Dirty || d.state.DDL || idle < after {
		return false
	}
	_, err := d.end(false)
	return err == nil
}
