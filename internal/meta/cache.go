package meta

import (
	"context"
	"sync"
	"time"

	"github.com/demen1n/fbstudio/internal/fb"
)

// loadTimeout bounds one schema load, whoever waits for it.
const loadTimeout = 10 * time.Minute

// Cache keeps the schema of one connection. Editors and autocomplete read
// it without going to the server; it is reloaded on demand and after DDL.
type Cache struct {
	conn *fb.Conn
	read func(context.Context) (*Schema, error) // c.load; tests replace it

	mu      sync.Mutex
	schema  *Schema
	pending *pendingLoad // the load in progress, if any
}

// pendingLoad is a load that callers wait for; done closes when it ends.
type pendingLoad struct {
	done   chan struct{}
	schema *Schema
	err    error
}

// NewCache returns an empty cache for conn.
func NewCache(conn *fb.Conn) *Cache {
	c := &Cache{conn: conn}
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
		p.schema, p.err = c.read(ctx)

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

	return LoadOutline(ctx, tx, c.conn.Info().Version)
}

func (p *pendingLoad) wait(ctx context.Context) (*Schema, error) {
	select {
	case <-p.done:
		return p.schema, p.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
