//go:build integration

package query_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/query"
)

func ptr(s string) *string { return &s }

func open(t *testing.T) *query.Doc {
	t.Helper()
	return openOn(t, fbtest.Servers(t)[0])
}

func openOn(t *testing.T, srv fbtest.Server) *query.Doc {
	t.Helper()
	ctx := t.Context()
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn,
		"create table t (id int not null primary key, name varchar(20), note blob sub_type text, data blob sub_type binary)",
		"insert into t values (1, 'один', null, null)",
	)
	d := query.NewDoc(ctx, conn)
	t.Cleanup(func() { _ = d.Close() })
	return d
}

const million = `execute block returns (n int) as
begin
  n = 0;
  while (n < 1000000) do
  begin
    n = n + 1;
    suspend;
  end
end`

func TestMillionRowsFirstPage(t *testing.T) {
	t.Parallel()
	d := open(t)

	start := time.Now()
	res, err := d.Execute("", million, nil, 200)
	require.NoError(t, err)
	assert.Less(t, time.Since(start), time.Second)
	assert.Len(t, res.Rows, 200)
	assert.True(t, res.More)
	assert.Equal(t, int64(1), res.Rows[0][0])

	rows, more, err := d.Fetch("", 500)
	require.NoError(t, err)
	assert.True(t, more)
	assert.Equal(t, int64(201), rows[0][0])
	assert.Equal(t, int64(700), rows[499][0])
}

func TestTransaction(t *testing.T) {
	t.Parallel()
	d := open(t)

	res, err := d.Execute("", "insert into t (id, name) values (:id, :name)", map[string]*string{"ID": ptr("2"), "NAME": nil}, 200)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Affected)
	assert.True(t, res.Tx.Active)
	assert.True(t, res.Tx.Dirty)

	res, err = d.Execute("", "select id, name from t order by id", nil, 200)
	require.NoError(t, err)
	assert.Equal(t, [][]any{{int64(1), "один"}, {int64(2), nil}}, res.Rows)

	require.NoError(t, d.Rollback())
	assert.False(t, d.State().Active)
	res, err = d.Execute("", "select count(*) from t", nil, 200)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Rows[0][0])
	assert.False(t, res.Tx.Dirty, "a select does not dirty the transaction")

	res, err = d.Execute("", "update t set name = ? where id = ?", map[string]*string{"1": ptr("x"), "2": ptr("1")}, 200)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Affected)
	res, err = d.Execute("", "commit", nil, 200)
	require.NoError(t, err)
	assert.False(t, res.Tx.Active)
	assert.False(t, res.CommittedDDL)

	res, err = d.Execute("", "select name from t", nil, 200)
	require.NoError(t, err)
	assert.Equal(t, "x", res.Rows[0][0])
}

func TestDDLCommit(t *testing.T) {
	t.Parallel()
	d := open(t)

	_, err := d.Execute("", "create table u (a int)", nil, 200)
	require.NoError(t, err)
	assert.True(t, d.State().DDL)
	ddl, err := d.Commit()
	require.NoError(t, err)
	assert.True(t, ddl)
}

func TestErrorPosition(t *testing.T) {
	t.Parallel()
	d := open(t)

	_, err := d.Execute("", "select 'абв'\n  , name fromm t", nil, 200)
	se, ok := fb.AsServerError(err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, int32(-104), se.SQLCode)
	assert.Equal(t, 2, se.Line)
	assert.Equal(t, 16, se.Column) // "fromm" is taken for an alias, "t" is unexpected

	_, err = d.Execute("", "select * from nosuch", nil, 200)
	se, ok = fb.AsServerError(err)
	require.True(t, ok)
	assert.Equal(t, int32(-204), se.SQLCode)
	assert.Equal(t, 335544580, se.GDSCode)
	assert.Equal(t, 15, se.Column)

	// The transaction survives a failed statement.
	_, err = d.Execute("", "select 1 from rdb$database", nil, 200)
	require.NoError(t, err)
}

