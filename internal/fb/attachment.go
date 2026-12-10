package fb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNoPlan is returned when the driver cannot report plans.
var ErrNoPlan = errors.New("the driver does not report plans")

// Attachment is one dedicated server connection, for an editor tab: its
// transaction and plan requests go over the same attachment.
type Attachment struct {
	conn     *sql.Conn
	readOnly bool
	major    int // server major version
}

// Attach takes a dedicated connection from the pool. Close returns it.
func (c *Conn) Attach(ctx context.Context) (*Attachment, error) {
	conn, err := c.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("attach to %s: %w", c.target, err)
	}
	return &Attachment{conn: conn, readOnly: c.readOnly, major: c.info.Version.Major}, nil
}

// BeginTx starts a READ COMMITTED transaction, read-only for read-only
// connections. The caller must commit or roll it back.
func (a *Attachment) BeginTx(ctx context.Context) (*sql.Tx, error) {
	tx, err := a.conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: a.readOnly})
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	return tx, nil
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
	err := a.conn.Raw(func(dc any) error {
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
