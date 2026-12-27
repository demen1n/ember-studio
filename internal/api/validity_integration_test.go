//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestRecompile(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		run := func(sqls ...string) {
			t.Helper()
			for _, sql := range sqls {
				res, err := app.Execute(conn.ID, "ddl", sql, nil)
				require.NoError(t, err)
				require.Nil(t, res.Error, sql)
				_, err = app.Commit(conn.ID, "ddl")
				require.NoError(t, err)
			}
		}
		run("create table t (id int, name varchar(10), check (id > 0))",
			"create procedure callee (a int) returns (b int) as begin b = a; suspend; end",
			"create procedure caller returns (x int) as begin select b from callee(1) into x; suspend; end",
			"create function f returns int as begin return 1; end",
			"create trigger tr for t inactive before insert position 3 as begin new.id = 1; end",
			"create package pk as begin procedure q; end",
			"create package body pk as begin procedure q as declare x int; begin select id from t into x; end end",
			"create package pk_empty as begin procedure q; end",
			"grant execute on procedure caller to public",
			// The caller breaks, and the server does not mark it.
			"alter procedure callee (a int, z int) returns (b int) as begin b = a; suspend; end",
			// The body of the package is marked.
			"alter package pk as begin procedure q; end")

		list, err := app.CompiledObjects(conn.ID)
		require.NoError(t, err)
		assert.Equal(t, []meta.Compiled{
			{Kind: "function", Name: "F"},
			{Kind: "package", Name: "PK", Invalid: true},
			{Kind: "package", Name: "PK_EMPTY", NoBody: true},
			{Kind: "procedure", Name: "CALLEE"},
			{Kind: "procedure", Name: "CALLER"},
			{Kind: "trigger", Name: "TR"},
		}, list)
		all := make([]ObjectRef, 0, len(list))
		for _, c := range list {
			all = append(all, ObjectRef{Kind: c.Kind, Name: c.Name})
		}
		outcomes := func(check bool) map[string]CompileOutcome {
			t.Helper()
			rep, err := app.RecompileObjects("r1", conn.ID, all, check)
			require.NoError(t, err)
			require.Empty(t, rep.Stopped)
			require.Len(t, rep.Outcomes, len(all))
			out := map[string]CompileOutcome{}
			for _, o := range rep.Outcomes {
				if o.Error != "" {
					out[o.Name] = o
				}
			}
			return out
		}
		invalid := func() (names []string) {
			t.Helper()
			list, err := app.CompiledObjects(conn.ID)
			require.NoError(t, err)
			for _, c := range list {
				if c.Invalid {
					names = append(names, c.Name)
				}
			}
			return names
		}

		bad := outcomes(true)
		require.Len(t, bad, 2)
		assert.Contains(t, bad["CALLER"].Error, "Parameter mismatch")
		assert.False(t, bad["CALLER"].Skipped)
		assert.True(t, bad["PK_EMPTY"].Skipped)
		assert.Equal(t, []string{"PK"}, invalid(), "a check changes nothing")

		script, err := app.RecompileScript(conn.ID, all)
		require.NoError(t, err)
		assert.Len(t, script, len(all)-1)

		assert.Len(t, outcomes(false), 2)
		assert.Empty(t, invalid())

		// What is not the source stays: the state of a trigger, the grants.
		r, err := app.OpenRoutine(conn.ID, "trigger", "TR")
		require.NoError(t, err)
		assert.False(t, r.Trigger.Active)
		assert.Equal(t, 3, r.Trigger.Position)
		g, err := app.Grants(conn.ID, "procedure", "CALLER")
		require.NoError(t, err)
		assert.Len(t, g.Rows, 1)

		// A source changed after the schema was read is not overwritten.
		sess, err := app.session(conn.ID)
		require.NoError(t, err)
		old, err := sess.meta.Full(t.Context())
		require.NoError(t, err)
		run("alter function f returns int as begin return 2; end")
		att, err := sess.conn.Attach(t.Context())
		require.NoError(t, err)
		defer func() { _ = att.Close() }()
		c := recompiler{sess: sess, att: att, schema: old}
		out, err := c.compile(t.Context(), ObjectRef{Kind: "function", Name: "F"})
		require.NoError(t, err)
		assert.Equal(t, errSourceChanged.Error(), out.Error)
	})
}
