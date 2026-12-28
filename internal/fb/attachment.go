package fb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNoPlan is returned when the driver cannot report plans.
var ErrNoPlan = errors.New("the driver does not report plans")

// Attachment is one dedicated server connection, for an editor tab: its
// transaction and plan requests go over the same attachment.
type Attachment struct {
	conn     *sql.Conn
	readOnly bool
	tx       TxMode
	ddlLock  time.Duration
	major    int // server major version
}

// Attach takes a dedicated connection from the pool, a live one: a
// connection lost while it was idle is replaced. Close returns it.
func (c *Conn) Attach(ctx context.Context) (*Attachment, error) {
	conn, err := c.live(ctx)
	if err != nil {
		return nil, fmt.Errorf("attach to %s: %w", c.target, err)
	}
	return &Attachment{
		conn: conn, readOnly: c.readOnly, tx: c.tx, ddlLock: c.ddlLock, major: c.info.Version.Major,
	}, nil
}

// Major is the major version of the server.
func (a *Attachment) Major() int { return a.major }

// BeginTx starts a data transaction in the mode of the connection,
// read-only for read-only connections. The caller must commit or roll it
// back.
func (a *Attachment) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return a.begin(ctx, a.tx)
}

// BeginDDL starts a transaction for metadata changes: READ COMMITTED,
// waiting for locks at most the DDL lock timeout of the connection.
func (a *Attachment) BeginDDL(ctx context.Context) (*sql.Tx, error) {
	return a.begin(ctx, TxMode{Isolation: ReadCommitted, LockTimeout: a.ddlLock})
}

func (a *Attachment) begin(ctx context.Context, m TxMode) (*sql.Tx, error) {
	tx, err := a.conn.BeginTx(withMode(ctx, m, a.readOnly), nil)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	return tx, nil
}

// raw runs f on the driver connection. The error of f does not go through
// sql.Conn.Raw: on driver.ErrBadConn that closes the sql.Conn, which waits
// for the open transaction to end, while the owner of the transaction waits
// for raw. A broken connection leaves the pool anyway: the driver reports it
// as not valid.
func (a *Attachment) raw(f func(dc any) error) error {
	var ferr error
	if err := a.conn.Raw(func(dc any) error {
		ferr = f(dc)
		return nil
	}); err != nil {
		return err
	}
	return ferr
}

type planner interface {
	Plan(ctx context.Context, query string, detailed bool) (string, error)
}

// Plan prepares query in the current transaction of the attachment and
// returns its plan without executing it: the classic PLAN text, or with
// detailed the explained tree (Firebird 3+). Statements without a plan
// give "".
func (a *Attachment) Plan(ctx context.Context, query string, detailed bool) (string, error) {
	var plan string
	err := a.raw(func(dc any) error {
		p, ok := dc.(planner)
		if !ok {
			return ErrNoPlan
		}
		var err error
		plan, err = p.Plan(ctx, query, detailed)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("plan: %w", err)
	}
	return plan, nil
}

// Close returns the connection to the pool.
func (a *Attachment) Close() error {
	if err := a.conn.Close(); err != nil {
		return fmt.Errorf("release attachment: %w", err)
	}
	return nil
}
