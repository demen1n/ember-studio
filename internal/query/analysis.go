package query

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
)

// Analysis is the work of one statement: the time it took and what the
// server read and changed, by table. For a result set it grows with each
// fetched page.
type Analysis struct {
	ExecMs  float64 `json:"execMs"`  // prepare and execute, until the cursor is open
	FetchMs float64 `json:"fetchMs"` // all pages fetched so far
	// Stats is nil when the server did not report its counters; Tables is
	// empty then.
	Stats  *fb.Stats   `json:"stats"`
	Tables []TableWork `json:"tables"` // the most records first
}

// TableWork is what a statement did with the records of a table.
type TableWork struct {
	Name     string `json:"name"`
	System   bool   `json:"system"`
	SeqReads int64  `json:"seqReads"` // records read without an index
	IdxReads int64  `json:"idxReads"` // records read through an index
	Inserts  int64  `json:"inserts"`
	Updates  int64  `json:"updates"`
	Deletes  int64  `json:"deletes"`
	// Record versions removed: not work the statement asked for, so they do
	// not count in total. The garbage collector thread of the server does its
	// part of it unseen.
	Backouts int64 `json:"backouts"` // undone changes
	Purges   int64 `json:"purges"`   // old versions of records
	Expunges int64 `json:"expunges"` // deleted records
}

func (t TableWork) total() int64 {
	return t.SeqReads + t.IdxReads + t.Inserts + t.Updates + t.Deletes
}

// work sums the counters of a statement over its fetches. Other tabs use
// the same attachment in between, so each step is measured by itself.
type work struct {
	exec, fetch time.Duration
	stats       *fb.Stats
	tables      map[int]fb.TableStats // by RDB$RELATION_ID
}

func (w *work) add(s fb.Stats, tables map[int]fb.TableStats) {
	if w.stats == nil {
		w.stats, w.tables = &s, tables
		return
	}
	sum := *w.stats // a copy: the result of the statement has the old one
	sum.Reads += s.Reads
	sum.Writes += s.Writes
	sum.Fetches += s.Fetches
	sum.Marks += s.Marks
	sum.SeqReads += s.SeqReads
	sum.IdxReads += s.IdxReads
	sum.Inserts += s.Inserts
	sum.Updates += s.Updates
	sum.Deletes += s.Deletes
	w.stats = &sum
	for id, t := range tables {
		o := w.tables[id]
		w.tables[id] = fb.TableStats{
			SeqReads: o.SeqReads + t.SeqReads, IdxReads: o.IdxReads + t.IdxReads,
			Inserts: o.Inserts + t.Inserts, Updates: o.Updates + t.Updates, Deletes: o.Deletes + t.Deletes,
			Backouts: o.Backouts + t.Backouts, Purges: o.Purges + t.Purges, Expunges: o.Expunges + t.Expunges,
		}
	}
}

// measure adds the server work of step to w. Counters are optional, but a
// connection found lost while reading them ends the transaction: the caller
// must know, even when the step itself succeeded. A SELECT may change data
// too, through a procedure or a function: the counters tell, and without
// them the transaction is taken for changed. Callers hold d.mu.
func (d *Doc) measure(ctx context.Context, w *work, step func() error) error {
	ctx, done := d.linger(ctx)
	defer done()
	before, statsErr := d.att.Counters(ctx)
	if fb.ConnLost(statsErr) {
		return d.failed(statsErr)
	}
	err := step()
	if d.att == nil { // the transaction is gone
		return err
	}
	if statsErr != nil {
		d.changed()
		return err
	}
	after, statsErr := d.att.Counters(ctx)
	switch {
	case statsErr == nil:
		diff := after.Since(before)
		w.add(diff, after.TablesSince(before))
		if diff.Inserts+diff.Updates+diff.Deletes > 0 {
			d.changed()
		}
	case fb.ConnLost(statsErr):
		return d.failed(errors.Join(err, statsErr))
	default:
		d.changed()
	}
	return err
}

// Analysis returns the work of the last result of a tab, nil without one.
func (d *Doc) Analysis(tab string) *Analysis {
	d.mu.Lock()
	defer d.mu.Unlock()
	cur := d.curs[tab]
	if cur == nil {
		return nil
	}
	return d.analysis(cur.work)
}

// analysis names the tables of w. Callers hold d.mu.
func (d *Doc) analysis(w *work) *Analysis {
	out := &Analysis{ExecMs: ms(w.exec), FetchMs: ms(w.fetch), Stats: w.stats, Tables: []TableWork{}}
	d.nameTables(w.tables)
	for id, t := range w.tables {
		n, ok := d.names[id]
		if !ok { // dropped by the statement itself, or the lookup failed
			n.name = "ID " + strconv.Itoa(id)
		}
		out.Tables = append(out.Tables, TableWork{
			Name: n.name, System: n.system,
			SeqReads: t.SeqReads, IdxReads: t.IdxReads, Inserts: t.Inserts, Updates: t.Updates, Deletes: t.Deletes,
			Backouts: t.Backouts, Purges: t.Purges, Expunges: t.Expunges,
		})
	}
	slices.SortFunc(out.Tables, func(a, b TableWork) int {
		return cmp.Or(cmp.Compare(b.total(), a.total()), strings.Compare(a.Name, b.Name))
	})
	return out
}

func ms(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

type tableName struct {
	name   string
	system bool
}

// nameTables looks up the tables that d.names lacks, in the editor
// transaction: it sees tables not committed yet. The names are kept until
// its end only, as a rollback frees the IDs of new tables for others. On
// an error the tables stay without names.
func (d *Doc) nameTables(tables map[int]fb.TableStats) {
	if d.tx == nil {
		return
	}
	var ids []any
	for id := range tables {
		if _, ok := d.names[id]; !ok {
			ids = append(ids, id)
		}
	}
	for part := range slices.Chunk(ids, 1000) { // IN takes up to 1500 values before FB 5
		if d.lookUpTables(part) != nil {
			return
		}
	}
}

func (d *Doc) lookUpTables(ids []any) error {
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
	//nolint:gosec // only parameter marks are added
	rows, err := d.tx.QueryContext(d.ctx, `select rdb$relation_id, trim(rdb$relation_name), coalesce(rdb$system_flag, 0)
  from rdb$relations where rdb$relation_id in (`+marks+`)`, ids...)
	if err != nil {
		return fmt.Errorf("look up tables: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			id, flag int
			n        tableName
		)
		if err := rows.Scan(&id, &n.name, &flag); err != nil {
			return fmt.Errorf("look up tables: %w", err)
		}
		n.system = flag != 0
		d.names[id] = n
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("look up tables: %w", err)
	}
	return nil
}
