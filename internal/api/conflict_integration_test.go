//go:build integration

package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/query"
)

// asSeen passes a row through JSON, as the window has it.
func asSeen(t *testing.T, row []any) []any {
	t.Helper()
	b, err := json.Marshal(row)
	require.NoError(t, err)
	var out []any
	require.NoError(t, json.Unmarshal(b, &out))
	return out
}

// TestRowConflicts edits rows that another connection changes after they
// were read.
func TestRowConflicts(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", testRowConflicts)
	everywhere(t, "WIN1251", testRowConflicts)
}

func testRowConflicts(t *testing.T, app testApp, conn Connection) {
	other, err := app.Connect(conn.ProfileID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(other.ID) })

	long := strings.Repeat("ё", 1500)
	execCommit(t, app, conn.ID, `create table goods (id integer not null primary key, name varchar(20), price numeric(9,2),
  weight float, ratio double precision, made timestamp, code char(5), note blob sub_type text, big bigint, ok smallint)`)
	execCommit(t, app, conn.ID, `insert into goods values (1, 'чай', 10.5, 0.1, 0.1, '2024-01-02 03:04:05.6789', 'ab', '`+long+`', 9007199254740993, 1)`)
	execCommit(t, app, conn.ID, "insert into goods (id, name) values (2, 'кофе')")

	const sql = "select id, name, price, weight, ratio, made, code, note, big, ok from goods order by id"
	names := []string{"ID", "NAME", "PRICE", "WEIGHT", "RATIO", "MADE", "CODE", "NOTE", "BIG", "OK"}
	read := func() []any { return asSeen(t, selectAll(t, app, conn.ID, "data", sql)[0]) }
	was := func(row []any) []CellValue {
		out := make([]CellValue, len(names))
		for i, n := range names {
			out[i] = CellValue{n, row[i]}
		}
		return out
	}
	key := []ColumnValue{{"ID", ptr("1")}}
	save := func(e ...RowEdit) SaveResult {
		t.Helper()
		res, err := app.SaveRows(conn.ID, "data", "GOODS", e, true)
		require.NoError(t, err)
		return res
	}

	short := []RowEdit{{Op: "update", Key: []ColumnValue{{"ID", ptr("2")}}, Values: []ColumnValue{{"NOTE", ptr("крепкий")}}, Was: []CellValue{{"NOTE", nil}}}}
	require.Empty(t, save(short...).Conflicts)
	short[0].Was[0].Value, short[0].Values[0].Value = "крепкий", nil
	require.Empty(t, save(short...).Conflicts, "a short text BLOB")

	row := read()
	require.IsType(t, map[string]any{}, row[7], "a long text is a reference")
	res := save(RowEdit{Op: "update", Key: key, Values: []ColumnValue{{"NAME", ptr("чай 2")}}, Was: was(row)})
	require.Nil(t, res.Error)
	require.Empty(t, res.Conflicts, "values of every type are recognized as unchanged")

	row = read()
	changed := strings.Repeat("ё", 1499) + "ж"
	execCommit(t, app, other.ID, "update goods set price = 99, note = '"+changed+"' where id = 1")

	res = save(RowEdit{Op: "update", Key: key, Values: []ColumnValue{{"NAME", ptr("чай 3")}}, Was: []CellValue{{"NAME", row[1]}}})
	require.Nil(t, res.Error)
	assert.Empty(t, res.Conflicts, "a change of another column is no conflict")

	res = save(
		RowEdit{Op: "update", Key: []ColumnValue{{"ID", ptr("2")}}, Values: []ColumnValue{{"NAME", ptr("какао")}}, Was: []CellValue{{"NAME", "кофе"}}},
		RowEdit{
			Op: "update", Key: key, Values: []ColumnValue{{"PRICE", ptr("11")}, {"NOTE", ptr("x")}},
			Was: []CellValue{{"PRICE", row[2]}, {"NOTE", row[7]}},
		},
	)
	require.Nil(t, res.Error)
	assert.Equal(t, 1, res.Failed)
	assert.Equal(t, []RowConflict{{Edit: 1, Now: []CellValue{{"PRICE", "99.00"}, {"NOTE", changed}}}}, res.Conflicts)
	rows := selectAll(t, app, other.ID, "check", "select name, price from goods order by id")
	assert.Equal(t, [][]any{{"чай 3", "99.00"}, {"кофе", nil}}, rows, "nothing is saved")

	res = save(RowEdit{Op: "delete", Key: []ColumnValue{{"ID", ptr("77")}}})
	require.NotNil(t, res.Error)
	assert.Contains(t, res.Error.Message, ErrRowNotFound.Error())

	res = save(RowEdit{Op: "delete", Key: key, Was: was(row)})
	require.Len(t, res.Conflicts, 1, "deleting a row that is not as it was seen")

	// what the conflict showed is accepted as read
	res = save(RowEdit{
		Op: "update", Key: key, Values: []ColumnValue{{"PRICE", ptr("11")}, {"NOTE", ptr("x")}},
		Was: []CellValue{{"PRICE", "99.00"}, {"NOTE", changed}},
	})
	require.Nil(t, res.Error)
	assert.Empty(t, res.Conflicts)
}

// TestSaveKeepsCursor: a refused save leaves the rows of the tab readable.
func TestSaveKeepsCursor(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", testSaveKeepsCursor)
}

func testSaveKeepsCursor(t *testing.T, app testApp, conn Connection) {
	execCommit(t, app, conn.ID, "create table many (id integer not null primary key, name varchar(10))")
	execCommit(t, app, conn.ID, `execute block as declare i int = 0; begin
  while (i < 2000) do begin i = i + 1; insert into many values (:i, 'a'); end end`)
	res, err := app.Execute(conn.ID, "sql/1", "select * from many order by id", nil)
	require.NoError(t, err)
	require.True(t, res.Result.More)
	saved, err := app.SaveRows(conn.ID, "sql/1", "MANY", []RowEdit{
		{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Values: []ColumnValue{{"NAME", ptr("b")}}, Was: []CellValue{{"NAME", "z"}}},
	}, false)
	require.NoError(t, err)
	require.Len(t, saved.Conflicts, 1)
	page, err := app.Fetch(conn.ID, "sql/1", 10)
	require.NoError(t, err)
	assert.Len(t, page.Rows, 10)
}

// TestBrokenTransaction cannot be committed, only rolled back.
func TestBrokenTransaction(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, "create table b (id integer)")
	selectAll(t, app, conn.ID, "sql/1", "select * from b")
	sess, err := app.session(conn.ID)
	require.NoError(t, err)
	d, _ := sess.doc("sql")
	d.Break()

	_, err = app.Commit(conn.ID, "sql")
	require.ErrorIs(t, err, query.ErrBroken)
	res, err := app.Execute(conn.ID, "sql/1", "commit", nil)
	require.NoError(t, err)
	require.NotNil(t, res.Error)
	tx, err := app.Rollback(conn.ID, "sql")
	require.NoError(t, err)
	assert.False(t, tx.Active || tx.Broken)
	_, err = app.Commit(conn.ID, "sql")
	require.NoError(t, err)
}
