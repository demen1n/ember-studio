package importer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// progressEvery is how often, in rows, Run reports progress.
const progressEvery = 500

// loader runs one job over one source.
type loader struct {
	job    Job
	db     Beginner
	src    Source
	report func(Progress)
	sql    string
	params []param
	args   []any

	tx    Tx
	stmt  *sql.Stmt
	batch int // rows loaded in the open transaction
	res   Result
}

// Run loads the rows of a source. Rows are committed every BatchSize rows
// (a dry run keeps one transaction and rolls it back). A failed row stops
// the load, rolling back its batch, unless ContinueOnError. Cancelling ctx
// rolls back the open batch.
func Run(ctx context.Context, db Beginner, job Job, src Source, report func(Progress)) Result {
	started := time.Now()
	l := &loader{job: job, db: db, src: src, report: report}
	l.res.DryRun = job.DryRun
	if l.job.BatchSize <= 0 {
		l.job.BatchSize = DefaultBatch
	}
	var err error
	if l.sql, l.params, err = statement(job, len(src.Columns())); err != nil {
		l.res.Err = err
		return l.res
	}
	l.args = make([]any, len(l.params))
	l.res.Err = l.run(ctx)
	if errors.Is(l.res.Err, context.Canceled) {
		l.res.Canceled, l.res.Err = true, nil
	}
	l.res.Elapsed = time.Since(started)
	report(l.res.Progress)
	return l.res
}

func (l *loader) run(ctx context.Context) error {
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
		if err != nil {
			return err
		}
		l.res.Read++
		if err := l.row(ctx, row); err != nil {
			return err
		}
		if l.res.Read%progressEvery == 0 {
			l.report(l.res.Progress)
		}
		if !l.job.DryRun && l.batch >= l.job.BatchSize {
			if err := l.commit(ctx, true); err != nil {
				return err
			}
		}
	}
	if l.job.DryRun {
		return nil // the deferred rollback
	}
	return l.commit(ctx, false)
}

// row loads one row; a row error is returned only when it stops the load.
func (l *loader) row(ctx context.Context, row []string) error {
	err := l.bind(row)
	if err == nil {
		_, err = l.stmt.ExecContext(ctx, l.args...)
	}
	if err == nil {
		l.res.Loaded++
		l.batch++
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	l.res.Failed++
	if len(l.res.Errors) < maxErrors {
		l.res.Errors = append(l.res.Errors, RowError{Line: l.src.Line(), Values: append([]string(nil), row...), Error: err.Error()})
	}
	if l.job.ContinueOnError {
		return nil
	}
	return fmt.Errorf("line %d: %w", l.src.Line(), err)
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

func (l *loader) begin(ctx context.Context) error {
	tx, err := l.db.BeginTx(ctx)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, l.sql)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare %s: %w", l.sql, err)
	}
	l.tx, l.stmt, l.batch = tx, stmt, 0
	return nil
}

// commit ends the batch and, with next, starts another.
func (l *loader) commit(ctx context.Context, next bool) error {
	_ = l.stmt.Close()
	err := l.tx.Commit()
	l.tx, l.stmt = nil, nil
	if err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	l.res.Committed += l.batch
	if !next {
		return nil
	}
	return l.begin(ctx)
}

func (l *loader) rollback() {
	if l.tx == nil {
		return
	}
	_ = l.stmt.Close()
	_ = l.tx.Rollback()
	l.tx = nil
}
