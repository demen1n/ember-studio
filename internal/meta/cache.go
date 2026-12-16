package meta

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
)

// loadTimeout bounds one schema load, whoever waits for it.
const loadTimeout = 10 * time.Minute

// Cache keeps the schema of one connection. Editors and autocomplete read
// it without going to the server; it is reloaded on demand and after DDL.
type Cache struct {
	conn *fb.Conn
	log  *slog.Logger
	read func(context.Context) (*Schema, error) // c.load; tests replace it

	mu      sync.Mutex
	schema  *Schema
	pending *pendingLoad // the load in progress, if any
}

// pendingLoad is a load that callers wait for; done closes when it ends.
type pendingLoad struct {
	done    chan struct{}
	schema  *Schema
	err     error
	waiters atomic.Int32 // callers that waited, for the log
}

// NewCache returns an empty cache for conn; loads are logged to log.
func NewCache(conn *fb.Conn, log *slog.Logger) *Cache {
	c := &Cache{conn: conn, log: log}
	c.read = c.load
	return c
}

// Schema returns the cached schema. Before the first load ends, it waits
// for that load instead of starting another.
func (c *Cache) Schema(ctx context.Context) (*Schema, error) {
	c.mu.Lock()
	s, p := c.schema, c.pending
	if s == nil && p == nil {
		p = c.start(ctx)
	}
	c.mu.Unlock()
	if s != nil {
		return s, nil
	}
	return p.wait(ctx)
}

// Reload reads the schema from the server and replaces the cached one. It
// starts a new load even when one is in progress: that one may predate the
// change the caller wants to see.
func (c *Cache) Reload(ctx context.Context) (*Schema, error) {
	c.mu.Lock()
	p := c.start(ctx)
	c.mu.Unlock()
	return p.wait(ctx)
}

// start begins a load; c.mu must be held. The load does not stop when the
// caller gives up: others may wait for it.
func (c *Cache) start(ctx context.Context) *pendingLoad {
	p := &pendingLoad{done: make(chan struct{})}
	c.pending = p

	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		start := time.Now()
		p.schema, p.err = c.safeRead(ctx)
		c.logLoad(p, time.Since(start))

		c.mu.Lock()
		if c.pending == p {
			c.pending = nil
			if p.err == nil {
				c.schema = p.schema
			}
		}
		c.mu.Unlock()
		close(p.done)
	}()
	return p
}

// safeRead turns a panic of the load into its error: the callers wait for
// it, and nobody else would recover it here.
func (c *Cache) safeRead(ctx context.Context) (s *Schema, err error) {
	defer diag.Recover(&err)
	return c.read(ctx)
}

// WithBodies returns the cached schema with the bodies of one object read
// from the server; see Schema.WithBodies.
func (c *Cache) WithBodies(ctx context.Context, kind Kind, name string) (*Schema, error) {
	s, err := c.Schema(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := c.conn.BeginReadOnly(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	return s.WithBodies(ctx, tx, kind, name)
}

// load reads the schema without bodies: they are read per object.
func (c *Cache) load(ctx context.Context) (*Schema, error) {
	tx, err := c.conn.BeginReadOnly(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	return LoadOutline(ctx, tx, c.conn.Info().Version, c.log)
}

// logLoad reports a finished load: Info, as loads are rare and the first
// thing to look at when the application is slow.
func (c *Cache) logLoad(p *pendingLoad, took time.Duration) {
	if c.log == nil {
		return
	}
	if p.err != nil {
		// The error goes to the callers, who log it without addresses.
		c.log.Warn("meta.load failed", "took", took, "waiters", p.waiters.Load())
		return
	}
	s := p.schema
	c.log.Info("meta.load", "took", took, "waiters", p.waiters.Load(), "tables", len(s.Tables),
		"views", len(s.Views), "procedures", len(s.Procedures), "functions", len(s.Functions),
		"packages", len(s.Packages), "triggers", len(s.Triggers), "indices", len(s.Indices))
}

func (p *pendingLoad) wait(ctx context.Context) (*Schema, error) {
	p.waiters.Add(1)
	select {
	case <-p.done:
		return p.schema, p.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Full reads the whole schema with the bodies of every object, past the
// cache: for comparing databases. It is not kept.
func (c *Cache) Full(ctx context.Context) (*Schema, error) {
	tx, err := c.conn.BeginReadOnly(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	return loadSchema(ctx, tx, c.conn.Info().Version, true, c.log)
}
