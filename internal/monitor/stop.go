package monitor

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrOwn is returned for an attempt to disconnect this program.
var ErrOwn = errors.New("this is a connection of the program itself")

// Execer runs a statement in a transaction.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Disconnect closes an attachment: the server rolls back its transactions.
// Deleting from the monitoring tables is the way Firebird offers for it.
func Disconnect(ctx context.Context, tx Execer, id int64) error {
	return stop(ctx, tx, `delete from mon$attachments where mon$attachment_id = ?`, id)
}

// Cancel stops the execution of a statement; its attachment and
// transaction stay.
func Cancel(ctx context.Context, tx Execer, id int64) error {
	return stop(ctx, tx, `delete from mon$statements where mon$statement_id = ? and mon$state <> 0`, id)
}

func stop(ctx context.Context, tx Execer, query string, id int64) error {
	res, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return ErrGone
	}
	return nil
}
