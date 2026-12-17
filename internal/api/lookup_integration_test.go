//go:build integration

package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLookupRows reads the rows a foreign key may refer to.
func TestLookupRows(t *testing.T) {
	t.Parallel()
	for _, cs := range []string{"WIN1251", "UTF8"} {
		t.Run(cs, func(t *testing.T) {
			t.Parallel()
			app, conn := connectCharset(t, cs)
			for _, sql := range []string{
				"create table kinds (id integer not null primary key, name varchar(20), note blob sub_type text, code char(3))",
				`create table "Parts" (a integer not null, b varchar(5) not null, title varchar(10), unique (a, b))`,
				`create table goods (id integer not null primary key, kind integer references kinds, pa integer, pb varchar(5),
    foreign key (pa, pb) references "Parts" (a, b))`,
				"insert into kinds values (1, 'Чай', 'x', 'T')",
				"insert into kinds values (2, 'Кофе', null, 'C')",
				"insert into kinds values (12, 'Какао', null, null)",
				`insert into "Parts" values (1, 'x', 'one')`,
				`insert into "Parts" values (1, 'y', 'two')`,
			} {
				execCommit(t, app, conn.ID, sql)
			}

			src, err := app.TableData(conn.ID, "GOODS", "", nil, nil)
			require.NoError(t, err)
			assert.ElementsMatch(t, []Lookup{
				{Table: "KINDS", Columns: []LookupColumn{{Index: 1, Ref: "ID"}}},
				{Table: "Parts", Columns: []LookupColumn{{Index: 2, Ref: "A"}, {Index: 3, Ref: "B"}}},
			}, src.Lookups)
			src, err = app.ResultSource(conn.ID, "select pa, kind, id from goods")
			require.NoError(t, err)
			assert.Equal(t, []Lookup{{Table: "KINDS", Columns: []LookupColumn{{Index: 1, Ref: "ID"}}}}, src.Lookups,
				"a key with a missing column is not offered")

			ids := func(cur *string, search string) ([]any, LookupResult) {
				res, err := app.LookupRows(conn.ID, "l", "KINDS", []ColumnValue{{"ID", cur}}, search)
				require.NoError(t, err)
				require.Nil(t, res.Error)
				out := []any{}
				for _, r := range res.Rows {
					out = append(out, r[0])
				}
				return out, res
			}
			got, res := ids(ptr("2"), "")
			assert.Equal(t, []any{int64(1), int64(2), int64(12)}, got)
			assert.Len(t, res.Columns, 3, "no BLOB")
			assert.Equal(t, "Кофе", res.Current[1])
			assert.False(t, res.More)

			got, res = ids(nil, "КО")
			assert.Equal(t, []any{int64(2)}, got, "any case")
			assert.Nil(t, res.Current)
			got, _ = ids(nil, "1")
			assert.Equal(t, []any{int64(1), int64(12)}, got, "start of the key")
			got, _ = ids(nil, strings.Repeat("я", 100))
			assert.Empty(t, got)
			got, res = ids(ptr("99"), "чай")
			assert.Equal(t, []any{int64(1)}, got)
			assert.Nil(t, res.Current)

			res, err = app.LookupRows(conn.ID, "l", "Parts", []ColumnValue{{"A", ptr("1")}, {"B", ptr("y")}}, "o")
			require.NoError(t, err)
			require.Nil(t, res.Error)
			assert.Len(t, res.Rows, 2)
			assert.Equal(t, []any{int64(1), "y", "two"}, res.Current)

			_, err = app.LookupRows(conn.ID, "sql/q1", "KINDS", nil, "")
			require.ErrorIs(t, err, ErrOwnDoc)
			sess, err := app.session(conn.ID)
			require.NoError(t, err)
			d, _ := sess.doc("l")
			assert.False(t, d.State().Active, "no transaction is left")
		})
	}
}
