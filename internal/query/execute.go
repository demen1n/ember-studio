package query

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Result is the outcome of one statement.
type Result struct {
	Columns  []Column `json:"columns"` // empty, not nil, without a result set
	Rows     [][]any  `json:"rows"`
	More     bool     `json:"more"`     // the cursor has more rows
	Affected int64    `json:"affected"` // -1 when not reported
	Elapsed  int64    `json:"elapsedMs"`
	// Stats is the work of the statement on the server, with the first page
	// of a result set; nil when the server did not report it.
	Stats *fb.Stats `json:"stats"`
	// Analysis is the same work in detail; nil for COMMIT and ROLLBACK.
	Analysis *Analysis `json:"analysis"`
	// Verb is the first keyword; COMMIT and ROLLBACK end the transaction.
	Verb string  `json:"verb"`
	Tx   TxState `json:"tx"`
	// CommittedDDL is set when COMMIT committed DDL.
	CommittedDDL bool `json:"committedDdl"`
}

// Execute runs one statement of a tab in the editor transaction, starting
// it if needed. A result set stays open for Fetch until the next statement
// of the same tab or the end of the transaction; the first page of up to
// page rows comes with the result. params holds values by name ("1", "2"...
// for ?); a nil value is NULL.
func (d *Doc) Execute(tab, stmt string, params map[string]*string, page int) (Result, error) {
	class := sqlparse.Classify(stmt)
	if class.Action == sqlparse.Rejected {
		return Result{}, fmt.Errorf("%s: %w", class.Verb, ErrRejected)
	}

	prep := sqlparse.Prepare(stmt)
	args, err := bind(prep, params)
	if err != nil {
		return Result{}, err
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	d.closeCursor(tab)

	started := time.Now()
	var w *work
	res := Result{Verb: class.Verb, Affected: -1, Columns: []Column{}, Rows: [][]any{}}
	switch class.Action {
	case sqlparse.Commit, sqlparse.Rollback:
		res.CommittedDDL, err = d.end(class.Action == sqlparse.Commit)
	default:
		w = &work{}
		err = d.run(&res, w, tab, class, prep.SQL, args, page)
	}
	res.Elapsed = time.Since(started).Milliseconds()
	if w != nil {
		res.Stats = w.stats
		res.Analysis = d.analysis(w)
	}
	res.Tx = d.state
	return res, err
}

func bind(prep sqlparse.Prepared, params map[string]*string) ([]any, error) {
	args := make([]any, len(prep.Args))
	for i, p := range prep.Args {
		name := prep.Params[p]
		v, ok := params[name]
		if !ok {
			return nil, fmt.Errorf("%s: %w", name, ErrMissingParam)
		}
		if v != nil {
			args[i] = *v
		}
	}
	return args, nil
}

// run executes a statement in the transaction and counts its work in w.
// Callers hold d.mu.
func (d *Doc) run(res *Result, w *work, tab string, class sqlparse.Class, query string, args []any, page int) error {
	if err := d.begin(); err != nil {
		return err
	}
	if class.Verb != "SELECT" && class.Verb != "WITH" {
		d.state.Dirty = true
	}
	d.state.DDL = d.state.DDL || class.DDL

	ctx, cancel := context.WithCancel(d.ctx)
	statsCtx, statsCancel := context.WithCancel(d.ctx) // apart: ctx may end with the step
	defer statsCancel()
	defer d.running(func() {
		cancel()
		statsCancel()
	})()

	return d.measure(statsCtx, w, func() error {
		started := time.Now()
		if class.Action != sqlparse.Query {
			defer cancel()
			r, err := d.tx.ExecContext(ctx, query, args...)
			w.exec = time.Since(started)
			if err != nil {
				return d.failed(err)
			}
			if n, err := r.RowsAffected(); err == nil {
				res.Affected = n
			}
			return nil
		}

		rows, err := d.tx.QueryContext(ctx, query, args...)
		w.exec = time.Since(started)
		if err != nil {
			cancel()
			return d.failed(err)
		}
		return d.open(res, w, tab, rows, cancel, page, !repeatable(class))
	})
}

// open keeps rows as the tab cursor and reads the first page. keep is for
// statements that must not run again, see cursor.
func (d *Doc) open(res *Result, w *work, tab string, rows *sql.Rows, cancel context.CancelFunc, page int, keep bool) error {
	cur, err := newCursor(rows, cancel)
	if err != nil {
		_ = rows.Close()
		cancel()
		return d.failed(err)
	}
	res.Columns = cur.cols
	if len(cur.cols) == 0 { // EXECUTE BLOCK or PROCEDURE without outputs
		cur.close()
		return nil
	}

	cur.work, cur.keep = w, keep
	d.curs[tab] = cur
	started := time.Now()
	res.Rows, err = cur.fetch(page)
	w.fetch = time.Since(started)
	res.More = !cur.done
	if err != nil {
		d.closeCursor(tab)
		return d.failed(err)
	}
	return nil
}

// failed returns err; when the connection broke (a cancelled statement) the
// transaction is gone and the editor state is reset. Callers hold d.mu.
func (d *Doc) failed(err error) error {
	if d.tx == nil { // reset already
		return err
	}
	if d.ctx.Err() == nil && !isBadConn(err) {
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
	return fmt.Errorf("%w (transaction rolled back)", err)
}
