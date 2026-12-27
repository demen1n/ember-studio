package importer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
)

// progressEvery is how often, in rows, Run reports progress.
const progressEvery = 500

// loader runs one job over one source.
type loader struct {
	job      Job
	db       Beginner
	batcher  Batcher // nil: rows go one by one
	src      Source
	report   func(Progress)
	sql      string
	batchSQL string // the statement for a batch
	params   []param
	args     []any

	tx      Tx
	stmt    *sql.Stmt
	bt      Batch
	pending []pending
	cleared int64 // rows Clear deleted in the open transaction, -1 before it ran
	tried   int   // rows sent in the open transaction
	loaded  int   // rows loaded in the open transaction
	res     Result
}

// Run loads the rows of a source. Rows are committed every BatchSize rows
// (a dry run keeps one transaction and rolls it back). A failed row stops
// the load, rolling back its batch, unless ContinueOnError. Cancelling ctx
// rolls back the open batch. When db is a Batcher, rows go to the server
// in batches of BatchSize, one exchange each.
func Run(ctx context.Context, db Beginner, job Job, src Source, report func(Progress)) Result {
	started := time.Now()
	l := &loader{job: job, db: db, src: src, report: report}
	l.res.DryRun, l.res.Cleared, l.cleared = job.DryRun, -1, -1
	if job.Clear {
		l.res.Cleared = 0
	}
	if l.job.BatchSize <= 0 {
		l.job.BatchSize = DefaultBatch
	}
	var err error
	if l.sql, l.params, err = statement(job, len(src.Columns()), false); err != nil {
		l.res.Err = err
		return l.res
	}
	if b, ok := db.(Batcher); ok && batchable(l.params) {
		l.batcher = b
		l.batchSQL, _, _ = statement(job, len(src.Columns()), true)
	}
	l.args = make([]any, len(l.params))
	l.res.Err = l.run(ctx)
	if errors.Is(l.res.Err, context.Canceled) && !l.res.Unknown {
		l.res.Canceled, l.res.Err = true, nil
	}
	slices.SortStableFunc(l.res.Errors, func(a, b RowError) int { return a.Line - b.Line })
	l.res.Elapsed = time.Since(started)
	report(l.res.Progress)
	return l.res
}

func (l *loader) run(ctx context.Context) (err error) {
	defer diag.Recover(&err)
	if err := l.begin(ctx); err != nil {
		return err
	}
	defer l.rollback()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		row, err := l.src.Next()
		if isEOF(err) {
			break
		}
		var bad *BadRow
		if err != nil && !errors.As(err, &bad) {
			return err
		}
		l.res.Read++
		if bad != nil {
			err = l.fail(row, l.src.Line(), bad)
		} else {
			err = l.row(ctx, row)
		}
		if err != nil {
			return err
		}
		if l.res.Read%progressEvery == 0 {
			l.report(l.res.Progress)
		}
		if err := l.next(ctx); err != nil {
			return err
		}
	}
	if err := l.flush(ctx); err != nil {
		return err
	}
	if l.job.DryRun {
		return nil // the deferred rollback
	}
	return l.commit(ctx, false)
}

// next ends a full batch: runs its rows and, but for a dry run, commits.
func (l *loader) next(ctx context.Context) error {
	if len(l.pending) >= l.job.BatchSize {
		if err := l.flush(ctx); err != nil {
			return err
		}
	}
	if l.job.DryRun || l.tried < l.job.BatchSize {
		return nil
	}
	return l.commit(ctx, true)
}

// row loads or queues one row; a row error is returned only when it
// stops the load.
func (l *loader) row(ctx context.Context, row []string) error {
	if err := l.bind(row); err != nil {
		return l.fail(row, l.src.Line(), err)
	}
	if l.bt != nil {
		return l.queue(row)
	}
	l.tried++
	if _, err := l.stmt.ExecContext(ctx, l.args...); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return l.fail(row, l.src.Line(), err)
	}
	l.res.Loaded++
	l.loaded++
	return nil
}

