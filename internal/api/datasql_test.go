package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSelect(t *testing.T) {
	t.Parallel()
	tests := []struct {
		sql   string
		table string
		items []string
		ok    bool
	}{
		{sql: "select * from orders", table: "ORDERS", items: []string{"*"}, ok: true},
		{
			sql: "SELECT id, o.name AS n, qty q, qty*2, \"Mixed\" FROM orders o WHERE id > 1 ORDER BY id;", table: "ORDERS",
			items: []string{"ID", "NAME", "QTY", "", "Mixed"}, ok: true,
		},
		{sql: "select first 10 skip 5 o.* from \"Orders\" as o", table: "Orders", items: []string{"*"}, ok: true},
		{sql: "select x.id from orders o", table: "ORDERS", items: []string{""}, ok: true},
		{
			sql: "select id, (select max(id) from t2) from orders where id in (select id from t3)", table: "ORDERS",
			items: []string{"ID", ""}, ok: true,
		},
		{sql: "select * from a join b on a.id = b.id"},
		{sql: "select * from a, b"},
		{sql: "select distinct id from a"},
		{sql: "select id from a union select id from b"},
		{sql: "select count(*) from a group by x"},
		{sql: "select * from proc(1)"},
		{sql: "update a set x = 1"},
		{sql: "select 1 from rdb$database", table: "RDB$DATABASE", items: []string{""}, ok: true},
	}
	for _, tt := range tests {
		got, ok := parseSelect(tt.sql)
		require.Equal(t, tt.ok, ok, tt.sql)
		if ok {
			assert.Equal(t, tt.table, got.table, tt.sql)
			assert.Equal(t, tt.items, got.items, tt.sql)
		}
	}
}

func ptr(s string) *string { return &s }

func TestEditSQL(t *testing.T) {
	t.Parallel()
	st, err := editSQL("Orders", nil, RowEdit{
		Op: "update", Key: []ColumnValue{{"A", ptr("x")}, {"ID", ptr("5")}},
		Values: []ColumnValue{{"NAME", ptr("new")}, {"NOTE", nil}}, Was: []CellValue{{"NAME", "old"}, {"Note", nil}},
	})
	require.NoError(t, err)
	assert.Equal(t, `UPDATE "Orders" SET NAME = ?, NOTE = ? WHERE A = ? AND ID = ? RETURNING OLD.A, OLD.ID, OLD.NAME, OLD."Note"`, st.sql)
	assert.Equal(t, map[string]any{"1": "new", "2": nil, "3": "x", "4": "5"}, st.params)
	assert.True(t, st.one)

	st, err = editSQL("T", nil, RowEdit{Op: "insert", Values: []ColumnValue{{"A", ptr("1")}, {"B", ptr("2")}}})
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO T (A, B) VALUES (?, ?)", st.sql)
	assert.False(t, st.one)

	st, err = editSQL("T", nil, RowEdit{Op: "insert"})
	require.NoError(t, err)
	assert.Equal(t, "INSERT INTO T DEFAULT VALUES", st.sql)

	st, err = editSQL("T", nil, RowEdit{Op: "delete", Key: []ColumnValue{{"ID", ptr("1")}}})
	require.NoError(t, err)
	assert.Equal(t, "DELETE FROM T WHERE ID = ? RETURNING ID", st.sql)

	octets := octetColumns{"U": true}
	st, err = editSQL("T", octets, RowEdit{Op: "update", Key: []ColumnValue{{"U", ptr("0x01")}}, Values: []ColumnValue{{"U", ptr("0x02")}, {"V", ptr("0x03")}}})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"1": []byte{2}, "2": "0x03", "3": []byte{1}}, st.params)
	_, err = editSQL("T", octets, RowEdit{Op: "insert", Values: []ColumnValue{{"U", ptr("text")}}})
	require.ErrorIs(t, err, errNotBytes)

	for _, e := range []RowEdit{
		{Op: "delete"},
		{Op: "delete", Key: []ColumnValue{{"ID", nil}}},
		{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}},
		{Op: "merge"},
	} {
		_, err := editSQL("T", nil, e)
		require.ErrorIs(t, err, ErrBadEdit, e.Op)
	}
}
