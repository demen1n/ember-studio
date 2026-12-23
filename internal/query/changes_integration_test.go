//go:build integration

package query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/query"
)

// discard is a RowWriter that drops everything.
type discard struct{}

func (discard) Header([]query.Column) error { return nil }

func (discard) Row([]any) error { return nil }

// openWith returns an editor on a database with committed objects, and the
// count of its OnChanged calls.
func openWith(t *testing.T, srv fbtest.Server, ddl ...string) (*query.Doc, *int) {
	t.Helper()
	d := openOn(t, srv)
	for _, s := range ddl {
		_, err := d.Execute("", s, nil, 10)
		require.NoError(t, err, s)
	}
	_, err := d.Commit()
	require.NoError(t, err)
	calls := 0
	d.OnChanged(func() { calls++ })
	return d, &calls
}

// TestQueryChanges: the counters tell on every server.
func TestQueryChanges(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		for name, test := range map[string]func(*testing.T, fbtest.Server){
			"select": testSelectChanges, "fetch": testFetchChanges, "export": testExportChanges,
		} {
			t.Run(srv.Name+"/"+name, func(t *testing.T) {
				t.Parallel()
				test(t, srv)
			})
		}
	}
}

const (
	insertProc = `create procedure ins returns (n int) as
begin
  insert into t (id) values (2);
  n = 2;
  suspend;
end`
	lateProc = `create procedure late returns (n int) as
begin
  n = 0;
  while (n < 20000) do
  begin
    n = n + 1;
    if (n = 19000) then insert into t (id) values (2);
    suspend;
  end
end`
	updateFunc = `create function upd returns int as
begin
  update t set name = 'x' where id = 1;
  return 1;
end`
)

func testSelectChanges(t *testing.T, srv fbtest.Server) {
	tests := []struct {
		name, ddl, sql string
		dirty          bool
	}{
		{"table", "", "select * from t", false},
		{"with", "", "with x as (select id from t) select * from x", false},
		{"system tables", "", "select count(*) from rdb$fields", false},
		{"monitoring", "", "select * from mon$attachments", false},
		{"generator", "create sequence g", "select next value for g from rdb$database", false},
		{"sorted", "", "select a.rdb$field_name from rdb$fields a, rdb$fields b order by 1", false},
		{
			"reading procedure",
			"create procedure rd returns (n int) as begin for select id from t into n do suspend; end",
			"select * from rd", false,
		},
		{"inserting procedure", insertProc, "select * from ins", true},
		{"updating function", updateFunc, "select upd() from rdb$database", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var ddl []string
			if tt.ddl != "" {
				ddl = append(ddl, tt.ddl)
			}
			d, calls := openWith(t, srv, ddl...)
			res, err := d.Execute("", tt.sql, nil, 10)
			require.NoError(t, err)
			assert.Equal(t, tt.dirty, res.Tx.Dirty)
			assert.Equal(t, tt.dirty, *calls == 1)
			assert.Equal(t, !tt.dirty, d.EndIdle(0), "only an unchanged transaction ends when idle")
		})
	}
}

// testFetchChanges: a procedure goes on while its rows are read.
func testFetchChanges(t *testing.T, srv fbtest.Server) {
	d, calls := openWith(t, srv, lateProc)
	res, err := d.Execute("", "select * from late", nil, 10)
	require.NoError(t, err)
	require.False(t, res.Tx.Dirty, "nothing changed yet")

	_, more, err := d.Fetch("", 30000)
	require.NoError(t, err)
	require.False(t, more)
	assert.True(t, d.State().Dirty)
	assert.Equal(t, 1, *calls)
	assert.False(t, d.EndIdle(0))

	res, err = d.Execute("", "select count(*) from t", nil, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(2), res.Rows[0][0], "the row is still there")
	assert.True(t, res.Tx.Dirty)
}

// testExportChanges: an export runs the query again.
func testExportChanges(t *testing.T, srv fbtest.Server) {
	d, calls := openWith(t, srv, insertProc)
	n, err := d.Export("", "select * from ins", nil, discard{})
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	assert.True(t, d.State().Dirty)
	assert.Equal(t, 1, *calls)
}
