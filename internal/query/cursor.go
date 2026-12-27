package query

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
)

// Column describes a result column.
type Column struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// cursor is an open result set, read page by page.
type cursor struct {
	rows    *sql.Rows
	cancel  context.CancelFunc
	cols    []Column
	fetched int
	done    bool         // nothing is left for fetch
	blobs   map[cell]any // full values of BlobRef cells, nil for those not held
	held    int          // bytes of blobs
	work    *work        // of the statement and its fetches

	// keep is set for statements that must not run again: an export writes
	// the rows kept here. It may read ahead of fetch.
	keep  bool
	kept  [][]any // driver values
	ended bool    // the server has no more rows
	size  int     // bytes of the values in kept, about
}

// A result must not take all the memory. The full values of its BLOBs are held
// up to maxHeld, one of any size is; without the others the rows still show.
// Rows that are kept for an export cannot be left out: the reading fails.
const (
	maxHeld = 256 << 20
	maxKept = 1 << 30
)

type cell struct{ row, col int }

func newCursor(rows *sql.Rows, cancel context.CancelFunc) (*cursor, error) {
	types, err := rows.ColumnTypes()
	if err != nil {
		return nil, fmt.Errorf("read columns: %w", err)
	}
	cols := make([]Column, len(types))
	for i, t := range types {
		cols[i] = Column{Name: t.Name(), Type: t.DatabaseTypeName()}
	}
	return &cursor{rows: rows, cancel: cancel, cols: cols, blobs: map[cell]any{}}, nil
}

// fetch reads up to n rows.
func (c *cursor) fetch(n int) ([][]any, error) {
	out := make([][]any, 0, min(n, 1000))
	if c.done {
		return out, nil
	}

	vals, ptrs := c.buffer()
	for len(out) < n {
		if c.fetched < len(c.kept) { // read by an export
			out = append(out, c.encodeRow(c.kept[c.fetched]))
			c.fetched++
			continue
		}
		ok, err := c.next(vals, ptrs)
		if err != nil {
			return out, err
		}
		if !ok {
			c.done = true
			break
		}
		out = append(out, c.encodeRow(vals))
		c.fetched++
	}
	return out, nil
}

// buffer returns a row of values and the pointers to scan it.
func (c *cursor) buffer() (vals, ptrs []any) {
	vals = make([]any, len(c.cols))
	ptrs = make([]any, len(c.cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	return vals, ptrs
}

// next reads a row from the server into vals; ok is false after the last.
func (c *cursor) next(vals, ptrs []any) (ok bool, err error) {
	if c.ended {
		return false, nil
	}
	if !c.rows.Next() {
		c.ended = true
		if err := c.rows.Err(); err != nil {
			return false, fmt.Errorf("fetch: %w", err)
		}
		return false, nil
	}
	if err := c.rows.Scan(ptrs...); err != nil {
		return false, fmt.Errorf("fetch: %w", err)
	}
	c.fixPoint(vals)
	if c.keep {
		for _, v := range vals {
			c.size += valueSize + blobSize(v)
		}
		if c.size > maxKept {
			return false, ErrTooLarge
		}
		c.kept = append(c.kept, slices.Clone(vals))
	}
	return true, nil
}

// fixPoint writes NUMERIC and DECIMAL values with all their digits: the driver
// gives small ones with an exponent, 0E-8 for a zero of scale 8.
func (c *cursor) fixPoint(vals []any) {
	for i, v := range vals {
		s, ok := v.(string)
		if !ok {
			continue
		}
		switch c.cols[i].Type {
		case "SHORT", "LONG", "INT64", "INT128":
			vals[i] = fixedPoint(s)
		}
	}
}

// readRest reads all the rows left into kept; fetch still returns them.
func (c *cursor) readRest() error {
	vals, ptrs := c.buffer()
	for {
		if ok, err := c.next(vals, ptrs); err != nil || !ok {
			return err
		}
	}
}

func (c *cursor) encodeRow(vals []any) []any {
	row := make([]any, len(vals))
	for i, v := range vals {
		var keep bool
		row[i], keep = encode(v, c.cols[i].Type)
		if keep {
			c.hold(cell{c.fetched, i}, v)
		}
	}
	return row
}

// hold stores the full value of a BlobRef, if there is room. The values of
// kept rows are in memory anyway.
func (c *cursor) hold(at cell, v any) {
	n := blobSize(v)
	if !c.keep && c.held > 0 && c.held+n > maxHeld {
		c.blobs[at] = nil
		return
	}
	c.held += n
	c.blobs[at] = v
}

const valueSize = 16 // of an interface in a row

func blobSize(v any) int {
	switch v := v.(type) {
	case string:
		return len(v)
	case []byte:
		return len(v)
	}
	return 0
}

func (c *cursor) close() {
	_ = c.rows.Close()
	c.cancel()
}
