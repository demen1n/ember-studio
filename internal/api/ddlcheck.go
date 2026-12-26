package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/script"
)

const (
	// ddlCheckLimit bounds the wait for the server to end the transaction
	// of a lost connection, reconnecting included.
	ddlCheckLimit = 30 * time.Second
	ddlCheckEvery = 300 * time.Millisecond
)

// ddlChecker finds out on a new connection whether a COMMIT of DDL that got
// no answer was saved.
type ddlChecker struct {
	conn  *fb.Conn
	limit time.Duration
}

// errNotSaved is the outcome of a COMMIT that did not reach the server.
var errNotSaved = errors.New("связь прервалась во время COMMIT; проверено: изменения не сохранены, команду можно повторить")

// prepare returns the commit of a transaction that ran the DDL statements.
// When its answer is lost, the outcome is looked up: no error means saved,
// errNotSaved that it is not; only what cannot be seen stays unknown.
func (c ddlChecker) prepare(ctx context.Context, tx *sql.Tx, stmts []string) func() error {
	commit := func() error { return fb.Commit(tx) }
	t, ok := script.TargetOf(stmts)
	if !ok {
		return commit
	}
	id, err := c.TxID(ctx, runTx{tx})
	if err != nil {
		return commit // it tells what is wrong
	}
	return func() error {
		err := commit()
		if !commitUnknown(err) {
			return err
		}
		switch c.Outcome(ctx, id, t) {
		case script.OutcomeSaved:
			return nil
		case script.OutcomeNotSaved:
			return errNotSaved
		default:
			return err
		}
	}
}

func (c ddlChecker) TxID(ctx context.Context, tx script.Tx) (int64, error) {
	q, ok := tx.(interface {
		QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	})
	if !ok {
		return 0, errors.New("the transaction runs no queries")
	}
	var id int64
	if err := q.QueryRowContext(ctx, "select current_transaction from rdb$database").Scan(&id); err != nil {
		return 0, fmt.Errorf("read the transaction number: %w", err)
	}
	return id, nil
}

func (c ddlChecker) Outcome(ctx context.Context, txID int64, t script.Target) script.Outcome {
	ctx, cancel := context.WithTimeout(ctx, c.limit)
	defer cancel()
	for {
		out, ended, err := c.look(ctx, txID, t)
		if err == nil && ended {
			return out
		}
		if err != nil && !fb.ConnLost(err) {
			return script.OutcomeUnknown
		}
		select {
		case <-ctx.Done():
			return script.OutcomeUnknown
		case <-time.After(ddlCheckEvery):
		}
	}
}

// look decides once the transaction has ended. The trace is read in a
// transaction of its own, started after that: an earlier one may not see
// what was committed meanwhile.
func (c ddlChecker) look(ctx context.Context, txID int64, t script.Target) (out script.Outcome, ended bool, err error) {
	var active int
	err = c.conn.Read(ctx, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, "select count(*) from mon$transactions where mon$transaction_id = ?", txID).Scan(&active)
	})
	if err != nil || active > 0 {
		return script.OutcomeUnknown, false, err
	}
	var tr meta.Trace
	err = c.conn.Read(ctx, func(tx *sql.Tx) error {
		var err error
		tr, err = meta.TraceOf(ctx, tx, t.Kind, t.Name, txID)
		return err
	})
	if err != nil {
		return script.OutcomeUnknown, false, err
	}
	return t.Decide(tr, txID), true, nil
}