func TestBlobs(t *testing.T) {
	t.Parallel()
	d := open(t)

	long := strings.Repeat("я", 5000)
	_, err := d.Execute("", "update t set note = :note, data = x'00FF10'", map[string]*string{"NOTE": ptr(long)}, 200)
	require.NoError(t, err)

	res, err := d.Execute("", "select note, data, cast('short' as blob sub_type text) from t", nil, 200)
	require.NoError(t, err)
	require.Len(t, res.Rows, 1)
	ref, ok := res.Rows[0][0].(query.BlobRef)
	require.True(t, ok)
	assert.Equal(t, "text", ref.Blob)
	assert.Equal(t, 10000, ref.Size)
	assert.Equal(t, query.BlobRef{Blob: "binary", Size: 3}, res.Rows[0][1])
	assert.Equal(t, "short", res.Rows[0][2])

	v, err := d.Blob("", 0, 0)
	require.NoError(t, err)
	assert.Equal(t, long, v)
	v, err = d.Blob("", 0, 1)
	require.NoError(t, err)
	assert.Equal(t, []byte{0, 0xFF, 0x10}, v)
}

func TestValues(t *testing.T) {
	t.Parallel()
	d := open(t)

	res, err := d.Execute("", `select cast(1.5 as numeric(10,2)), cast(0.1 as float), 9007199254740993,
		date '2024-02-29', time '10:11:12.3456', timestamp '2024-02-29 10:11:12', true, x'0A0B'
		from rdb$database`, nil, 200)
	require.NoError(t, err)
	assert.Equal(t, []any{"1.50", 0.1, "9007199254740993", "2024-02-29", "10:11:12.3456", "2024-02-29 10:11:12.0000", true, "0x0a0b"}, res.Rows[0])
}

// TestBlockInputs runs EXECUTE BLOCK with :name in its input parameters, as
// IBExpert does (#71); in the body :name stays a variable.
func TestBlockInputs(t *testing.T) {
	t.Parallel()
	d := open(t)

	res, err := d.Execute("", `execute block (id_period numeric(18, 0) = :id_period, k int = ?)
		returns (r numeric(18, 0)) as
		begin
			r = :id_period * :k;
			suspend;
		end`, map[string]*string{"ID_PERIOD": ptr("21"), "1": ptr("2")}, 200)
	require.NoError(t, err)
	assert.Equal(t, [][]any{{int64(42)}}, res.Rows)
}

func TestRejected(t *testing.T) {
	t.Parallel()
	d := open(t)

	_, err := d.Execute("", "set term ^ ;", nil, 200)
	require.ErrorIs(t, err, query.ErrRejected)
	_, err = d.Execute("", "select :a from rdb$database", nil, 200)
	require.ErrorIs(t, err, query.ErrMissingParam)
}

// TestCancel: a canceled statement leaves the transaction and the changes
// made before it.
func TestCancel(t *testing.T) {
	t.Parallel()
	const slow = "select count(*) from rdb$fields a, rdb$fields b, rdb$fields c, rdb$fields d"
	run := func(stmt string) func(d *query.Doc) error {
		return func(d *query.Doc) error {
			_, err := d.Execute("", stmt, nil, 200)
			return err
		}
	}
	tests := []struct {
		name string
		call func(d *query.Doc) error
		want error
	}{
		{"block", run("execute block as declare n bigint = 0; begin while (n < 10000000000) do n = n + 1; end"), query.ErrCanceled},
		{"insert", run("insert into t (id) " + slow), query.ErrCanceled},
		{"select", run(slow), query.ErrCanceled},
		{"returning", run("insert into t (id) values ((" + slow + ")) returning id"), query.ErrCanceled},
		{"export", func(d *query.Doc) error {
			_, err := d.Export("", slow, nil, discard{})
			return err
		}, query.ErrStopped},
	}
	for _, srv := range fbtest.Servers(t) {
		for _, tt := range tests {
			t.Run(srv.Name+"/"+tt.name, func(t *testing.T) {
				t.Parallel()
				d := openOn(t, srv)
				before := count(t, d, "other")
				_, err := d.Execute("", "insert into t (id) values (77)", nil, 200)
				require.NoError(t, err)

				time.AfterFunc(300*time.Millisecond, d.Cancel)
				done := make(chan error, 1)
				go func() { done <- tt.call(d) }()
				select {
				case err := <-done:
					require.ErrorIs(t, err, tt.want)
				case <-time.After(20 * time.Second):
					t.Fatal("cancel did not interrupt the statement")
				}
				assert.True(t, d.State().Active)
				assert.True(t, d.State().Dirty)
				assert.Equal(t, before+1, count(t, d, "other"))
				_, err = d.Commit()
				require.NoError(t, err)
				assert.Equal(t, before+1, count(t, d, "other"))
			})
		}
	}
}

