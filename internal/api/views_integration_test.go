//go:build integration

package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A view compiles over itself and keeps what hangs on it: triggers, grants
// and descriptions.
func TestViewCompile(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		r, err := app.NewRoutine("view")
		require.NoError(t, err)
		made := compileOK(t, app, conn.ID, *r)
		assert.Equal(t, "NEW_VIEW", made.Name)

		for _, sql := range []string{
			`create table goods (id integer, "Имя, полное" varchar(20), price numeric(9, 2))`,
			`create view v_goods (id, "Имя, полное") as select id, "Имя, полное" from goods where price > 0 with check option`,
			"create trigger v_goods_bi for v_goods before insert as begin new.id = 1; end",
			"grant select on v_goods to public",
			"comment on view v_goods is 'товары'",
			"comment on column v_goods.id is 'номер'",
		} {
			execCommit(t, app, conn.ID, sql)
		}
		r, err = app.OpenRoutine(conn.ID, "view", "V_GOODS")
		require.NoError(t, err)
		assert.False(t, r.ReadOnly)
		assert.True(t, strings.HasPrefix(r.Parts[0].SQL, "CREATE OR ALTER VIEW V_GOODS (\n  ID,\n  \"Имя, полное\"\n)\nAS\nselect"), r.Parts[0].SQL)
		assert.Contains(t, r.Parts[0].SQL, "with check option")
		check, err := app.CheckRoutine(conn.ID, "view", "V_GOODS", r.Stamp)
		require.NoError(t, err)
		assert.False(t, check.Changed, "the stamp of the server is that of the cache")

		before, err := app.Grants(conn.ID, "view", "V_GOODS")
		require.NoError(t, err)
		old := *r
		r.Parts[0].SQL = strings.NewReplacer("полное\"\n)", "полное\",\n  PRICE\n)", "полное\" from", "полное\", price from").Replace(r.Parts[0].SQL)
		r = compileOK(t, app, conn.ID, *r)
		assert.Contains(t, r.Parts[0].SQL, "PRICE")

		d, err := app.RelationDetails(conn.ID, "view", "V_GOODS")
		require.NoError(t, err)
		require.Len(t, d.Fields, 3)
		assert.Equal(t, "товары", d.Description)
		assert.Equal(t, "номер", d.Fields[0].Description)
		require.Len(t, d.Triggers, 1)
		grants, err := app.Grants(conn.ID, "view", "V_GOODS")
		require.NoError(t, err)
		assert.NotEmpty(t, grants.Rows)
		assert.Equal(t, before, grants)

		// The version made before is taken back.
		compileOK(t, app, conn.ID, old)
		list := versions(t, app, conn.ID, "view", "V_GOODS")
		require.Len(t, list, 2)
		src, err := app.TakeVersion(conn.ID, "view", "V_GOODS", 0, list[1].ID)
		require.NoError(t, err)
		assert.Contains(t, src.SQL, "PRICE")

		// A rename of a column alone is a change too.
		now, err := app.OpenRoutine(conn.ID, "view", "V_GOODS")
		require.NoError(t, err)
		execCommit(t, app, conn.ID, `create or alter view v_goods (id, name) as select id, "Имя, полное" from goods where price > 0 with check option`)
		check, err = app.CheckRoutine(conn.ID, "view", "V_GOODS", now.Stamp)
		require.NoError(t, err)
		assert.True(t, check.Changed)

		bad := *now
		bad.Parts[0].SQL = strings.Replace(bad.Parts[0].SQL, "from goods", "from nowhere", 1)
		res, err := app.CompileRoutine(conn.ID, bad, false)
		require.NoError(t, err)
		require.NotNil(t, res.Error)
	})
}
