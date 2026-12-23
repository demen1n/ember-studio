package query

import (
	"context"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// RowWriter receives an exported result. Values are driver values: nil,
// bool, int64, float64, string, []byte or time.Time.
type RowWriter interface {
	Header(cols []Column) error
	Row(vals []any) error
}

// repeatable reports whether a statement may run again to export its
// result; others (EXECUTE BLOCK, EXECUTE PROCEDURE, DML with RETURNING)
// could change the data twice.
func repeatable(c sqlparse.Class) bool {
	return c.Verb == "SELECT" || c.Verb == "WITH"
}

// Export writes all the rows of the last result of a tab, that of stmt, to
// w. A SELECT runs again in the editor transaction and the open result is
// not touched. Other statements do not run again: the open result is read
// to its end, and Fetch still returns the rows it has not returned yet.
func (d *Doc) Export(tab, stmt string, params map[string]*string, w RowWriter) (rows int64, err error) {
	if !repeatable(sqlparse.Classify(stmt)) {
		return d.exportKept(tab, w)
	}
	prep := sqlparse.Prepare(stmt)
	args, err := bind(prep, params)
	if err != nil {
		return 0, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.begin(); err != nil {
		return 0, err
	}

	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()
	defer d.running(cancel)()

	err = d.measure(ctx, &work{}, func() error {
		rows, err = d.export(ctx, cancel, prep.SQL, args, w)
		return err
	})
	return rows, err
}

// exportKept writes the rows of the open result of a tab.
func (d *Doc) exportKept(tab string, w RowWriter) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cur := d.curs[tab]
	if cur == nil || !cur.keep {
		return 0, ErrNoCursor
	}
	ctx, cancel := context.WithCancel(d.ctx)
	defer cancel()
	defer d.running(func() {
		cur.cancel()
		cancel()
	})()

	if !cur.ended {
		err := d.measure(ctx, cur.work, func() error {
			started := time.Now()
			err := cur.readRest()
			cur.work.fetch += time.Since(started)
			return err
		})
		if err != nil {
			d.closeCursor(tab)
			return 0, d.failed(err)
		}
	}

	if err := w.Header(cur.cols); err != nil {
		return 0, err
	}
	for i, row := range cur.kept {
		if err := w.Row(row); err != nil {
			return int64(i), err
		}
	}
	return int64(len(cur.kept)), nil
}

func (d *Doc) export(ctx context.Context, cancel context.CancelFunc, query string, args []any, w RowWriter) (int64, error) {
	r, err := d.tx.QueryContext(ctx, query, args...)
	if err != nil {
		return 0, d.failed(err)
	}
	defer r.Close() //nolint:errcheck // read errors are reported by rows.Err
	cur, err := newCursor(r, cancel)
	if err != nil {
		return 0, d.failed(err)
	}

	if err := w.Header(cur.cols); err != nil {
		return 0, err
	}
	return d.stream(cur, w)
}

func (d *Doc) stream(cur *cursor, w RowWriter) (int64, error) {
	vals := make([]any, len(cur.cols))
	ptrs := make([]any, len(cur.cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	var n int64
	for cur.rows.Next() {
		if err := cur.rows.Scan(ptrs...); err != nil {
			return n, fmt.Errorf("fetch: %w", err)
		}
		if err := w.Row(vals); err != nil {
			return n, err
		}
		n++
	}
	if err := cur.rows.Err(); err != nil {
		return n, d.failed(fmt.Errorf("fetch: %w", err))
	}
	return n, nil
}
