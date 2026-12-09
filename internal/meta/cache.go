package meta

import (
	"context"
	"sync"

	"github.com/demen1n/fbstudio/internal/fb"
)

// Cache keeps the schema of one connection. Editors and autocomplete read
// it without going to the server; it is reloaded on demand and after DDL.
type Cache struct {
	conn *fb.Conn

	mu     sync.Mutex
	schema *Schema
}

// NewCache returns an empty cache for conn.
func NewCache(conn *fb.Conn) *Cache {
	return &Cache{conn: conn}
}

// Schema returns the cached schema, loading it on first use.
func (c *Cache) Schema(ctx context.Context) (*Schema, error) {
	c.mu.Lock()
	s := c.schema
	c.mu.Unlock()
	if s != nil {
		return s, nil
	}
	return c.Reload(ctx)
}

// Reload reads the schema from the server and replaces the cached one.
func (c *Cache) Reload(ctx context.Context) (*Schema, error) {
	tx, err := c.conn.BeginReadOnly(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	s, err := Load(ctx, tx, c.conn.Info().Version)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.schema = s
	c.mu.Unlock()
	return s, nil
}
