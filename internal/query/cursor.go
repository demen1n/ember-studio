package query

import (
	"context"
	"database/sql"
	"fmt"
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
	done    bool
	blobs   map[cell]any // full values of BlobRef cells
	work    *work        // of the statement and its fetches
}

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

	vals := make([]any, len(c.cols))
	ptrs := make([]any, len(c.cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}

	for len(out) < n {
		if !c.rows.Next() {
			c.done = true
			if err := c.rows.Err(); err != nil {
				return out, fmt.Errorf("fetch: %w", err)
			}
			break
		}
		if err := c.rows.Scan(ptrs...); err != nil {
			return out, fmt.Errorf("fetch: %w", err)
		}
		out = append(out, c.encodeRow(vals))
		c.fetched++
	}
	return out, nil
}

func (c *cursor) encodeRow(vals []any) []any {
	row := make([]any, len(vals))
	for i, v := range vals {
		var keep bool
		row[i], keep = encode(v, c.cols[i].Type)
		if keep {
			c.blobs[cell{c.fetched, i}] = v
		}
	}
	return row
}

func (c *cursor) close() {
	_ = c.rows.Close()
	c.cancel()
}
