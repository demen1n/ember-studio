//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/script"
)

// The scripts of the actions do on every server what they say.
func TestObjectActions(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		ui := &recordUI{}
		app.ui = ui
		for _, sql := range []string{
			"create sequence g increment by 5",
			"create exception e 'old'",
			"create table t (id integer not null primary key, a integer)",
			"create index ix on t (a)",
			"create trigger tr for t before insert as begin new.a = 1; end",
			"create role r",
			"grant select on t to user boss with grant option",
			"grant select on t to role r granted by boss",
			"grant insert on t to role r",
		} {
			execCommit(t, app, conn.ID, sql)
		}
		run := func(p ObjectPlan, err error) {
			t.Helper()
			require.NoError(t, err)
			require.Empty(t, p.Plan.Blocked)
			require.NotEmpty(t, p.Script)
			_, _, done := runScript(t, app, ui, conn.ID, p.Script, script.Options{AutoDDL: p.Plan.Steps})
			require.Zero(t, done.Failed, "%s: %s", p.Script, done.Error)
		}
		card := func(kind, name string) ObjectCard {
			t.Helper()
			c, err := app.ObjectCard(conn.ID, kind, name)
			require.NoError(t, err)
			return c
		}

		run(app.PlanObject(conn.ID, "generator", "G", actionValue, "9007199254740993"))
		assert.Equal(t, "9007199254740993", card("generator", "G").Value)
		res, err := app.Execute(conn.ID, "x/1", "select gen_id(g, 5) - 9007199254740993 from rdb$database", nil)
		require.NoError(t, err)
		assert.EqualValues(t, 5, res.Result.Rows[0][0])
		_, err = app.Rollback(conn.ID, "x/1")
		require.NoError(t, err)

		run(app.PlanObject(conn.ID, "exception", "E", actionMessage, "новый; 'текст'"))
		assert.Equal(t, "новый; 'текст'", card("exception", "E").Message)

		run(app.PlanObject(conn.ID, "trigger", "TR", actionOff, ""))
		d, err := app.RelationDetails(conn.ID, "table", "T")
		require.NoError(t, err)
		assert.False(t, d.Triggers[0].Active)

		run(app.PlanObject(conn.ID, "index", "IX", actionOff, ""))
		assert.False(t, card("index", "IX").Active)
		run(app.PlanObject(conn.ID, "index", "IX", actionOn, ""))
		execCommit(t, app, conn.ID, "insert into t values (1, 1)")
		execCommit(t, app, conn.ID, "insert into t values (2, 1)")
		execCommit(t, app, conn.ID, "alter trigger tr active")
		execCommit(t, app, conn.ID, "insert into t values (3, 7)")
		run(app.PlanObject(conn.ID, "table", "T", actionStatistics, ""))
		ix := card("index", "IX")
		require.NotNil(t, ix.Statistics)
		assert.InDelta(t, 1, *ix.Statistics, 0.001, "every A is 1")

		run(app.PlanGrant(conn.ID, "generator", "G", GrantInput{Kind: "role", Grantee: "r", Privileges: []string{"USAGE"}}))
		grants, err := app.Grants(conn.ID, "generator", "G")
		require.NoError(t, err)
		require.Len(t, grants.Rows, 1)
		assert.Equal(t, "R", grants.Rows[0].Grantee)

		// What another user granted is revoked too.
		run(app.PlanRevoke(conn.ID, "table", "T", "role", "R", false))
		grants, err = app.Grants(conn.ID, "table", "T")
		require.NoError(t, err)
		require.Len(t, grants.Rows, 1)
		assert.Equal(t, "BOSS", grants.Rows[0].Grantee)

		deps, err := app.Dependencies(conn.ID, "index", "IX")
		require.NoError(t, err)
		assert.Equal(t, []string{"table T"}, kinds(deps.Uses))
	})
}
