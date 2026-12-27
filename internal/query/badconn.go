package query

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
)

// cancelGrace is how long a short exchange with the server may go on after a
// cancel. Breaking it off would cost the connection and the transaction.
const cancelGrace = time.Second

// linger returns a context that ends cancelGrace after ctx.
func (d *Doc) linger(ctx context.Context) (context.Context, context.CancelFunc) {
	late, cancel := context.WithCancel(d.ctx)
	stop := context.AfterFunc(ctx, func() { time.AfterFunc(cancelGrace, cancel) })
	return late, func() {
		stop()
		cancel()
	}
}

// failed returns err. A canceled statement leaves the transaction when the
// server has answered; when the connection broke, the transaction is gone and
// the editor state is reset. Callers hold d.mu.
func (d *Doc) failed(err error) error {
	if d.tx == nil { // reset already
		return err
	}
	canceled := fb.Canceled(err)
	if d.ctx.Err() == nil && !fb.ConnLost(err) && (!canceled || d.alive()) {
		if canceled {
			return fmt.Errorf("%w: %w", ErrCanceled, err)
		}
		return err
	}
	d.closeCursors()
	_ = d.tx.Rollback()
	_ = d.att.Close()
	d.release()
	state := d.state
	d.tx, d.att, d.state = nil, nil, TxState{}
	if fb.ConnLost(err) {
		d.reportLost(state, err)
	}
	return fmt.Errorf("%w (%w)", err, ErrRolledBack)
}

// alive asks the server whether the attachment has outlived a cancel: the
// error of the context does not tell.
func (d *Doc) alive() bool {
	ctx, cancel := context.WithTimeout(d.ctx, cancelGrace)
	defer cancel()
	_, err := d.att.Counters(ctx)
	return err == nil || errors.Is(err, fb.ErrNoStats)
}
