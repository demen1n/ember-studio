//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func selectAll(t *testing.T, app testApp, connID, docID, sql string) [][]any {
	t.Helper()
	res, err := app.Execute(connID, docID, sql, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	return res.Result.Rows
}

// TestSaveRows edits data by primary key in both character sets the
// tool is used with.
func TestSaveRows(t *testing.T) {
	t.Parallel()
	for _, cs := range []string{"WIN1251", "UTF8"} {
		t.Run(cs, func(t *testing.T) {
			t.Parallel()
			app, conn := connectCharset(t, cs)
			execCommit(t, app, conn.ID, `create table goods (
    id integer not null primary key,
    name varchar(20),
    note blob sub_type text,
    price numeric(9,2),
    made date,
    total computed by (price * 2)
)`)
			execCommit(t, app, conn.ID, "insert into goods values (1, 'чай', 'зелёный', 10.5, '2024-01-02')")
			execCommit(t, app, conn.ID, "insert into goods values (2, 'кофе', null, 20, null)")
			execCommit(t, app, conn.ID, "create table nokey (a integer)")

			src, err := app.TableData(conn.ID, "GOODS", "price > 0", nil, []SortKey{{Column: "ID", Desc: true}})
			require.NoError(t, err)
			assert.Empty(t, src.ReadOnly)
			assert.Equal(t, []string{"ID"}, src.Key)
			assert.Equal(t, "SELECT ID, NAME, NOTE, PRICE, MADE, TOTAL\nFROM GOODS\nWHERE price > 0\nORDER BY ID DESC", src.SQL)
			assert.False(t, src.Columns[5].Editable, "computed")
			rows := selectAll(t, app, conn.ID, "data", src.SQL)
			require.Len(t, rows, 2)
			assert.Equal(t, "кофе", rows[0][1])

			res, err := app.SaveRows(conn.ID, "data", "GOODS", []RowEdit{
				{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Values: []ColumnValue{{"NAME", ptr("чай «Ёж»")}, {"NOTE", ptr("длинный текст №1")}, {"MADE", nil}}},
				{Op: "insert", Values: []ColumnValue{{"ID", ptr("3")}, {"NAME", ptr("какао")}, {"PRICE", ptr("7.25")}}},
				{Op: "delete", Key: []ColumnValue{{"ID", ptr("2")}}},
			}, true)
			require.NoError(t, err)
			require.Nil(t, res.Error)
			assert.Equal(t, 3, res.Applied)
			assert.False(t, res.Tx.Active, "committed")

			rows = selectAll(t, app, conn.ID, "check", "select id, name, note, price, made from goods order by id")
			assert.Equal(t, [][]any{
				{int64(1), "чай «Ёж»", "длинный текст №1", "10.50", nil},
				{int64(3), "какао", nil, "7.25", nil},
			}, rows)

			// all or nothing: the second edit fails, the first is undone
			_, err = app.Execute(conn.ID, "sql", "insert into nokey values (1)", nil)
			require.NoError(t, err)
			res, err = app.SaveRows(conn.ID, "sql", "GOODS", []RowEdit{
				{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Values: []ColumnValue{{"NAME", ptr("x")}}},
				{Op: "update", Key: []ColumnValue{{"ID", ptr("99")}}, Values: []ColumnValue{{"NAME", ptr("y")}}},
			}, false)
			require.NoError(t, err)
			assert.Equal(t, 1, res.Failed)
			require.NotNil(t, res.Error)
			assert.Contains(t, res.Error.Message, "not found by its key")
			assert.True(t, res.Tx.Active, "the tab transaction stays open")
			rows = selectAll(t, app, conn.ID, "sql", "select name from goods where id = 1")
			assert.Equal(t, "чай «Ёж»", rows[0][0])
			rows = selectAll(t, app, conn.ID, "sql", "select count(*) from nokey")
			assert.EqualValues(t, 1, rows[0][0], "earlier work of the tab is kept")

			// text the connection cannot hold is refused, not sent as ''
			res, err = app.SaveRows(conn.ID, "sql", "GOODS", []RowEdit{
				{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Values: []ColumnValue{{"NAME", ptr("☕")}}},
			}, false)
			require.NoError(t, err)
			if cs == "WIN1251" {
				require.NotNil(t, res.Error)
				assert.Contains(t, res.Error.Message, "NAME: character «☕»")
				ex, err := app.Execute(conn.ID, "sql", "select ? from rdb$database", map[string]*string{"1": ptr("☕")})
				require.NoError(t, err)
				require.NotNil(t, ex.Error)
			} else {
				assert.Nil(t, res.Error)
			}

			src, err = app.TableData(conn.ID, "NOKEY", "", nil, nil)
			require.NoError(t, err)
			assert.Contains(t, src.ReadOnly, "нет первичного ключа")

			src, err = app.ResultSource(conn.ID, "select g.name, g.id, price * 2 from goods g where id > 0")
			require.NoError(t, err)
			assert.Empty(t, src.ReadOnly)
			assert.Equal(t, []DataColumn{
				{Field: "NAME", Editable: true}, {Field: "ID", Editable: true, Key: true}, {},
			}, src.Columns)
			src, err = app.ResultSource(conn.ID, "select name from goods")
			require.NoError(t, err)
			assert.Contains(t, src.ReadOnly, "нет всех столбцов первичного ключа")
		})
	}
}

