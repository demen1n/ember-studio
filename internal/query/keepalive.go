package query

import (
	"context"
	"errors"
	"time"
)

// Lost describes a transaction that ended because its connection was lost.
type Lost struct {
	Dirty bool          // it had changes
	Idle  time.Duration // since the last call of the editor
	Err   error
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
	d.onLost(Lost{Dirty: state.Dirty, Idle: time.Since(used), Err: err})
}