// fail records a row that was not loaded; the error stops the load
// unless ContinueOnError.
func (l *loader) fail(row []string, line int, err error) error {
	l.res.Failed++
	if len(l.res.Errors) < maxErrors {
		l.res.Errors = append(l.res.Errors, RowError{Line: line, Values: append([]string(nil), row...), Error: err.Error()})
	}
	if l.job.ContinueOnError {
		return nil
	}
	return fmt.Errorf("line %d: %w", line, err)
}

func (l *loader) bind(row []string) error {
	for i, p := range l.params {
		if p.column < 0 {
			l.args[i] = p.value
			continue
		}
		s := ""
		if p.column < len(row) {
			s = row[p.column]
		}
		v, err := convert(p, s, l.job)
		if err != nil {
			return fmt.Errorf("%s: %w", p.name, err)
		}
		l.args[i] = v
	}
	return nil
}

// begin starts a transaction and prepares the statement in it: a batch
// when the server takes one, else a statement for one row at a time.
func (l *loader) begin(ctx context.Context) error {
	tx, err := l.db.BeginTx(ctx)
	if err != nil {
		return err
	}
	l.tx, l.tried, l.loaded = tx, 0, 0
	if err := l.clear(ctx); err != nil {
		_ = tx.Rollback()
		l.tx = nil
		return err
	}
	if l.batcher != nil {
		if l.bt, err = l.batcher.PrepareBatch(ctx, l.batchSQL, l.job.ContinueOnError); err == nil {
			return nil
		}
		l.batcher = nil // rows one by one from now on
	}
	if l.stmt, err = tx.PrepareContext(ctx, l.sql); err != nil {
		_ = tx.Rollback()
		l.tx = nil
		return fmt.Errorf("prepare %s: %w", l.sql, err)
	}
	return nil
}

// clear deletes the rows of the table in the first transaction.
func (l *loader) clear(ctx context.Context) error {
	if !l.job.Clear || l.cleared >= 0 {
		return nil
	}
	stmt, err := l.tx.PrepareContext(ctx, clearSQL(l.job.Table))
	if err != nil {
		return fmt.Errorf("clear the table: %w", err)
	}
	defer stmt.Close() //nolint:errcheck // nothing to read
	r, err := stmt.ExecContext(ctx)
	if err != nil {
		return fmt.Errorf("clear the table: %w", err)
	}
	if l.cleared, err = r.RowsAffected(); err != nil {
		l.cleared = 0
	}
	if l.job.DryRun {
		l.res.Cleared = l.cleared
	}
	return nil
}

// release closes the prepared statement or batch.
func (l *loader) release() {
	if l.bt != nil {
		_ = l.bt.Close()
		l.bt = nil
	}
	if l.stmt != nil {
		_ = l.stmt.Close()
		l.stmt = nil
	}
}

// commit ends the transaction and, with next, starts another.
func (l *loader) commit(ctx context.Context, next bool) error {
	if err := l.flush(ctx); err != nil {
		return err
	}
	l.release()
	err := l.tx.Commit()
	l.tx = nil
	if commitUnknown(err) {
		l.res.Unknown, l.res.UnknownRows = true, l.loaded
		return err
	}
	if err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	l.res.Committed += l.loaded
	if l.cleared > 0 && l.res.Cleared == 0 {
		l.res.Cleared = l.cleared
	}
	if !next {
		return nil
	}
	return l.begin(ctx)
}

// commitUnknown reports a connection lost during a COMMIT, as fb.Commit does.
func commitUnknown(err error) bool {
	var u interface{ CommitUnknown() bool }
	return errors.As(err, &u) && u.CommitUnknown()
}

func (l *loader) rollback() {
	if l.tx == nil {
		return
	}
	l.release()
	_ = l.tx.Rollback()
	l.tx = nil
}
