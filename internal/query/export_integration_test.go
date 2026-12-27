//go:build integration

package query_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/query"
)

// recorder is a RowWriter that keeps everything.
type recorder struct {
	cols []query.Column
	rows [][]any
}

func (r *recorder) Header(cols []query.Column) error {
	r.cols = cols
	return nil
}

func (r *recorder) Row(vals []any) error {
	r.rows = append(r.rows, slices.Clone(vals))
	return nil
}

func count(t *testing.T, d *query.Doc, tab string) int64 {
	t.Helper()
	res, err := d.Execute(tab, "select count(*) from t", nil, 10)
	require.NoError(t, err)
	n, ok := res.Rows[0][0].(int64)
	require.True(t, ok)
	return n
}

const insertBlock = `execute block returns (n int) as
begin
  n = 100;
  while (n < 400) do
  begin
    insert into t (id) values (:n);
    suspend;
    n = n + 1;
  end
end`

// TestExportKept: a block is exported without running it again, and the
// rows the grid has not read yet are not lost.
func TestExportKept(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			d := openOn(t, srv)
			res, err := d.Execute("", insertBlock, nil, 10)
			require.NoError(t, err)
			require.True(t, res.More)

			for range 2 { // the second time all is read already
				var rec recorder
				n, err := d.Export("", insertBlock, nil, &rec)
				require.NoError(t, err)
				assert.Equal(t, int64(300), n)
				require.Len(t, rec.rows, 300)
				assert.Equal(t, res.Columns, rec.cols)
				assert.EqualValues(t, 100, rec.rows[0][0])
				assert.EqualValues(t, 399, rec.rows[299][0])
			}

			rows, more, err := d.Fetch("", 100)
			require.NoError(t, err)
			assert.True(t, more)
			require.Len(t, rows, 100)
			assert.EqualValues(t, 110, rows[0][0])
			rows, more, err = d.Fetch("", 1000)
			require.NoError(t, err)
			assert.False(t, more)
			require.Len(t, rows, 190)
			assert.EqualValues(t, 399, rows[189][0])

			assert.Equal(t, int64(301), count(t, d, "other"), "the block ran once")
		})
	}
}

func TestExportReturning(t *testing.T) {
	t.Parallel()
	d := open(t)
	const stmt = "insert into t (id, name) values (2, 'два') returning id, name"
	_, err := d.Execute("", stmt, nil, 10)
	require.NoError(t, err)
	var rec recorder
	n, err := d.Export("", stmt, nil, &rec)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	require.Len(t, rec.rows, 1)
	assert.Equal(t, "два", rec.rows[0][1])
	assert.Equal(t, int64(2), count(t, d, "other"))

	_, err = d.Export("none", stmt, nil, &rec)
	require.ErrorIs(t, err, query.ErrNoCursor)
}

// TestBlockChanges: the counters by table tell what a block changed.
func TestBlockChanges(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			d := openOn(t, srv)
			res, err := d.Execute("", `execute block as
begin
  insert into t (id) values (2);
  insert into t (id) values (3);
  update t set name = 'x';
end`, nil, 10)
			require.NoError(t, err)
			t.Logf("affected reported by the server: %d", res.Affected)
			require.NotNil(t, res.Analysis)
			i := slices.IndexFunc(res.Analysis.Tables, func(w query.TableWork) bool { return w.Name == "T" })
			require.GreaterOrEqual(t, i, 0)
			assert.Equal(t, int64(2), res.Analysis.Tables[i].Inserts)
			assert.Equal(t, int64(3), res.Analysis.Tables[i].Updates)
		})
	}
}

// stopping asks for a stop at the first row.
type stopping struct {
	discard
	d    *query.Doc
	rows int
}

func (s *stopping) Row([]any) error {
	if s.rows++; s.rows == 1 {
		s.d.Cancel()
	}
	return nil
}

// TestExportStops: an export that is stopped leaves the changes of the
// transaction.
func TestExportStops(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			d := openOn(t, srv)
			_, err := d.Execute("", insertBlock, nil, 10)
			require.NoError(t, err)
			for _, stmt := range []string{insertBlock, "select a.id from t a cross join t b cross join t c"} {
				w := &stopping{d: d}
				_, err = d.Export("", stmt, nil, w)
				require.ErrorIs(t, err, query.ErrStopped)
				assert.Equal(t, 1, w.rows)
				assert.True(t, d.State().Dirty)
			}
			assert.Equal(t, int64(301), count(t, d, "other"))
		})
	}
}
