package query

import (
	"context"
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ErrNotExportable is returned for statements that cannot be run again
// safely to export their result.
var ErrNotExportable = errors.New("only SELECT results can be exported")

// RowWriter receives an exported result. Values are driver values: nil,
// bool, int64, float64, string, []byte or time.Time.
type RowWriter interface {
	Header(cols []Column) error
	Row(vals []any) error
}

// Export runs a SELECT again in the editor transaction and streams all its rows
// to w. The open result of the tab is not touched.
func (d *Doc) Export(stmt string, params map[string]*string, w RowWriter) (rows int64, err error) {
	class := sqlparse.Classify(stmt)
	if class.Verb != "SELECT" && class.Verb != "WITH" {
		return 0, ErrNotExportable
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