// TestCancelSelect: stopping a query does not make a transaction look changed.
func TestCancelSelect(t *testing.T) {
	t.Parallel()
	d := open(t)
	time.AfterFunc(300*time.Millisecond, d.Cancel)
	_, err := d.Execute("", "select count(*) from rdb$fields a, rdb$fields b, rdb$fields c, rdb$fields d", nil, 200)
	require.ErrorIs(t, err, query.ErrCanceled)
	assert.True(t, d.State().Active)
	assert.False(t, d.State().Dirty)
}

func TestPlan(t *testing.T) {
	t.Parallel()
	d := open(t)

	plan, err := d.Plan("select name from t where id = :id", false)
	require.NoError(t, err)
	assert.Contains(t, plan, "PLAN (T INDEX (RDB$PRIMARY")

	plan, err = d.Plan("select name from t where id = 1", true)
	require.NoError(t, err)
	assert.Contains(t, plan, "Select Expression")
	assert.False(t, d.State().Dirty, "planning executes nothing")

	// A result stays readable after a plan request on the same attachment.
	res, err := d.Execute("", million, nil, 200)
	require.NoError(t, err)
	_, err = d.Plan("select 1 from rdb$database", false)
	require.NoError(t, err)
	rows, _, err := d.Fetch("", 10)
	require.NoError(t, err)
	assert.Equal(t, int64(201), rows[0][0])
	assert.True(t, res.More)

	_, err = d.Plan("select nosuch from t", false)
	_, ok := fb.AsServerError(err)
	assert.True(t, ok)
}

// TestStats: a statement reports its work on the server.
func TestStats(t *testing.T) {
	t.Parallel()
	d := open(t)

	res, err := d.Execute("", "insert into t (id, name) select rdb$relation_id + 10, 'x' from rdb$relations", nil, 200)
	require.NoError(t, err)
	require.NotNil(t, res.Stats)
	assert.NotNil(t, res.Columns, "null columns break the frontend")
	assert.Equal(t, res.Affected, res.Stats.Inserts)
	assert.Positive(t, res.Stats.Fetches)

	res, err = d.Execute("", "select name from t", nil, 200)
	require.NoError(t, err)
	require.NotNil(t, res.Stats)
	assert.Equal(t, int64(len(res.Rows)), res.Stats.SeqReads, "a natural scan of the whole table")
	assert.Zero(t, res.Stats.IdxReads)

	res, err = d.Execute("", "select name from t where id = 1", nil, 200)
	require.NoError(t, err)
	require.NotNil(t, res.Stats)
	// Preparing may read system tables through their indices too.
	assert.GreaterOrEqual(t, res.Stats.IdxReads, int64(1))
	assert.Zero(t, res.Stats.SeqReads, "a primary key lookup")

	res, err = d.Execute("", "update t set name = 'y' where id = 1", nil, 200)
	require.NoError(t, err)
	require.NotNil(t, res.Stats)
	assert.Equal(t, int64(1), res.Stats.Updates)
	assert.Positive(t, res.Stats.Marks)
}

// TestTabs: query tabs share the editor transaction, each keeps its own
// result; commit closes them all.
func TestTabs(t *testing.T) {
	t.Parallel()
	d := open(t)

	_, err := d.Execute("a", "update t set name = 'два' where id = 1", nil, 200)
	require.NoError(t, err)
	res, err := d.Execute("b", "select name from t where id = 1", nil, 200)
	require.NoError(t, err)
	assert.Equal(t, [][]any{{"два"}}, res.Rows, "tab b sees the change of tab a")

	res, err = d.Execute("a", million, nil, 10)
	require.NoError(t, err)
	assert.True(t, res.More)
	res, err = d.Execute("b", million, nil, 20)
	require.NoError(t, err)
	assert.True(t, res.More)

	rows, _, err := d.Fetch("a", 1)
	require.NoError(t, err)
	assert.Equal(t, int64(11), rows[0][0])
	rows, _, err = d.Fetch("b", 1)
	require.NoError(t, err)
	assert.Equal(t, int64(21), rows[0][0])

	d.CloseTab("b")
	_, _, err = d.Fetch("b", 1)
	require.ErrorIs(t, err, query.ErrNoCursor)
	_, _, err = d.Fetch("a", 1)
	require.NoError(t, err, "closing a tab keeps the others")
	assert.True(t, d.State().Dirty)

	_, err = d.Commit()
	require.NoError(t, err)
	_, _, err = d.Fetch("a", 1)
	require.ErrorIs(t, err, query.ErrNoCursor)
}
