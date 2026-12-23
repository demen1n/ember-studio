//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTableTotals counts over all rows with the conditions of the data tab.
func TestTableTotals(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	for _, sql := range []string{
		`create table goods (id integer not null primary key, price numeric(9,2), "Made on" date, ratio double precision,
    name varchar(20), note blob sub_type text)`,
		"insert into goods values (1, 10.50, '2024-01-02', 0.5, 'Чай', 'x')",
		"insert into goods values (2, 0.25, '2023-05-06', 1.5, 'Кофе', null)",
		"insert into goods values (3, null, null, null, null, null)",
		"insert into goods values (4, 100, '2025-01-01', 2, 'чайник', null)",
	} {
		execCommit(t, app, conn.ID, sql)
	}
	get := func(where string, filter ...FilterCond) []ColumnTotals {
		res, err := app.TableTotals(conn.ID, "t", "GOODS", where, filter)
		require.NoError(t, err)
		require.Nil(t, res.Error)
		return res.Columns
	}
	assert.Equal(t, []ColumnTotals{
		{Count: int64(4), Sum: int64(10), Min: int64(1), Max: int64(4)},
		{Count: int64(3), Sum: "110.75", Min: "0.25", Max: "100.00"},
		{Count: int64(3), Min: "2023-05-06", Max: "2025-01-01"},
		{Count: int64(3), Sum: 4.0, Min: 0.5, Max: 2.0},
		{Count: int64(3)},
		{Count: int64(1)},
	}, get(""))

	tea := FilterCond{Column: "NAME", Kind: "text", Op: "contains", Value: "ЧАЙ"}
	old := FilterCond{Or: true, Column: "Made on", Kind: "date", Op: "lt", Value: "2024-01-01"}
	got := get("id < 4 -- a comment", tea, old)
	assert.Equal(t, ColumnTotals{Count: int64(2), Sum: int64(3), Min: int64(1), Max: int64(2)}, got[0])
	count, err := app.CountRows(conn.ID, "t", "GOODS", "id < 4 -- a comment", []FilterCond{tea, old})
	require.NoError(t, err)
	assert.Equal(t, CountResult{Rows: int64(2)}, count)
	src, err := app.TableData(conn.ID, "GOODS", "id < 4 -- a comment", []FilterCond{tea, old}, []SortKey{{Column: "ID"}})
	require.NoError(t, err)
	assert.Len(t, selectAll(t, app, conn.ID, "data", src.SQL), 2, "the rows are the same")
	assert.Equal(t, ColumnTotals{Count: int64(0)}, get("1 = 0")[1], "no rows")

	res, err := app.TableTotals(conn.ID, "t", "GOODS", "nope = 1", nil)
	require.NoError(t, err)
	require.NotNil(t, res.Error)
	_, err = app.TableTotals(conn.ID, "sql/q1", "GOODS", "", nil)
	require.ErrorIs(t, err, ErrOwnDoc)
	_, err = app.CountRows(conn.ID, "sql/q1", "GOODS", "", nil)
	require.ErrorIs(t, err, ErrOwnDoc)
	count, err = app.CountRows(conn.ID, "t", "GOODS", "nope = 1", nil)
	require.NoError(t, err)
	require.NotNil(t, count.Error)
	sess, err := app.session(conn.ID)
	require.NoError(t, err)
	d, _ := sess.doc("t")
	assert.False(t, d.State().Active, "no transaction is left")
}
