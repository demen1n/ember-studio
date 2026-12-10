package fb

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"

	"github.com/nakagami/firebirdsql"
)

// ErrNoBatch is returned where the server cannot run batches: before
// Firebird 4, or for statements with BLOB parameters.
var ErrNoBatch = errors.New("batches need Firebird 4 or later")

// detailedErrors is how many failed rows of a batch come with their error
// text; the server sends only the numbers of the others.
const detailedErrors = 256

// ErrRowFailed is the error of a failed batch row beyond detailedErrors.
var ErrRowFailed = errors.New("the row failed; the server reported no details")

// BatchError is a failed row of a batch, numbered from 0.
type BatchError struct {
	Row int
	Err error
}

// Batch sends the rows of one prepared statement in one exchange: Add
// queues them, Exec runs them in the current transaction.
type Batch struct {
	a *Attachment
	b *firebirdsql.PreparedBatch
}

type batcher interface {
	PrepareBatch(ctx context.Context, sql string, opts firebirdsql.BatchOptions) (*firebirdsql.PreparedBatch, error)
}

// PrepareBatch prepares a parameterized INSERT, UPDATE or DELETE for a
// batch in the open transaction of the attachment. With continueOnError a
// failed row does not stop the rows after it.
func (a *Attachment) PrepareBatch(ctx context.Context, query string, continueOnError bool) (*Batch, error) {
	if a.major < 4 {
		return nil, ErrNoBatch
	}
	var pb *firebirdsql.PreparedBatch
	err := a.conn.Raw(func(dc any) error {
		p, ok := dc.(batcher)
		if !ok {
			return ErrNoBatch
		}
		var err error
		pb, err = p.PrepareBatch(ctx, query, firebirdsql.BatchOptions{ContinueOnError: continueOnError, DetailedErrors: detailedErrors})
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("prepare batch: %w", err)
	}
	return &Batch{a: a, b: pb}, nil
}

// Add queues a row.
func (b *Batch) Add(args []any) error {
	vals := make([]driver.Value, len(args))
	for i, v := range args {
		vals[i] = v
	}
	return b.a.conn.Raw(func(any) error { return b.b.Add(vals...) })
}

// Exec runs the queued rows. Failed rows are returned apart from the
// error that stops the batch as a whole.
func (b *Batch) Exec(ctx context.Context) ([]BatchError, error) {
	var res []BatchError
	err := b.a.conn.Raw(func(any) error {
		_, err := b.b.Exec(ctx)
		var be *firebirdsql.BatchExecutionError
		if !errors.As(err, &be) {
			return err
		}
		for _, e := range be.Errors {
			if errors.Is(e.Err, firebirdsql.ErrBatchRowFailed) {
				e.Err = ErrRowFailed
			}
			res = append(res, BatchError{Row: e.Row, Err: e.Err})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("run batch: %w", err)
	}
	return res, nil
}

// Close releases the batch and its statement.
func (b *Batch) Close() error {
	return b.a.conn.Raw(func(any) error { return b.b.Close() })
}
