package meta

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net"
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

	life  context.Context // ends with Close; nil in tests: never
	end   context.CancelFunc
	loads sync.WaitGroup

	mu      sync.Mutex
	schema  *Schema
	pending *pendingLoad // the load in progress, if any
	stale   bool         // the last reload did not reach the server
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
	c.life, c.end = context.WithCancel(context.Background())
	c.read = c.load
	return c
}

// closeWait bounds the wait of Close: a load on a dead network may not
// notice that it is stopped. On a background connection (fb.Conn.Background)
// a stopped load gives up its socket within a second, so this is longer.
const closeWait = 2 * time.Second

// Close stops the loads in progress and waits a little until they let go of
// the connection; later ones fail at once. Call it before closing the
// connection.
func (c *Cache) Close() {
	c.mu.Lock()
	c.end()
	c.mu.Unlock()

	stopped := make(chan struct{})
	go func() {
		c.loads.Wait()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(closeWait):
	}
}

// Schema returns the schema as of the last change the cache was told of: it
// waits for a load in progress instead of starting another. When a reload
// fails, the schema before it is still better than none.
func (c *Cache) Schema(ctx context.Context) (*Schema, error) {
	c.mu.Lock()
	s, p := c.schema, c.pending
	if s == nil && p == nil {
		p = c.start(ctx)
	}
	c.mu.Unlock()
	if p == nil {
		return s, nil
	}
	fresh, err := p.wait(ctx)
	if err != nil && s != nil && ctx.Err() == nil {
		return s, nil
	}
	return fresh, err
}

// Current returns the schema at hand without waiting, nil before the first
// load ends; it starts that load if nobody did. It may lack the last change.
func (c *Cache) Current(ctx context.Context) *Schema {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.schema == nil && c.pending == nil {
		c.start(ctx)
	}
	return c.schema
}

// Reload reads the schema from the server and replaces the cached one.
func (c *Cache) Reload(ctx context.Context) (*Schema, error) {
	return c.StartReload(ctx)(ctx)
}

// StartReload begins a reload and returns a function that waits for it.
// From now on Schema waits for it too. It starts a new load even when one is
// in progress: that one may predate the change the caller wants to see.
func (c *Cache) StartReload(ctx context.Context) func(context.Context) (*Schema, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.start(ctx).wait
}

// start begins a load; c.mu must be held. The load does not stop when the
// caller gives up: others may wait for it.
func (c *Cache) start(ctx context.Context) *pendingLoad {
	p := &pendingLoad{done: make(chan struct{})}
	if c.life != nil && c.life.Err() != nil {
		p.err = c.life.Err()
		close(p.done)
		return p
	}
	c.pending = p

	c.loads.Add(1)
	go func() {
		defer c.loads.Done()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		if c.life != nil {
			defer context.AfterFunc(c.life, cancel)()
		}
		start := time.Now()
		p.schema, p.err = c.safeRead(ctx)
		c.logLoad(p, time.Since(start))

		c.mu.Lock()
		if c.pending == p {
			c.pending = nil
			if p.err == nil {
				c.schema = p.schema
			}
			c.stale = c.schema != nil && unreached(p.err)
		}
		c.mu.Unlock()
		close(p.done)
	}()
	return p
}

// Stale tells that the schema may lack a change: its last reload failed
// because the server was out of reach, and no other has begun since.
func (c *Cache) Stale() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stale && c.pending == nil
}

// unreached reports errors that another try may not meet: those of the
// connection, not of the server or of a caller who gave up.
func unreached(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var ne net.Error
	return fb.ConnLost(err) || errors.As(err, &ne)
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
	return c.readSchema(ctx, func(tx *sql.Tx) (*Schema, error) {
		return s.WithBodies(ctx, tx, kind, name)
	})
}

// load reads the schema without bodies: they are read per object.
func (c *Cache) load(ctx context.Context) (*Schema, error) {
	return c.readSchema(ctx, func(tx *sql.Tx) (*Schema, error) {
		return LoadOutline(ctx, tx, c.conn.Info().Version, c.log)
	})
}

// readSchema runs read in a read-only transaction, again if the connection
// is lost.
func (c *Cache) readSchema(ctx context.Context, read func(*sql.Tx) (*Schema, error)) (*Schema, error) {
	var s *Schema
	err := c.conn.Read(ctx, func(tx *sql.Tx) (err error) {
		s, err = read(tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s, nil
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
	return c.readSchema(ctx, func(tx *sql.Tx) (*Schema, error) {
		return loadSchema(ctx, tx, c.conn.Info().Version, true, c.log)
	})
}
