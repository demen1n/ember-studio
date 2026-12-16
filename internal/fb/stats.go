package fb

import (
	"context"
	"errors"
	"fmt"

	"github.com/nakagami/firebirdsql"
)

// ErrNoStats is returned when the driver cannot report counters.
var ErrNoStats = errors.New("the driver does not report database counters")

// Stats is the work of a statement, as isql SET STATS shows it: pages
// read, written, fetched and marked, and records by access and change.
type Stats struct {
	Reads    int64 `json:"reads"`
	Writes   int64 `json:"writes"`
	Fetches  int64 `json:"fetches"`
	Marks    int64 `json:"marks"`
	SeqReads int64 `json:"seqReads"` // records read without an index
	IdxReads int64 `json:"idxReads"` // records read through an index
	Inserts  int64 `json:"inserts"`
	Updates  int64 `json:"updates"`
	Deletes  int64 `json:"deletes"`
}

// Counters are the counters of an attachment at one moment.
type Counters struct{ s firebirdsql.DatabaseStats }

// Since returns the work done between prev and c.
func (c Counters) Since(prev Counters) Stats {
	d := c.s.Sub(prev.s)
	t := d.Total()
	return Stats{
		Reads: d.Reads, Writes: d.Writes, Fetches: d.Fetches, Marks: d.Marks,
		SeqReads: t.SeqReads, IdxReads: t.IdxReads, Inserts: t.Inserts, Updates: t.Updates, Deletes: t.Deletes,
	}
}

// TableStats are the records of one table that a statement read and changed,
// and the record versions it removed on the way.
type TableStats struct {
	SeqReads, IdxReads, Inserts, Updates, Deletes int64
	Backouts, Purges, Expunges                    int64
}

// TablesSince returns the records read and changed between prev and c by
// RDB$RELATION_ID, without the tables that were not touched.
func (c Counters) TablesSince(prev Counters) map[int]TableStats {
	out := map[int]TableStats{}
	for id, t := range c.s.Sub(prev.s).Tables {
		out[id] = TableStats(t)
	}
	return out
}

type statser interface {
	DatabaseStats(ctx context.Context) (firebirdsql.DatabaseStats, error)
}

// Counters reads the counters of the attachment: one round trip, no
// transaction.
func (a *Attachment) Counters(ctx context.Context) (Counters, error) {
	var c Counters
	err := a.conn.Raw(func(dc any) error {
		s, ok := dc.(statser)
		if !ok {
			return ErrNoStats
		}
		var err error
		c.s, err = s.DatabaseStats(ctx)
		return err
	})
	if err != nil {
		return Counters{}, fmt.Errorf("counters: %w", err)
	}
	return c, nil
}