// TestOctets: rows with UUID keys are found, edited and looked up, and small
// numbers show all their digits.
func TestOctets(t *testing.T) {
	t.Parallel()
	const one, two = "0x00000000000000000000000000000001", "0xff0000000000000000000000000000d0"
	for _, cs := range []string{"WIN1251", "UTF8", "NONE"} {
		everywhere(t, cs, func(t *testing.T, app testApp, conn Connection) {
			execCommit(t, app, conn.ID, `create table goods (
    id char(16) character set octets not null primary key,
    mark varchar(8) character set octets,
    rate numeric(18,8),
    parent char(16) character set octets references goods (id)
)`)
			execCommit(t, app, conn.ID, "insert into goods values (x'00000000000000000000000000000001', x'd0b0', 0, null)")

			save := func(edits ...RowEdit) SaveResult {
				res, err := app.SaveRows(conn.ID, "data", "GOODS", edits, true)
				require.NoError(t, err)
				return res
			}
			res := save(
				RowEdit{Op: "update", Key: []ColumnValue{{"ID", ptr(one)}}, Values: []ColumnValue{{"MARK", ptr("0xffd0")}}, Was: []CellValue{{"MARK", "0xd0b0"}}},
				RowEdit{Op: "insert", Values: []ColumnValue{
					{"ID", ptr("ff000000-0000-0000-0000-0000000000d0")}, {"MARK", ptr("0x")}, {"RATE", ptr("-0.00000125")}, {"PARENT", ptr(one)},
				}},
			)
			require.Nil(t, res.Error)
			rows := selectAll(t, app, conn.ID, "check", "select id, mark, rate, parent from goods order by id")
			assert.Equal(t, [][]any{{one, "0xffd0", "0.00000000", nil}, {two, "0x", "-0.00000125", one}}, rows)
			rows = selectAll(t, app, conn.ID, "check", "select octet_length(mark) from goods order by id")
			assert.EqualValues(t, 2, rows[0][0], "bytes, not the text 0xffd0")

			found, err := app.LookupRows(conn.ID, "lookup", "GOODS", []ColumnValue{{"ID", ptr(two)}}, two)
			require.NoError(t, err)
			require.Nil(t, found.Error)
			require.NotNil(t, found.Current)
			assert.Equal(t, two, found.Current[0])
			assert.Len(t, found.Rows, 1)
			found, err = app.LookupRows(conn.ID, "lookup", "GOODS", []ColumnValue{{"ID", nil}}, "abc")
			require.NoError(t, err)
			require.Nil(t, found.Error)

			res = save(RowEdit{Op: "update", Key: []ColumnValue{{"ID", ptr(one)}}, Values: []ColumnValue{{"MARK", ptr("текст")}}})
			require.NotNil(t, res.Error)
			assert.Contains(t, res.Error.Message, "MARK: ожидаются байты")
			res = save(RowEdit{Op: "delete", Key: []ColumnValue{{"ID", ptr(two)}}})
			require.Nil(t, res.Error)
			assert.Equal(t, 1, res.Applied)
		})
	}
}
