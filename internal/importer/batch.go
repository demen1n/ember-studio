package importer

import (
	"context"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Batch is a prepared statement that runs queued rows in one exchange.
type Batch interface {
	Add(args []any) error
	// Exec runs the queued rows; failed rows are numbered from 0.
	Exec(ctx context.Context) ([]BatchFailure, error)
	Close() error
}

// BatchFailure is a failed row of a batch.
type BatchFailure struct {
	Row int
	Err error
}

// Batcher prepares batches in the open transaction. A Beginner that is
// also a Batcher gets rows in batches when the server can take them.
type Batcher interface {
	PrepareBatch(ctx context.Context, sql string, continueOnError bool) (Batch, error)
}

// pending is a queued row of a batch.
type pending struct {
	line   int
	values []string
}

// batchable says whether the parameters can go in a batch: the server
// takes no BLOB parameters there.
func batchable(params []param) bool {
	for _, p := range params {
		if p.field.Code == fbtypes.CodeBlob {
			return false
		}
	}
	return true
}

// queue adds a bound row to the batch.
func (l *loader) queue(row []string) error {
	if err := l.bt.Add(l.args); err != nil {
		return l.fail(row, l.src.Line(), err)
	}
	l.pending = append(l.pending, pending{line: l.src.Line(), values: append([]string(nil), row...)})
	l.tried++
	return nil
}

// flush runs the queued rows. Without ContinueOnError the server stops at
// the first failed row and so does the load.
func (l *loader) flush(ctx context.Context) error {
	if l.bt == nil || len(l.pending) == 0 {
		return nil
	}
	fails, err := l.bt.Exec(ctx)
	if err != nil {
		return err
	}
	ok := len(l.pending) - len(fails)
	if len(fails) > 0 && !l.job.ContinueOnError {
		ok = fails[0].Row
	}
	l.res.Loaded += ok
	l.loaded += ok
	rows := l.pending
	l.pending = l.pending[:0]
	for _, f := range fails {
		if f.Row < 0 || f.Row >= len(rows) {
			continue
		}
		if err := l.fail(rows[f.Row].values, rows[f.Row].line, f.Err); err != nil {
			return err
		}
	}
	l.report(l.res.Progress)
	return nil
}
