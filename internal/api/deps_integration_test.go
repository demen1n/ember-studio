//go:build integration

package api

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

// The server keeps what the parts of a table use under names of its own:
// RDB$n, CHECK_n, the name of an index.
func TestDependenciesOfParts(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		for _, sql := range []string{
			"create function f (x integer) returns integer as begin return x; end",
			"create domain d_chk as integer check (f(value) > 0)",
			"create collation coll for utf8 from unicode_ci",
			"create table other (id integer)",
			`create table t (id integer not null primary key, d d_chk, a computed by (f(id)),
				constraint ck check (f(id) > 0 and exists (select 1 from other where other.id = t.id)))`,
			"create index ix on t computed by (f(id))",
			"create view v as select id, a from t where id > 0 with check option",
			"create table child (id integer constraint fk references t (id) on delete cascade)",
			"create procedure p as declare s varchar(10) character set utf8 collate coll; begin s = ''; end",
		} {
			execCommit(t, app, conn.ID, sql)
		}
		deps := func(kind, name string) meta.Dependencies {
			t.Helper()
			d, err := app.Dependencies(conn.ID, kind, name)
			require.NoError(t, err)
			return d
		}
		ck, col, ix, fk := meta.DepVia{Kind: meta.ViaCheck, Name: "CK"}, meta.DepVia{Kind: meta.ViaColumn, Name: "A"},
			meta.DepVia{Kind: meta.ViaIndex, Name: "IX"}, meta.DepVia{Kind: meta.ViaForeignKey, Name: "FK"}

		assert.Equal(t, []meta.Dependency{
			{Kind: meta.KindDomain, Name: "D_CHK", Via: []meta.DepVia{{Kind: meta.ViaCheck}}, Known: true},
			{Kind: meta.KindTable, Name: "T", Via: []meta.DepVia{ck, col, ix}, Known: true},
		}, deps("function", "F").UsedBy)
		assert.Equal(t, []meta.Dependency{
			{Kind: meta.KindTable, Name: "T", Fields: []string{"ID"}, Via: []meta.DepVia{ck}, Known: true},
		}, deps("table", "OTHER").UsedBy)

		d := deps("table", "T")
		assert.Equal(t, []meta.Dependency{
			{Kind: meta.KindDomain, Name: "D_CHK", Via: []meta.DepVia{{Kind: meta.ViaColumn, Name: "D"}}, Known: true},
			{Kind: meta.KindFunction, Name: "F", Via: []meta.DepVia{ck, col, ix}, Known: true},
			{Kind: meta.KindTable, Name: "OTHER", Fields: []string{"ID"}, Via: []meta.DepVia{ck}, Known: true},
		}, d.Uses)
		assert.Equal(t, []string{"table CHILD", "view V"}, kinds(d.UsedBy), "no CHECK_n of the view")
		assert.Equal(t, []meta.DepVia{fk}, d.UsedBy[0].Via)

		assert.Equal(t, []string{"function F"}, kinds(deps("domain", "D_CHK").Uses))
		assert.Equal(t, []string{"table T"}, kinds(deps("domain", "D_CHK").UsedBy))

		i := slices.IndexFunc(deps("procedure", "P").Uses, func(d meta.Dependency) bool { return d.Kind == meta.KindCollation })
		require.GreaterOrEqual(t, i, 0)
		assert.False(t, deps("procedure", "P").Uses[i].Known)
	})
}
