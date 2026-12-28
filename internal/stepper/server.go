package stepper

import (
	"context"
	"database/sql"
	"fmt"
)

// txServer runs blocks in a transaction. A loop runs the same ones again and
// again, so they stay prepared until it ends.
type txServer struct {
	ctx   context.Context // of the transaction
	tx    *sql.Tx
	stmts map[string]*sql.Stmt
}

func (s *txServer) query(ctx context.Context, text string, args []any) (rows, error) {
	// The rows may outlive the call that opened them, so ctx only stops them.
	own, cancel := context.WithCancel(s.ctx)
	defer context.AfterFunc(ctx, cancel)()
	st := s.stmts[text]
	if st == nil {
		var err error
		if st, err = s.tx.PrepareContext(own, text); err != nil {
			cancel()
			return nil, fmt.Errorf("prepare: %w", err)
		}
		s.stmts[text] = st
	}
	rs, err := st.QueryContext(own, args...) //nolint:rowserrcheck // txRows.next checks it
	if err != nil {
		cancel()
		return nil, fmt.Errorf("execute: %w", err)
	}
	types, err := rs.ColumnTypes()
	if err != nil {
		_ = rs.Close() //nolint:sqlclosecheck // otherwise txRows closes it
		cancel()
		return nil, fmt.Errorf("read columns: %w", err)
	}
	out := &txRows{rs: rs, cancel: cancel}
	for _, t := range types {
		out.names = append(out.names, t.DatabaseTypeName())
	}
	return out, nil
}

// check has the server compile a statement and runs nothing.
func (s *txServer) check(ctx context.Context, text string) error {
	st, err := s.tx.PrepareContext(ctx, text)
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	defer st.Close() //nolint:errcheck // nothing was run
	return nil
}

type txRows struct {
	rs     *sql.Rows
	cancel context.CancelFunc
	names  []string
}

func (r *txRows) types() []string { return r.names }

func (r *txRows) next(ctx context.Context) ([]any, error) {
	defer context.AfterFunc(ctx, r.cancel)()
	if !r.rs.Next() {
		if err := r.rs.Err(); err != nil {
			return nil, fmt.Errorf("fetch: %w", err)
		}
		return nil, nil
	}
	row, ptrs := make([]any, len(r.names)), make([]any, len(r.names))
	for i := range row {
		ptrs[i] = &row[i]
	}
	if err := r.rs.Scan(ptrs...); err != nil {
		return nil, fmt.Errorf("fetch: %w", err)
	}
	return row, nil
}

func (r *txRows) close() {
	_ = r.rs.Close()
	r.cancel()
}
