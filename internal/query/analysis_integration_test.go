//go:build integration

package query_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/query"
)

// userTables are the tables of an analysis without the system ones:
// preparing a statement reads those.
func userTables(a *query.Analysis) []query.TableWork {
	out := []query.TableWork{}
	for _, t := range a.Tables {
		if !t.System {
			out = append(out, t)
		}
	}
	return out
}

func TestAnalysis(t *testing.T) {
	t.Parallel()
	d := open(t)
	exec := func(tab, sql string, page int) query.Result {
		t.Helper()
		res, err := d.Execute(tab, sql, nil, page)
		require.NoError(t, err, sql)
		return res
	}

	exec("", "create table big (id integer not null primary key)", 1)
	exec("", "create table small (id integer not null primary key)", 1)
	assert.Nil(t, exec("", "commit", 1).Analysis)

	res := exec("", `execute block as declare i int = 0; begin
  while (i < 1000) do begin insert into big values (:i); i = i + 1; end
  insert into small values (5);
end`, 1)
	require.NotNil(t, res.Analysis)
	assert.Equal(t, []query.TableWork{{Name: "BIG", Inserts: 1000}, {Name: "SMALL", Inserts: 1}}, userTables(res.Analysis))

	// Tables apart, by the kind of access.
	res = exec("", "select b.id from small s left join big b on b.id = s.id", 10)
	assert.Equal(t, []query.TableWork{{Name: "BIG", IdxReads: 1}, {Name: "SMALL", SeqReads: 1}}, userTables(res.Analysis))
	res = exec("", "delete from big where id = 999", 1)
	assert.Equal(t, []query.TableWork{{Name: "BIG", IdxReads: 1, Deletes: 1}}, userTables(res.Analysis))

	// The work of a result grows with its pages; that of another tab on the
	// same attachment is not counted.
	res = exec("a", "select id from big", 10)
	first := userTables(res.Analysis)
	require.Len(t, first, 1)
	assert.Less(t, first[0].SeqReads, int64(999))
	exec("b", "select count(*) from small", 10)
	_, more, err := d.Fetch("a", 5000)
	require.NoError(t, err)
	assert.False(t, more)
	all := d.Analysis("a")
	assert.Equal(t, []query.TableWork{{Name: "BIG", SeqReads: 999}}, userTables(all))
	assert.Greater(t, all.Stats.Fetches, res.Analysis.Stats.Fetches)
	assert.GreaterOrEqual(t, all.FetchMs, res.Analysis.FetchMs)
	assert.Nil(t, d.Analysis("none"))

	// The names are looked up again in each transaction.
	exec("", "rollback", 1)
	for _, name := range []string{"ONE", "TWO"} {
		exec("", "create table "+name+" (id int)", 1)
		exec("", "commit", 1)
		res = exec("", "insert into "+name+" values (1)", 1)
		assert.Equal(t, []query.TableWork{{Name: name, Inserts: 1}}, userTables(res.Analysis))
		exec("", "rollback", 1)
	}

	// A failed statement has done work too.
	res, err = d.Execute("", "insert into big select 5 from rdb$database union all select 5 from rdb$database", nil, 1)
	require.Error(t, err)
	require.NotNil(t, res.Analysis)
	assert.NotNil(t, res.Analysis.Stats)
}

// Record versions removed by a statement are counted by table: those of a
// failed insert, and of deleted records when the next statement meets them.
func TestAnalysisGarbage(t *testing.T) {
	t.Parallel()
	d := open(t)
	exec := func(sql string) query.Result {
		t.Helper()
		res, err := d.Execute("", sql, nil, 10)
		require.NoError(t, err, sql)
		return res
	}
	exec("create table g (id integer not null primary key)")
	exec("commit")
	exec("insert into g select first 20 row_number() over () from rdb$relations")
	exec("commit")

	res, err := d.Execute("", "insert into g select 100 from rdb$database union all select 100 from rdb$database", nil, 1)
	require.Error(t, err)
	failed := userTables(res.Analysis)
	require.Len(t, failed, 1)
	assert.Positive(t, failed[0].Backouts)
	exec("rollback")

	exec("delete from g")
	exec("commit")
	assert.Equal(t, []query.TableWork{{Name: "G", Expunges: 20}}, userTables(exec("select count(*) from g").Analysis))
}
