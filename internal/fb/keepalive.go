package fb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"time"
)

// Bounds of a ping. An idle connection that is slow to answer is cheap to
// replace.
const (
	attachPing = 5 * time.Second
	idlePing   = 30 * time.Second
	// pingLimit of Conn.Ping lets a connection of the pool be silent and then
	// a new one be made.
	pingLimit = idlePing + connectLimit
)

// liveTries covers the idle connections of the pool (database/sql keeps
// two), all lost, and a new one.
const liveTries = 3

// live takes a connection from the pool that has just answered.
func (c *Conn) live(ctx context.Context) (*sql.Conn, error) {
	var err error
	for range liveTries {
		var conn *sql.Conn
		if conn, err = c.db.Conn(ctx); err != nil {
			return nil, err
		}
		if err = ping(ctx, conn, attachPing); err == nil {
			return conn, nil
		}
		_ = conn.Close()
		if ctx.Err() != nil {
			break
		}
	}
	return nil, err
}

func ping(ctx context.Context, conn *sql.Conn, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return conn.PingContext(ctx)
}

// PingIdle asks the server something small over each idle connection of the
// pool, so that neither the server nor the network takes it for abandoned.
// Lost connections leave the pool; the error is that of the last one.
func (c *Conn) PingIdle(ctx context.Context) error {
	var conns []*sql.Conn
	defer func() {
		for _, conn := range conns {
			_ = conn.Close()
		}
	}()
	// All are taken first: a connection given back would come again.
	for range c.db.Stats().Idle {
		conn, err := c.db.Conn(ctx)
		if err != nil {
			return err
		}
		conns = append(conns, conn)
	}
	var lost error
	for _, conn := range conns {
		if err := ping(ctx, conn, idlePing); err != nil {
			lost = err
		}
	}
	return lost
}

// Ping checks that the server answers, connecting again if need be.
func (c *Conn) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, pingLimit)
	defer cancel()
	return c.db.PingContext(ctx)
}

// Ping does for the attachment what Conn.PingIdle does for idle ones; an
// open transaction and its cursors stay. An error means that they are lost.
func (a *Attachment) Ping(ctx context.Context) error {
	return a.raw(func(dc any) error {
		p, ok := dc.(driver.Pinger)
		if !ok {
			return errors.New("the driver cannot ping")
		}
		return p.Ping(ctx)
	})
}
